# Helpers

A thin Laravel-flavoured layer over the raw lane libraries. Every helper expands to a raw call (shown as `// raw:`); the raw API stays untouched and is the explicit fast path.

Rust: `use laneshift::prelude::*;` (crate `laneshift`, helpers in `crates/laneshift/src/helpers/`).
Go: `import "github.com/tshafer/laneshift/go/helpers"` (package `helpers`, files in `go/helpers/`).
Names are identical: Rust `snake_case`, Go `PascalCase`. Seconds are plain integers everywhere.

> Status: API skeleton (names are final, bodies land with the PR). The Go side mirrors this table exactly.

## Boot

Boot once; it reads `LANESHIFT_CONFIG` (default `storage/laneshift/config.json`), `APP_KEY`, `REDIS_URL`, `CACHE_PREFIX`, `DATABASE_URL`, `SESSION_COOKIE`, `SESSION_DRIVER` the same way the raw `Config` does, connects, and returns an `App` (cheap to clone).

| | PHP | Rust | Go |
|---|---|---|---|
| boot | (framework) | `let app = boot().await?;` | `app, err := helpers.Boot()` |
| from raw | n/a | `App::new(ls)` | `helpers.New(ls)` |
| raw handle | n/a | `app.raw()` -> `&Laneshift` | `app.Raw()` -> `*laneshift.Laneshift` |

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

Full side-by-side snippets and benchmark numbers follow in the finished version.
