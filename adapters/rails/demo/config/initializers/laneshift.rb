# Routes that laneshift-proxy sends to another lane. After editing: bin/rails laneshift:export
Laneshift.configure do |c|
  c.rails_url = ENV.fetch("LANESHIFT_RAILS_URL", "http://127.0.0.1:3917")
  c.lane :rust, ENV.fetch("LANESHIFT_RUST_URL", "http://127.0.0.1:3918")
  c.lane :go, ENV.fetch("LANESHIFT_GO_URL", "http://127.0.0.1:3919")
  c.route "/rails/*", :rails
  c.route "/rust/*", :rust
  c.route "/go/*", :go
  # A route every runtime implements, so it can sit on any of them: change the lane, run
  # `bin/rails laneshift:export`, and the proxy moves it without a restart.
  c.route "/api/*", ENV.fetch("DEMO_API_LANE", "go")
end
