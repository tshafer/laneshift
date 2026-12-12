class HomeController < ApplicationController
  def show
    # Written by Rails, read by the lanes.
    Rails.cache.write("greeting", { "from" => "rails", "to" => Current.user.email_address }, expires_in: 1.hour)
    @visits = Rails.cache.read("visits", raw: true)
    @last_write = Rails.cache.read("last_write") # written by a lane
  end

  def whoami
    render json: { lane: "rails", user: { id: Current.user.id, email: Current.user.email_address },
                   last_write: Rails.cache.read("last_write"), visits: Rails.cache.read("visits", raw: true)&.to_i }
  end
end
