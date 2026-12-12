# laneshift for AdonisJS

Serve chosen AdonisJS routes from Rust or Go. `laneshift-proxy` (`../../proxy`) sits in
front; the lanes read the same session cookie, store, auth and CSRF secret, and share the
cache. How the formats work, and what is not supported: [DESIGN.md](DESIGN.md).

For AdonisJS 7 with the `aes256gcm` encryption driver. Nothing here is published to npm,
crates.io or a Go module proxy yet; use it from a checkout.

| Directory | What |
| --- | --- |
| `package/` | AdonisJS package: `laneshift:export-config` ace command, health endpoint |
| `go/` | Go lane helpers |
| `rust/` | Rust lane helpers |
| `demo/` | AdonisJS app with a Rust and a Go lane, and `e2e.sh` |

## AdonisJS

```sh
npm install --install-links file:path/to/adapters/adonis/package
node ace configure laneshift-adonis   # config/laneshift.ts, the command, the health middleware
node ace laneshift:export-config      # tmp/laneshift/config.json
laneshift-proxy --config tmp/laneshift/config.json --listen 127.0.0.1:8080
```

Start AdonisJS before the proxy: it refuses to start while its fallback lane is down.
`X-Laneshift-Lane: node` means AdonisJS answered. If you share the cache, use a redis-only
store (no memory layer).

## Lanes

Both need the app's `APP_KEY` and the same `SESSION_DRIVER` and redis `keyPrefix`/db.

```go
app, _ := adonis.New(adonis.Config{AppKeys: []string{key}, Driver: "redis", Redis: rdb, KeyPrefix: prefix})
s, err := app.Session(r)          // adonis.ErrNoSession for guests and forged cookies
user, ok := s.UserID()
app.VerifyCSRF(r, s)              // true for GET/HEAD/OPTIONS
adonis.NewCache(rdb, prefix).Get(ctx, "key", &out)
```

```rust
let app = Adonis::new(Config::new(key, Driver::Redis { conn, key_prefix }))?;
let session = app.session(&headers).await?;   // Error::NoSession for guests
let user = session.user_id();
app.verify_csrf(&method, &headers, csrf_field, Some(&session));
Cache::new(conn, &prefix).get("key").await?;
```

With the `database` driver, call `session_id`, select `data` from your `sessions` table
(skipping expired rows), then `decode`. The demo lanes show the query for sqlite, where
`expires_at` is epoch milliseconds; on Postgres or MySQL it is a timestamp column.

A logged-in session is not a CSRF check: call `verify_csrf` on every unsafe request.

## Run the demo and tests

Needs Node 24+, Go, Cargo and a redis on `127.0.0.1:6379` (the demo uses db 14).

```sh
(cd package && npm test)
(cd go && go test ./...)
(cd rust && cargo test)
(cd demo && npm install && ./e2e.sh)   # ports 18620-18623
```

After changing `package/`, reinstall it in the demo:
`rm -rf node_modules/laneshift-adonis && npm install`.
After upgrading AdonisJS, run `node scripts/fixtures.mjs` in `demo/` and the tests again.
