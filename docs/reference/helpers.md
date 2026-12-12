# Helpers

A thin Laravel-flavoured layer over the raw lane libraries. Every helper expands to a raw call (shown as `// raw:`); the raw API stays untouched and is the explicit fast path.

Rust: `use laneshift::prelude::*;` (crate `laneshift`, helpers in `crates/laneshift/src/helpers/`).
Go: `import "github.com/dply-io/laneshift/go/helpers"` (package `helpers`, files in `go/helpers/`).
Names are identical: Rust `snake_case`, Go `PascalCase`. Seconds are plain integers everywhere.

> Status: names are final. The Go side (`go/helpers`) is implemented and tested for everything not marked round 3; round-3 rows are reserved names that get wrapped as those modules land on main.

## Boot

Boot once; it reads `LANESHIFT_CONFIG` (default `storage/laneshift/config.json`), `APP_KEY`, `REDIS_URL`, `CACHE_PREFIX`, `DATABASE_URL`, `SESSION_COOKIE`, `SESSION_DRIVER` the same way the raw `Config` does, connects, and returns an `App` (cheap to clone).

| | PHP | Rust | Go |
|---|---|---|---|
| boot | (framework) | `let app = boot().await?;` | `app, err := helpers.Boot()` |
| from raw | n/a | `App::new(ls)` | `helpers.New(cfg, rdb, db)` |
| raw handle | n/a | `app.raw()` -> `&Laneshift` | `app.Raw()` -> `*helpers.Raw` (`.Cache`, `.Queue`, `.Sessions`, `.Limiter`, `.Features`, `.Sanctum`, `.Redis`, `.DB`, ...) |

## Helpers vs Raw (names)

| Task | PHP | Rust helper | Go helper |
|---|---|---|---|
| cache get (typed) | `Cache::get('k')` | `app.cache().get::<T>("k").await?` -> `Option<T>` | `helpers.Get[T](app.Cache(), "k")` |
| cache put | `Cache::put('k', $v, 60)` | `app.cache().put("k", &v, 60).await?` | `app.Cache().Put("k", v, 60)` |
| cache remember | `Cache::remember('k', 60, fn)` | `app.cache().remember("k", 60, \|\| async { v }).await?` | `helpers.Remember(app.Cache(), "k", 60, fn)` |
| cache forget / has / add / increment | `forget has add increment` | `forget has add increment` | `Forget Has Add Increment` |
| lock (auto release) | `Cache::lock('n', 10)->get(fn)` | `app.lock("n", 10).get(\|\| async {..}).await?` -> `Option<T>` | `helpers.LockGet(app, "n", 10, fn)` |
| lock (wait) | `->block(5, fn)` | `app.lock("n", 10).block(5, \|\| async {..}).await?` | `helpers.LockBlock(app, "n", 10, 5, fn)` |
| session / auth | `auth()->id()`, `auth()->check()` | `ctx.user_id()`, `ctx.check()`, `ctx.guest()`, `ctx.session()` | `ctx.UserID()`, `ctx.Check()`, `ctx.Guest()`, `ctx.Session()` |
| csrf | `VerifyCsrfToken` | `Csrf` extractor / `ctx.csrf_ok()` | `app.Web()` / `ctx.CSRFOK()` |
| web stack (maintenance + trace + session + csrf) | `web` middleware group | `router.web(&app)` | `app.Web()(handler)` |
| request context | `request()` | `Ctx` extractor | `ctx := app.Ctx(r)` |
| queue push | `dispatch(new J)->onQueue('q')->delay(5)` | `app.queue().push("q", "name", &data).delay(5).await?` | `app.Queue().Push("q","name",data).Delay(5).Do()` |
| queue work | `queue:work` | `app.queue().handle("name", f); app.queue().work("q").await?` | `q.Handle("name", f); q.Work("q")` |
| rate limit | `throttle:api` / `RateLimiter::attempt` | `router.throttle(&app, "api", 60)` | `app.Throttle("api", 60)` |
| flags | `Flags::on('beta', $user)` | `app.flag("beta").on_for(user_id).await?`, `.on()` | `app.Flag("beta").OnFor(userID)`, `.On()` |
| sanctum | `$request->user()->tokenCan('x')` | `ctx.token()`, `ctx.can("x")`, `router.sanctum(&app, &["x"])` | `ctx.Token()`, `ctx.Can("x")`, `app.Sanctum("x")` |
| log with request id | `Log::info` | `ctx.log().info("msg", json!({..}))` | `ctx.Log().Info("msg", fields)` |
| validate (round 3) | `Validator::make` | `validate(&input, rules).await?`, `Validated<T>` extractor | `helpers.Validate(input, rules)` |
| signed (round 3) | `URL::signedRoute` | `signed_url(url, Some(secs))`, `signed_valid(&url)` | `helpers.SignedURL`, `helpers.SignedValid` |
| crypt / hash (round 3) | `encrypt() Hash::make` | `encrypt(&v)`, `decrypt::<T>(s)`, `hash_make(p)`, `hash_check(p,h)` | `Encrypt Decrypt HashMake HashCheck` |
| resource / paginate (round 3) | `Resource::make` | `resource(item)`, `paginate(items,total,per,page,path)` | `Resource Paginate` |
| storage (round 3) | `Storage::disk('s3')` | `app.storage("s3").put(path, bytes).await?` | `app.Storage("s3").Put(path, bytes)` |
| broadcast (round 3) | `broadcast(new E)` | `app.broadcast(&["chan"], "event", &data).await?` | `app.Broadcast(chans, "event", data)` |
| response cache tags (round 3) | `Cache::forgetTag` | `cache_tags(&["products"])`, `app.forget_tag("products")` | `helpers.CacheTags`, `app.ForgetTag` |

## When to use raw

Use raw when you need a custom key/prefix, non-serde `php::Value`, a connection you manage yourself, or the last percent in a hot loop. Helpers are optional; mixing is fine (`app.raw()`).

## Go

### Shape

```go
app := helpers.MustBoot()                       // LANESHIFT_CONFIG, APP_KEY, REDIS_URL, CACHE_PREFIX, DB_URL
http.ListenAndServe(":7002", app.Web()(mux))    // trace + maintenance + session + CSRF (419) + Ctx
```

- Package `helpers`; `app.Web()` / `app.Api()` (no CSRF) are plain `net/http` middleware. Exempt paths with `app.Web(helpers.Except("/hook/*"))`.
- `c := app.Ctx(r)` is the request context: it embeds `context.Context` and has `Session`, `Check`, `Guest`, `UserID`, `CSRFOK`, `Token`, `Can`, `Cache`, `Queue`, `Flag`, `Log`, `RequestID`.
- Typed cache uses generics instead of turbofish: `helpers.Get[int](c.Cache(), "visits")`. Scalars are stored natively (PHP can read them); other values are stored as JSON text.
- Contexts are baked in: `app.Cache()` lives as long as the app (`app.Close` cancels it), `c.Cache()` is bound to the request. No `ctx` argument on helper calls.
- `LockGet`/`LockBlock` take `app` or `c` and release the lock even if the closure panics.
- The database comes from `DB_URL` only when a SQL driver is linked in (`import _ "modernc.org/sqlite"`), or pass `helpers.WithDB(db)`. Sanctum needs it; without one `app.Sanctum()` answers 500 naming `DB_URL`.
- Throttle counts per user id, else per client IP, in the same Redis key Laravel's limiter uses. Use `app.ThrottleBy` for another key.
- Every helper's doc comment has a `raw:` line naming the call it expands to.

### Helpers vs Raw (Go snippets)

| Task | Helper | Raw (same effect) |
|---|---|---|
| boot | `app := helpers.MustBoot()` | `cfg, _ := laneshift.LoadConfig("")`, `rdb, _ := cfg.NewRedis()`, `NewCacheFromConfig`, `NewSessionManager`, `NewQueue`, `NewRateLimiter`, `NewFeatures`, `Maintenance{}`, `NewTracingFromConfig`, `NewSanctum` (~10 lines) |
| cache get | `n, ok, err := helpers.Get[int](c.Cache(), "k")` | `v, ok, err := cache.Get(ctx, "k")` then assert `v.(int64)` |
| cache put | `c.Cache().Put("k", v, 60)` | `cache.Put(ctx, "k", v, 60*time.Second)` |
| remember | `helpers.Remember(c.Cache(), "k", 60, fn)` | `cache.Remember(ctx, "k", 60*time.Second, func() (any, error))` + assertion |
| lock | `helpers.LockGet(c, "n", 10, fn)` | `l := cache.Lock("n", 10*time.Second); ok, _ := l.Acquire(ctx); defer l.Release(ctx)` |
| session / auth | `id, ok := c.UserID()`, `c.Check()` | `s := laneshift.FromContext(r.Context()); id, ok := s.UserIDInt()` |
| csrf | `app.Web()` or `c.CSRFOK()` | `sessions.CSRFMiddleware(h)` or `sessions.VerifyCSRF(r, s)` |
| web stack | `app.Web()(mux)` | `tracing.Middleware(maint.Middleware(sessions.Middleware(sessions.CSRFMiddleware(mux))))` |
| queue push | `c.Queue().Push("q", "send", data).Delay(5).Do()` | `queue.Push(ctx, "q", "send", "send", data, 5*time.Second)` |
| queue work | `helpers.On(q, "send", func(ctx, d T) error); q.Work("q")` | `queue.Work(ctx, "q", func(ctx, j *Job) error { j.Decode(&d); ... })` |
| rate limit | `app.Throttle("api", 60)(h)` | `limiter.Throttle("api", func(r) []Limit { return []Limit{PerMinute(60).By(key)} })(h)` |
| flags | `app.Flag("beta").OnFor(id)` | `features.Enabled(ctx, "beta", laneshift.Who{UserID: id, Lane: "go"})` |
| sanctum | `app.Sanctum("read")(h)`, `c.Can("x")` | `sanctum.Middleware("read")(h)`, `TokenFromContext(ctx).Can("x")` |
| log | `c.Log().Info("msg", "k", v)` | `laneshift.LoggerFromContext(ctx).InfoContext(ctx, "msg", "k", v)` |

### Benchmarks: helper vs raw

`go test ./go/helpers -run xxx -bench . -benchmem` against a local Redis, a 14-thread laptop, Go 1.26, median of 8 runs of 2 s each. Both sides do the same Redis round trips; Redis dominates every number below.

| Benchmark | Raw | Helper | Delta | Allocs raw / helper |
|---|---|---|---|---|
| cache get (string) | 23.0 µs | 22.5 µs | -2.0% | 15 / 15 |
| cache get (int) | 22.7 µs | 22.5 µs | -0.9% | 11 / 12 |
| cache put | 23.3 µs | 23.4 µs | +0.6% | 18 / 18 |
| lock (acquire + release) | 51.8 µs | 51.7 µs | -0.2% | 28 / 28 |
| session load (cookie to user id) | 29.9 µs | 29.4 µs | -1.6% | 103 / 104 |
| full web stack per request | 61.8 µs | 61.9 µs | +0.1% | 158 / 161 |
| throttle | 117.5 µs | 110.1 µs | -6.3% (noise) | 81 / 81 |
| queue push | 38.5 µs | 38.6 µs | +0.2% | 141 / 141 |
| flag check | 23.1 µs | 23.3 µs | +0.7% | 33 / 33 |

Reading it honestly: every difference is inside run-to-run noise (single runs on this laptop swung by up to 10%; the medians do not). The helpers add a seconds-to-`Duration` conversion, one generic type assertion and, for `Ctx`, one small allocation per request (+1 to +3 allocations, about +80 to +450 bytes), all far below one Redis round trip (about 20 µs). The one measurable cost is `Get[T]` for a struct: it must decode JSON, exactly what you would write by hand (equal allocations). Validate is not benchmarked yet because the round-3 validation module has not landed on main.

### When to use raw (Go)

- You need a custom cache key or prefix, a `context.Context` with its own deadline per call, or `time.Duration` precision finer than a second.
- You read PHP values you do not want decoded (`laneshift.Array`, serialized objects).
- You manage the Redis client or `*sql.DB` yourself (`helpers.New(cfg, rdb, db)` accepts them, and `app.Raw()` hands them back).
- A hot loop where you want to batch or pipeline Redis calls yourself.
- The demo lane (`demo/lanes/go`) uses helpers everywhere except `GET /lane/go/cache/remember` and `POST /lane/go/lock`, which are left raw and labelled so you can compare. See also `go/examples/go-helpers`.

Mixing is fine: the helpers hold the raw objects, so `app.Raw().Cache` is the same cache `app.Cache()` wraps.
