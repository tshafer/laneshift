Rails.application.routes.draw do
  resource :session, only: %i[new create destroy]
  root "home#show"
  get "rails/whoami", to: "home#whoami" # the Rails lane's routes
  post "rails/visit", to: "home#visit"
  get "api/whoami", to: "home#whoami" # the movable route (every lane has it)
  post "api/visit", to: "home#visit"
  # /rust/* and /go/* never reach Rails: see config/initializers/laneshift.rb
end
