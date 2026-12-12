require "bundler/setup"
require "rails"
require "active_record/railtie"
require "action_controller/railtie"
require "action_view/railtie"
Bundler.require

class Demo < Rails::Application
  config.load_defaults 8.1
  config.root = File.expand_path("..", __dir__)
  config.eager_load = false
  config.cache_store = :redis_cache_store,
    { url: ENV.fetch("REDIS_URL", "redis://127.0.0.1:6379/0"), namespace: "laneshift-rails-demo" }
  # SESSION_STORE=cache keeps sessions in Redis; the default is Rails' encrypted cookie.
  if ENV["SESSION_STORE"] == "cache"
    config.session_store :cache_store, key: "_demo_session", expire_after: 7200 # seconds
  else
    config.session_store :cookie_store, key: "_demo_session"
  end
  config.logger = ActiveSupport::Logger.new($stdout)
  config.log_level = :warn
  # secret_key_base: ENV["SECRET_KEY_BASE"], else Rails generates tmp/local_secret.txt in development.
end
