# laneshift for Rails

Keep Rails; move single routes to Rust or Go behind `laneshift-proxy`. Lanes see the same signed-in user,
check Rails' own CSRF tokens and share `Rails.cache`. Formats and limits: [DESIGN.md](DESIGN.md).

Tested with Rails 8.1.4.1, Devise 5.0.4, Ruby 4.0.5, Go 1.26, Rust 1.96, Redis 7.0. Not published to
RubyGems or crates.io.

## Install

```ruby
# Gemfile
gem "laneshift-rails", path: "vendor/laneshift/adapters/rails"   # or git: with glob: "adapters/rails/*.gemspec"
```

```sh
bin/rails generate laneshift:install     # config/initializers/laneshift.rb
bin/rails laneshift:export               # storage/laneshift/config.json, mode 0600
laneshift-proxy --config storage/laneshift/config.json
```

Export again after changing routes or `secret_key_base`, and restart the lanes (they read the keys at start;
the proxy reloads by itself). Only the proxy should be able to reach Rails and the lanes.

## Go

```go
app, err := rails.Open("storage/laneshift/config.json") // module .../adapters/rails/go

s, err := app.Session(r)            // ErrNoSession for guests
ok := app.VerifyCSRF(r, s)          // true for GET/HEAD
http.ListenAndServe(addr, rails.MethodOverride(mux)) // if Rails forms use method: :put/:patch/:delete
id, ok, err := app.UserID(r, rails.Auth{
    // Devise: return encrypted_password[0, 29] for the user
    DeviseScope: "user", DeviseSalt: saltFor,
    // or Rails 8 authentication: return user_id of the sessions row
    RailsSession: userOfSession,
})
app.CacheRead(ctx, key); app.CacheWrite(ctx, key, value, ttl); app.CacheIncrement(ctx, key, 1, ttl)
mux.Handle("GET /__laneshift/health", rails.Health("go"))
```

## Rust

```rust
let rails = laneshift_rails::Rails::open("storage/laneshift/config.json").await?;

let session = rails.session(&headers).await?;                 // None for guests
let ok = rails.verify_csrf(&method, uri.path(), &headers,
    authenticity_token, session.as_ref()); // you parse the form
let user = rails.rails_user(&headers, |session_id| async move { /* SELECT user_id */ }).await?;
let user = rails.devise_user(&session, "user", |id| async move { /* salt */ }).await?;
rails.cache_read(key).await?; rails.cache_write(key, &value, ttl).await?;
```

## Demo

```sh
cd demo
./run.sh          # http://127.0.0.1:3920, ada@example.com / correct-horse-demo
./run.sh smoke    # 27 end-to-end checks through the proxy
SESSION_STORE=cache ./run.sh smoke
```

Needs Ruby >= 3.2, Go, Cargo and a running Redis (`REDIS_URL`). Gems go to `demo/vendor/bundle`.
On macOS with rvm, put a newer Ruby first on `PATH` (`/opt/homebrew/opt/ruby/bin`).

## Tests

```sh
ruby test/config_test.rb
(cd go && go test ./...)
(cd rust && cargo test)
ruby test/writes.rb       # Rails' cache coder reads what the Go and Rust lanes write
REDIS_URL=redis://127.0.0.1:6379/0 ruby test/vectors.rb   # regenerate vectors.json from your Rails
```

`vectors.rb` uses a fixed throwaway `secret_key_base`; nothing in `vectors.json` is a real secret.
