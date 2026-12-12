Rails.application.routes.draw do
  resource :session, only: %i[new create destroy]
  root "home#show"
  get "rails/whoami", to: "home#whoami" # the Rails lane's route
  # /rust/* and /go/* never reach Rails: see config/initializers/laneshift.rb
end
