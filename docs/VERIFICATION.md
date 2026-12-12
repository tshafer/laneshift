# Verification

Run on branch `tshafer/ws3-verify` (main with rounds 1 and 2), macOS arm64, PHP 8.5.8, Go 1.26.4, Rust 1.96, Node 26, Redis 7.0.0 (DBngin).
Re-run the live checks any time: `PORT=8190 PHP_PORT=8091 ./run.sh`, then `BASE=http://localhost:8190 scripts/crawl.sh`.

## 1. Test suites and builds

| Suite | Command | Result |
|---|---|---|
| PHP package | `composer install && vendor/bin/pest` | **pass**: 40 tests, 259 assertions |
| Demo app | `cd demo && vendor/bin/phpunit` | **pass**: 2 tests (was failing: no `APP_KEY` on a clean checkout; fixed in `demo/phpunit.xml`) |
| Rust crate | `cd crates/laneshift && cargo test` (Redis on a private port via `LANESHIFT_TEST_REDIS`) | **pass**: 28 tests (12 interop, 16 round2) |
| Go module | `cd go && go test ./...` (needs `redis-server` on PATH, the suite starts its own) | **pass**: 29 tests |
| Proxy | `cd proxy && go test ./...` | **pass**: 42 tests (+ `cmd/bench` ok) |
| Demo Go lane | `go build` | pass |
| Demo Rust lane | `cargo build` | pass (1 warning: unused `NaiveDate` in generated `models.rs`) |
| Docs | `npm ci && npm run build` | pass |
| Site | `npm ci && npm run build` | pass |

## 2. Live stack and crawl (`scripts/crawl.sh`)

Proxy `:8190`, Laravel `:8091`, Rust `:7101`, Go `:7102`, Redis `:6392` (`:8090` was taken by an unrelated process). Logged in as `demo@example.com`.
**67 passed, 1 failed.**

| Check | Result |
|---|---|
| Link crawl from `/`, `/site/`, `/demo/home`, `/docs/` | pass: 162 URLs, all 2xx/3xx |
| 14 demo pages render (`/demo/{home,routes,search,export,session,cache,queue,models,shadow,ops,edge,bench,doctor}`) + `/shop`, `/cart` | pass |
| Rust lane: `/search`, `/lane/rust/{session,products,cache,ping,sse,ws}` carry `X-Laneshift-Lane: rust` and real data | pass |
| Go lane: `/export/products.csv`, `/lane/go/{session,products,cache,ping,sse,ws}` carry `X-Laneshift-Lane: go` | pass |
| `/api/v2/products` (shadowed route) served by Rust | pass |
| CSRF: PHP-issued token verifies in php, rust and go; a wrong token is rejected | pass |
| Shared cache: value written by each lane read back by the other two | pass (9 reads) |
| Sanctum: token minted in the lane authenticates there (200), missing ability 403, bad or no token 401 (Rust and Go) | pass |
| Tracing: inbound `traceparent` continued by both lanes; request and trace ids on the response | pass |
| Maintenance: `down` from PHP gives 503 on rust, go and php routes, `up` restores | pass |
| Feature flags: flag set from PHP visible in the Go lane | pass |
| Feature flags: same flag visible in the Rust lane | **FAIL**, see bug 1 |
| Edge rate limit: 5 x 200 then 429 with `Retry-After` | pass |

## 3. The 19 features

Round 1 are the numbered docs pages; round 2 follow ARCHITECTURE §11-§20 (and the 8 round-2 cells on the site).

| # | Feature | Demo page | Docs | Verified live |
|---|---|---|---|---|
| 1 | Route map | `/demo/routes` | features/route-map | yes |
| 2 | Lane scaffolding / install | `/demo/ops` (make:lane) | features/scaffolding | page only |
| 3 | Sessions, auth, CSRF | `/demo/session` | features/sessions | yes |
| 4 | Proxy rules | `/demo/routes` | features/proxy | yes |
| 5 | Health contract | `/demo/doctor` | features/health | yes |
| 6 | Cache and locks | `/demo/cache` | features/cache | cache yes, locks page only |
| 7 | Queue bridge | `/demo/queue` | features/queue | page only |
| 8 | Model import | `/demo/models` | features/models | yes (`/lane/*/products`) |
| 9 | Shadow requests | `/demo/shadow` | features/shadow | yes |
| 10 | Doctor | `/demo/doctor` | features/doctor | page only |
| 11 | Sanctum tokens | `/lane/rust/lab`, `/lane/go/round2` (linked from demo home since this PR) | none | yes |
| 12 | Shared rate limiting (lane + edge) | `/demo/edge` | none | yes |
| 13 | Tracing and request ids | `/demo/edge` | none | yes |
| 14 | Maintenance mode | `/demo/ops` | none | yes |
| 15 | Feature flags | `/demo/ops` | none | Go yes, Rust no (bug 1) |
| 16 | Streaming (SSE, WebSocket) | `/demo/edge` | none | yes |
| 17 | Access log | `/demo/edge` | none | page only |
| 18 | Bench | `/demo/bench` | none | page only |
| 19 | make:lane, suggest, compose | `/demo/ops` | none | page only |

"page only" = the demo page renders with its lane calls answering, but `crawl.sh` does not drive the feature itself.

## 4. Fixed in this PR

- `demo/phpunit.xml`: no `APP_KEY`, so `demo` tests errored on a clean checkout.
- Site listed 8 "Reserved / lands with round 2" cells although round 2 is merged; filled with the shipped features (`site/src/main.js`).
- Sanctum had demo pages (served by the lanes) but nothing linked to them; added two cards to `/demo/home`.

## 5. Open (not fixed here)

1. **Rust lane ignores the §18 feature-flag contract.** `crates/laneshift/src/flags.rs` reads a Redis hash `laneshift:flags` (`HGET`/`HGETALL`); ARCHITECTURE §18 and the PHP/Go sides use the cache entry `<cache_prefix>laneshift:feature:<name>` (percentage, users, lanes). A flag set with `laneshift:flags set` or on `/demo/ops` never reaches Rust (`/lane/rust/flags` stays empty). Needs a §18 evaluator in the crate (cache read + crc32 bucket, the Go one is the model) and a demo-lane switch.
2. **Docs cover round 1 only.** No page for Sanctum, rate limiting, tracing, maintenance, flags, streaming, access log, bench, or `make:lane` / `suggest` / `compose`; `reference/commands.md` and the proxy flag table stop at round 1.
3. **Demo test suite is a skeleton** (one smoke test for `/demo/home`); the live behaviour is only covered by `scripts/crawl.sh`.
4. **Shared dev machine:** parallel workspaces run the same demo binaries; a stack can be killed from outside mid-run (seen twice here). Not a product bug; re-run the crawl on a quiet machine for a clean log.
