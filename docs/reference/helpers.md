# Helpers

A thin Laravel-flavoured layer over the raw lane libraries: common tasks in one to three lines, same names in both lanes. Every helper expands to a raw call (shown as `raw:`), and the raw API is untouched. It stays the explicit fast path; you can mix both in one handler.

| | Rust | Go |
|---|---|---|
| import | `use laneshift::prelude::*;` | `import "github.com/dply-io/laneshift/go/helpers"` |
| files | `crates/laneshift/src/{helpers,prelude}` | `go/helpers/` |
| naming | `snake_case` | `PascalCase` |
| seconds | plain integers | plain integers |
| typed values | serde generics (`get::<T>`) | generics (`helpers.Get[T](ctx, c, key)`; Go methods cannot take type parameters) |
| middleware | `router.web(&app)` (axum) | `app.Web()(handler)` (net/http) |
| request context | `Ctx` extractor | `ctx := app.Ctx(r)` |

Differences that are the language, not the design: Go passes a `context.Context` first and returns `(value, ok, err)`; Rust returns `Result<Option<T>>`. Rust cache and queue accessors are methods (`app.cache()`), Go's are fields (`app.Cache`).

## Boot

Boot once. It reads the same env/config the lane already uses: `LANESHIFT_CONFIG` (default `storage/laneshift/config.json`), `APP_KEY`, `REDIS_URL`, `CACHE_PREFIX`, `DATABASE_URL`, `SESSION_COOKIE`, `SESSION_DRIVER`. No URL or prefix is passed around afterwards.

| | PHP | Rust | Go |
|---|---|---|---|
| boot | (the framework) | `let app = boot().await?;` | `app, err := helpers.Boot()` / `helpers.MustBoot()` |
| global handle | `app()` | `app()` after `boot()` | keep the `*App` |
| from a raw handle | n/a | `App::new(ls)` | `helpers.Boot(helpers.WithRedis(rdb), helpers.WithDB(db))` |
| raw handle | n/a | `app.raw()` -> `&Laneshift` | `app.Raw*` / `app.Cache.Raw()` |

```rust
// raw: Config::load(path) + env overrides + Laneshift::connect(cfg).await
let app = boot().await?;
```

## Helpers vs Raw

Each row: what you write with the helper, then the raw call it expands to.

### Cache: get / put / remember / forget

```php
Cache::put('prod:7', $p, 60);  $p = Cache::get('prod:7');  Cache::forget('prod:7');
$p = Cache::remember('prod:7', 60, fn () => load(7));
```
```rust
// helper
app.cache().put("prod:7", &p, 60).await?;
let p: Option<Product> = app.cache().get("prod:7").await?;
let p: Product = app.cache().remember("prod:7", 60, || async { load(7) }).await?;
app.cache().forget("prod:7").await?;
// raw: Cache::connect(&url, "laravel_cache:").await?; c.put(key, &Value, Duration::from_secs(60)).await?;
//      c.get(key).await? -> Option<Value> (decode yourself)
```
```go
// helper
app.Cache.Put(ctx, "prod:7", p, 60)
p, ok, err := helpers.Get[Product](ctx, app.Cache, "prod:7")
p, err := helpers.Remember(ctx, app.Cache, "prod:7", 60, func() (Product, error) { return load(7) })
app.Cache.Forget(ctx, "prod:7")
// raw: c.Put(ctx, key, value, 60*time.Second); v, ok, err := c.Get(ctx, key) // v is any
```

Also: `has`, `add` (only if absent), `increment`, `get_or`, `pull`, `forever`, `remember_forever`. Values are stored the way Laravel stores them (ints raw, everything else PHP-serialized), so PHP reads what the lanes write.

### Lock

```php
Cache::lock('import', 10)->get(fn () => import());        // null if held
Cache::lock('import', 10)->block(5, fn () => import());   // waits up to 5 s
```
```rust
let out: Option<_> = app.lock("import", 10).get(|| async { import().await }).await?;    // None: someone holds it
let out: Option<_> = app.lock("import", 10).block(5, || async { import().await }).await?; // None: timed out
// raw: let g = Lock::acquire(&cache, "import", Duration::from_secs(10)).await?; ... g.release().await?;
```
```go
ok, err := app.Cache.Lock(ctx, "import", 10, func() error { return doImport() })           // ok=false: held
ok, err := app.Cache.LockBlock(ctx, "import", 10, 5, func() error { return doImport() })   // waits up to 5 s
// raw: l, err := c.Lock(ctx, "import", 10*time.Second); defer l.Release(ctx)
```

The closure form releases automatically (compare-and-delete, same Lua as Laravel's `RedisLock`); if the process dies, the TTL does.

### Session, auth, CSRF, maintenance, trace: the `web` group

```php
Route::middleware('web')->group(...);   // + auth()->id(), auth()->check()
```
```rust
let router = Router::new().route("/me", get(me)).web(&app);          // trace + maintenance + session + CSRF (419)
let router = Router::new().route("/api/x", post(x)).web_api(&app);   // same, no CSRF
async fn me(ctx: Ctx) -> String { format!("{:?} {}", ctx.user_id(), ctx.request_id()) }
async fn save(_: Csrf, auth: Auth) -> String { auth.id().to_string() }  // 419 / 401 as extractors
// raw: from_fn(trace_layer), from_fn_with_state(ls, maintenance_layer), Session::load(&ls, &headers).await?, verify_csrf(&ls, &headers, None, &s)
```
```go
http.ListenAndServe(":7002", app.Web()(mux))        // request id + trace + maintenance + session + CSRF (419)
api := app.Api()(apiMux)                            // same, no CSRF
c := app.Ctx(r); c.UserID(); c.Check(); c.Guest(); c.VerifyCSRF(); c.RequestID()
// raw: sessions.Load(r), sessions.VerifyCSRF(r, sess), laneshift.Maintenance(...), laneshift.Trace(...)
```

`Ctx` methods: `user_id check guest session csrf_ok request_id trace token can log flag app`. Layer order in axum: later `.layer`s wrap earlier ones, so write `router.sanctum(..).throttle(..).web(&app)` (web outermost). Rust `Auth` is the extractor that requires a logged-in user; the raw `laneshift::Auth` enum is a different type (the prelude does not export it).

### Queue

```php
RunLaneJob::dispatch('rust', 'thumb', $data)->onQueue('rust')->delay(5);
```
```rust
app.queue().push("rust", "thumb", &json!({"id": 5})).delay(5).await?;   // .to("go") to address another lane
app.queue().handle("thumb", |job| async move { resize(job.args).await.map_err(|e| e.to_string()) });
app.queue().work("rust").await?;                                          // dispatches by handler name
// raw: q.push(queue, display_name, handler, &data, Some(delay)).await?; q.work(queue, |job| async { .. }).await?
```
```go
app.Queue.Push(ctx, "rust", "thumb", data, 5)          // PushTo(ctx, queue, lane, handler, data, delay)
app.Queue.Handle("thumb", func(ctx context.Context, j *laneshift.Job) error { return resize(j) })
helpers.On(app.Queue, "thumb", func(ctx context.Context, d Thumb) error { return resize(d) }) // typed
app.Queue.Work(ctx, "rust")
// raw: q.Push(ctx, ...); q.Work(ctx, queue, handler)
```

### Rate limit

```php
Route::middleware('throttle:api,60')->group(...);
```
```rust
Router::new().route("/api/x", get(x)).throttle(&app, "api", 60)     // 429 + Retry-After, same Redis keys as RateLimiter
// raw: rate_limiter().throttle(&named_key("api", by), 60, Duration::from_secs(60)).await?
```
```go
http.Handle("/api/x", app.Throttle("api", 60)(h))
// raw: limiter.Throttle(ctx, key, 60, time.Minute)
```

Key = `md5(name . by)` with `by` = user id, else the client IP (right-most `X-Forwarded-For` hop, set by the laneshift proxy; lanes bind 127.0.0.1).

### Feature flags

```php
Flags::on('beta', $user);
```
```rust
if app.flag("beta").on_for(user_id).await? { .. }       // or ctx.flag("beta").await? for the current user
// raw: flags.value("beta").await? + the ARCHITECTURE §18 rules (users, lanes, percentage, crc32)
```
```go
if app.Flag("beta").OnFor(ctx, userID) { .. }
```

### Sanctum

```php
$request->user()->tokenCan('write');   // middleware: auth:sanctum + abilities:write
```
```rust
Router::new().route("/w", post(w)).sanctum(&["write"]).web_api(&app)   // 401 Unauthenticated. / 403 Invalid ability provided.
ctx.token(); ctx.can("write");
// raw: app.raw().authenticate(&headers).await? -> Auth::Token(t); t.can("write")
```
```go
http.Handle("/w", app.AuthSanctum("write")(h));  c.Token(); c.Can("write")
```

### Log with request id

```php
Log::info('done', ['id' => 5]);
```
```rust
ctx.log().info("done", json!({"id": 5}));   // one JSON line with request_id, trace_id, span_id
// raw: trace::log("info", &trace_context, "done", fields)
```
```go
c.Info("done", "id", 5)   // slog with request_id/trace_id
```

### Round 3 helpers

The round-3 modules (validation, signed URLs, crypt/hash, resources, storage, broadcasting, response-cache tags) are wrapped as they merge to `main`; this section lists what has landed.

Not wrapped yet: no round-3 Rust module (`signed`, `hash`/`crypt` Encrypter API, `validation`, `resource`, `storage`, `broadcast`) was on `main` when this page was written. Planned names, mirrored in Go as PascalCase, added as each lands:

| Task | PHP | Rust | Go |
|---|---|---|---|
| validate | `Validator::make` | `validate(&input, rules)?`, `Validated<T>` extractor | `helpers.Validate(input, rules)` |
| signed URL | `URL::signedRoute` | `signed_url(url, Some(secs))`, `signed_valid(&url)` | `helpers.SignedURL`, `helpers.SignedValid` |
| crypt / hash | `encrypt() Hash::make` | `encrypt(&v)`, `decrypt::<T>(s)`, `hash_make(p)`, `hash_check(p, h)` | `Encrypt Decrypt HashMake HashCheck` |
| resource / paginate | `Resource::make` | `resource(item)`, `paginate(items, total, per, page, path)` | `Resource Paginate` |
| storage | `Storage::disk('s3')` | `app.storage("s3").put(path, bytes).await?` | `app.Storage("s3").Put(...)` |
| broadcast | `broadcast(new E)` | `app.broadcast(&["chan"], "event", &data).await?` | `app.Broadcast(chans, "event", data)` |
| response cache tags | `Cache::forgetTag` | `cache_tags(&["products"])`, `app.forget_tag("products")` | `helpers.CacheTags`, `app.ForgetTag` |

## Cost: helper vs raw

Benchmarks: `cargo bench --features axum --bench helpers` (criterion, Redis on localhost) and `go test -bench . ./go/helpers`.

Design rule: a helper adds no Redis round trip and no extra allocation beyond what its typing needs. What it can add is CPU for typed values (serde). Measured with criterion on an Apple-silicon laptop (CPU-only groups, `-- codec`):

| Case | raw | helper | overhead |
|---|---|---|---|
| decode a cached `String` (`Value` -> `String`) | ~0.46 µs | ~0.63 µs | +0.2 µs (+38%), invisible next to a ~60 µs Redis round trip |
| decode + encode a 4-field struct (serde in and out) | ~9 µs | ~32 µs | +22 µs: the helper goes `Value` -> JSON -> struct and back, the raw call never builds your struct |
| `web_api(&app)` vs the same three layers written by hand | ~51 µs | ~36 µs | within noise, same layers |

Cache `get`/`put`, `lock` and the session load issue the same Redis commands as the raw calls (a `GET`, a `SETEX`, `SET NX PX` + the release script, the session `GET`), so over a real network the difference is the CPU line above, not extra latency. Practical reading: strings and numbers cost nothing you can measure; large structs cost tens of microseconds, so keep those on the raw `Value` path (or cache a pre-serialized string) in hot loops.

Honest caveat: the Redis-bound groups (`cache_get`, `cache_put`, `lock`) were run while the host was at load average ~500 (many agents building), which turned microsecond round trips into milliseconds, so those wall-clock numbers are not reported. Re-run `cargo bench --features axum --bench helpers` on a quiet machine to fill them in; the Go side reports with `go test -bench . ./go/helpers`.

## When to use raw

- A hot loop where the last few microseconds count: call the raw API directly (`app.raw().cache()?.get(..)`), skip serde.
- You need `php::Value` / `any` as-is (reading PHP objects or odd shapes) or a key outside the cache prefix.
- You manage the connection yourself (custom pool, your own Redis client) or want a layer subset (only trace + maintenance, no session lookup: the demo's `/search` does this).
- Anything the helpers do not wrap: they are additive, never a replacement.

Everything else: use the helper.
