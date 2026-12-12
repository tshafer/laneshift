class HomeController < ApplicationController
  allow_unauthenticated_access only: :whoami # it answers guests 401, like the lanes

  def show
    # Written by Rails as a Ruby hash; the Rust and Go lanes read it.
    Rails.cache.write("greeting", { "from" => "rails", "to" => Current.user.email_address }, expires_in: 1.hour)
  end

  def whoami
    return head :unauthorized unless authenticated?

    render json: { lane: Laneshift.config.name, runtime: "Rails #{Rails.version} on Ruby #{RUBY_VERSION}",
                   user: { id: Current.user.id, email: Current.user.email_address },
                   greeting: Rails.cache.read("greeting"),
                   visits: Rails.cache.read("visits", raw: true).to_i,
                   last_write: Rails.cache.read("last_write") }
  end

  def visit
    Rails.cache.increment("visits", 1, expires_in: 1.hour)
    Rails.cache.write("last_write", { "lane" => Laneshift.config.name, "by" => Current.user.email_address }, expires_in: 1.hour)
    redirect_to "/?lane=#{Laneshift.config.name}&wrote=1", status: :see_other
  end
end
