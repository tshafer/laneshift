# The smallest Rails lane next to a Laravel origin: two routes that Laravel also serves.
require "rails"
require "action_controller/railtie"
require_relative "../../lib/laneshift/laravel"

class LaneApp < Rails::Application
  config.load_defaults 8.1
  config.api_only = true # no Rails session or CSRF on a lane: Laravel's are the only ones
  config.eager_load = false
  config.secret_key_base = SecureRandom.hex(64) # this lane signs nothing
  config.hosts.clear # the proxy keeps the public Host; real apps list theirs
  config.logger = ActiveSupport::TaggedLogging.new(Logger.new($stdout))
  config.log_tags = [ :request_id ]
  routes.append do
    get "api/whoami" => "api#whoami"
    post "api/visit" => "api#visit"
  end
end

class ApiController < ActionController::API
  LARAVEL = Laneshift::Laravel.open(ENV["LANESHIFT_CONFIG"])
  before_action :read_laravel_session

  def whoami
    render json: { lane: Laneshift.config.name, user: @laravel&.user_id, request_id: request.request_id, ip: request.remote_ip }
  end

  def visit
    return head 419 unless LARAVEL.valid_csrf?(request, @laravel) # Laravel's status for a bad token

    render json: { lane: Laneshift.config.name, user: @laravel.user_id }
  end

  private
    def read_laravel_session = @laravel = LARAVEL.session(request)
end

run LaneApp.initialize!
