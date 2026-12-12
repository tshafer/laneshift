# Writes vectors.json: real cookies, CSRF tokens, sessions and cache bytes produced by
# Rails + Devise. The Go and Rust tests decode them, so their formats are checked
# against Rails output rather than against our reading of it.
#
#   REDIS_URL=redis://127.0.0.1:6931/0 ruby test/vectors.rb
#
# Needs: gem install rails devise redis sqlite3. Writes only under a unique cache namespace.
require "json"
require "logger"
require "rails"
require "active_record/railtie"
require "action_controller/railtie"
require "devise"
require "devise/orm/active_record"

STORE = (ENV["STORE"] || "cookie").to_sym
REDIS_URL = ENV.fetch("REDIS_URL")
NS = "lsvec-#{STORE}"

# The vectors are read long after they are written: nothing in them may run out.
FOREVER = 100 * 365 * 86_400

class App < Rails::Application
  config.load_defaults 8.1
  config.eager_load = false
  config.secret_key_base = "laneshift-vectors-secret-key-base-0123456789"
  config.hosts.clear
  config.logger = Logger.new(nil)
  config.cache_store = :redis_cache_store, { url: REDIS_URL, namespace: NS }
  if STORE == :cache
    config.session_store :cache_store, key: "_app_session", expire_after: FOREVER
  else
    config.session_store :cookie_store, key: "_app_session"
  end
  config.action_controller.allow_forgery_protection = true
end

ENV["DATABASE_URL"] = "sqlite3::memory:"

class User < ActiveRecord::Base
  devise :database_authenticatable
end

class VectorsController < ActionController::Base
  protect_from_forgery with: :exception

  def login
    user = User.first
    sign_in(user) # Devise/Warden
    cookies.signed.permanent[:session_id] = { value: 42, httponly: true, same_site: :lax } # Rails 8 auth
    session[:greeting] = "héllo/wörld"
    flash[:notice] = "hi"
    render json: {
      global: form_authenticity_token,
      per_form: form_authenticity_token(form_options: { action: "/submit", method: "post" }),
      salt: user.authenticatable_salt,
      warden: session["warden.user.user.key"],
      user_id: user.id
    }
  end

  def guest
    session[:greeting] = "guest"
    render json: { global: form_authenticity_token }
  end

  def submit = head(:ok)
end

Devise.setup { |c| c.secret_key = "devise-vectors-secret" }
# Drawn before boot so Devise registers its Warden serializer for the :user scope.
App.routes.append do
  devise_for :users
  get "/login", to: "vectors#login"
  get "/guest", to: "vectors#guest"
  post "/submit", to: "vectors#submit"
end
App.initialize!
App.reload_routes!
# Devise memoizes its Warden setup, possibly before the mapping above existed: redo it.
Devise.class_variable_set(:@@warden_configured, nil)
Devise.configure_warden!
ActiveRecord::Schema.verbose = false
ActiveRecord::Schema.define do
  create_table(:users) do |t|
    t.string :email, null: false, default: ""
    t.string :encrypted_password, null: false, default: ""
  end
end
User.create!(email: "ada@example.com", password: "password123")

def call(path, method: "GET", cookie: nil, params: {}, headers: {})
  env = Rack::MockRequest.env_for("http://app.test#{path}", method: method, params: params)
  env["HTTP_COOKIE"] = cookie if cookie
  env.merge!(headers)
  status, h, body = App.call(env)
  text = +""
  body.each { |c| text << c }
  body.close if body.respond_to?(:close)
  set = Array(h["set-cookie"]).flat_map { |c| c.split("\n") }.to_h { |c| c.split(";").first.split("=", 2) }
  [ status, set, text ]
end

def request_vector(path)
  status, cookies, body = call(path)
  raise "#{path}: #{status} #{body}" unless status == 200
  header = cookies.map { |k, v| "#{k}=#{v}" }.join("; ")
  # Rails itself must accept the token we are about to hand to the lanes.
  tokens = JSON.parse(body)
  tokens.values_at("global", "per_form").compact.each do |t|
    ok, = call("/submit", method: "POST", cookie: header, params: { authenticity_token: t })
    raise "Rails rejected its own token on #{path}: #{ok}" unless ok == 200
  end
  raise "Devise serializer not registered: #{tokens["warden"].inspect}" if tokens.key?("warden") && !tokens["warden"].is_a?(Array)
  tokens.merge("cookie" => header, "cookies" => cookies)
end

env_key = ->(salt, len) { Base64.strict_encode64(App.key_generator.generate_key(salt, len)) }
ad = App.config.action_dispatch
out = {
  "rails" => Rails.version,
  "store" => STORE.to_s,
  "cipher" => ad.encrypted_cookie_cipher || "aes-256-gcm",
  "cookie_serializer" => ad.cookies_serializer.to_s,
  "key" => env_key.(ad.authenticated_encrypted_cookie_salt, 32),
  "signed_key" => env_key.(ad.signed_cookie_salt, 64),
  "signed_digest" => (ad.signed_cookie_digest || "SHA1").to_s,
  "cache_namespace" => NS,
  "cache_format" => ActiveSupport::Cache.format_version.to_s,
  "login" => request_vector("/login"),
  "guest" => request_vector("/guest")
}

redis = Redis.new(url: REDIS_URL)
if STORE == :cache
  %w[login guest].each do |who|
    sid = out[who]["cookies"]["_app_session"]
    key = "#{NS}:_session_id:#{Rack::Session::SessionId.new(sid).private_id}"
    out[who]["redis_key"] = key
    out[who]["redis_value"] = Base64.strict_encode64(redis.get(key) || raise("no session at #{key}"))
  end
else
  values = {
    "string" => "héllo",
    "long_string" => "abc " * 1000, # over compress_threshold, so zlib
    "binary" => "\x00\xff".b,
    "int" => 7,
    "negative" => -123_456,
    "bignum" => 2**40,
    "float" => 1.5,
    "nil" => nil,
    "bool" => true,
    "hash" => { "a" => 1, :b => [ 1, "two", 3.5, false, nil ], "nested" => { "s" => "x" } },
    "repeat" => [ "same", :sym, :sym ],
    "links" => [ shared = "dup", shared, [ shared ], 2.5, 2.5 ]
  }
  out["cache"] = values.to_h do |k, v|
    Rails.cache.write(k, v, expires_in: FOREVER)
    [ k, { "raw" => Base64.strict_encode64(redis.get("#{NS}:#{k}")), "json" => JSON.parse(JSON.generate([ v.is_a?(String) && v.encoding == Encoding::BINARY ? Base64.strict_encode64(v) : v.as_json ])).first } ]
  end
  Rails.cache.write("gone", "old", expires_in: 1) # read now, long past by the time a test runs
  out["expired_entry"] = Base64.strict_encode64(redis.get("#{NS}:gone"))
  Rails.cache.delete("counter")
  Rails.cache.increment("counter", 5)
  out["cache"]["counter"] = { "raw" => Base64.strict_encode64(redis.get("#{NS}:counter")), "json" => 5 }
end
redis.keys("#{NS}:*").each { |k| redis.del(k) }

if STORE == :cookie
  child = IO.popen({ "STORE" => "cache" }, [ RbConfig.ruby, __FILE__ ], &:read)
  raise "cache-store run failed" unless $?.success?
  File.write(File.join(__dir__, "vectors.json"), JSON.pretty_generate("cookie" => out, "cache" => JSON.parse(child)) + "\n")
  puts "wrote vectors.json"
else
  puts JSON.generate(out)
end
