require "rails/railtie"
require "json"
require "base64"
require "fileutils"

module Laneshift
  Error = Class.new(StandardError)

  class Config
    ROUTE_OPTIONS = %i[methods shadow rate_limit canary cache].freeze

    attr_accessor :rails_url, :shadow, :rate_limit
    attr_reader :lanes, :routes

    def initialize
      @rails_url = "http://127.0.0.1:3000"
      @lanes = {}
      @routes = []
    end

    def lane(name, url)
      @lanes[name.to_s] = url
    end

    # First match wins; anything unmatched stays on Rails. `*` matches any characters, `/` included.
    def route(path, lane, **options)
      unknown = options.keys - ROUTE_OPTIONS
      raise Error, "route #{path}: unknown option #{unknown.join(', ')}" if unknown.any?
      @routes << { "path" => path, "lane" => lane.to_s, **options.transform_keys(&:to_s) }
    end

    # The route-map half of config.json. The proxy calls its default lane "php".
    def proxy_config
      known = @lanes.keys + [ "rails" ]
      routes = @routes.map do |r|
        raise Error, "route #{r['path']}: unknown lane #{r['lane']}" unless known.include?(r["lane"])
        raise Error, "route #{r['path']}: paths start with / or *" unless r["path"].start_with?("/", "*")
        if r.dig("canary", :sticky).to_s == "session" || r.dig("canary", "sticky").to_s == "session"
          raise Error, "route #{r['path']}: canary sticky: session only works with Laravel's cookie name"
        end
        r = r.merge("lane" => proxy_lane(r["lane"]))
        r["methods"] = r["methods"].map { |m| m.to_s.upcase } if r["methods"]
        r["canary"] = r["canary"].to_h.transform_keys(&:to_s).then { |c| c.merge("lane" => proxy_lane(c["lane"].to_s)) } if r["canary"]
        r
      end
      lanes = @lanes.merge("php" => @rails_url).transform_values { |url| { "url" => url } }
      { "lanes" => lanes, "routes" => routes, "shadow" => shadow, "rate_limit" => rate_limit }.compact
    end

    private
      def proxy_lane(name) = name == "rails" ? "php" : name
  end

  class << self
    def config
      @config ||= Config.new
    end

    def configure
      yield config
    end
  end

  # GET /__laneshift/health, answered before host authorization, sessions and routing.
  class Health
    PATH = "/__laneshift/health".freeze

    def initialize(app) = @app = app

    def call(env)
      return @app.call(env) unless env["PATH_INFO"] == PATH
      [ 200, { "content-type" => "application/json" }, [ '{"ok":true,"lane":"rails"}' ] ]
    end
  end

  # The "rails" half of config.json: what a lane needs to read this app's cookies, sessions and cache.
  module Export
    class << self
      def call(app = ::Rails.application)
        Laneshift.config.proxy_config.merge("rails" => rails_section(app))
      end

      def write(path, app = ::Rails.application)
        json = JSON.pretty_generate(call(app)) << "\n"
        FileUtils.mkdir_p(File.dirname(path))
        tmp = "#{path}.#{Process.pid}.tmp"
        File.open(tmp, File::WRONLY | File::CREAT | File::TRUNC, 0o600) { |f| f.write(json) }
        File.rename(tmp, path) # the proxy reloads on change: never let it see half a file
        path
      end

      private
        def rails_section(app)
          check_cookies(app)
          store = session_store(app)
          cache = redis_cache(app)
          if store == "cache" && !cache
            raise Error, "session_store :cache_store needs config.cache_store = :redis_cache_store (format 7.1)"
          end
          ad = app.config.action_dispatch
          {
            "session" => {
              "store" => store,
              "cookie" => app.config.session_options.fetch(:key, "_session_id"),
              "key" => derive(app, ad.authenticated_encrypted_cookie_salt, 32)
            },
            "signed_cookie" => {
              "key" => derive(app, ad.signed_cookie_salt, 64),
              "digest" => (ad.signed_cookie_digest || "SHA1").to_s.downcase
            },
            "csrf" => csrf,
            "cache" => cache
          }.compact
        end

        def derive(app, salt, length)
          Base64.strict_encode64(app.key_generator.generate_key(salt, length))
        end

        def check_cookies(app)
          ad = app.config.action_dispatch
          cipher = ad.encrypted_cookie_cipher || "aes-256-gcm"
          raise Error, "unsupported cookie cipher #{cipher}" unless cipher == "aes-256-gcm"
          raise Error, "use_authenticated_cookie_encryption must be true" unless ad.use_authenticated_cookie_encryption
          raise Error, "use_cookies_with_metadata must be true" unless ad.use_cookies_with_metadata
          unless %i[json json_allow_marshal hybrid].include?(ad.cookies_serializer)
            raise Error, "cookies_serializer must be :json (lanes cannot read #{ad.cookies_serializer.inspect})"
          end
          raise Error, "signed_cookie_digest must be SHA1 or SHA256" unless %w[sha1 sha256].include?((ad.signed_cookie_digest || "sha1").to_s.downcase)
        end

        def session_store(app)
          case app.config.session_store.name
          when "ActionDispatch::Session::CookieStore" then "cookie"
          when "ActionDispatch::Session::CacheStore"
            raise Error, "session_store :cache_store with a custom cache: is not supported" if app.config.session_options[:cache]
            "cache"
          else
            raise Error, "unsupported session store #{app.config.session_store.name}"
          end
        end

        def redis_cache(app)
          kind, options = Array(app.config.cache_store)
          return unless kind == :redis_cache_store
          options = (options || {}).to_h
          if ActiveSupport::Cache.format_version < 7.1 || options.keys.intersect?(%i[coder serializer])
            warn "laneshift: lanes cannot share Rails.cache (needs cache_format_version 7.1 and the default coder)"
            return
          end
          if options.keys.intersect?(%i[redis host port path db password])
            raise Error, "cache_store: give the lanes a single url: (not redis:, host:, db: or password:)"
          end
          url = options[:url] || ENV["REDIS_URL"] || "redis://127.0.0.1:6379/0"
          namespace = options[:namespace]
          raise Error, "cache_store url and namespace must be plain strings" unless url.is_a?(String) && (namespace.nil? || namespace.is_a?(String))
          { "redis" => url, "namespace" => namespace.to_s }
        end

        def csrf
          base = ActionController::Base
          unless base.csrf_token_storage_strategy.is_a?(ActionController::RequestForgeryProtection::SessionStore)
            raise Error, "protect_from_forgery store: :cookie is not supported"
          end
          { "per_form" => !!base.per_form_csrf_tokens, "origin_check" => !!base.forgery_protection_origin_check }
        end
    end
  end

  class Railtie < ::Rails::Railtie
    initializer "laneshift.health" do |app|
      app.middleware.insert_before 0, Laneshift::Health
    end

    rake_tasks { load File.expand_path("../tasks/laneshift.rake", __dir__) }
  end
end
