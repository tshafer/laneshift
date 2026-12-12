## Go lane (ws15-parity-go)

All through the proxy, `X-Laneshift-Lane: go`. Same shapes as Rust/PHP. Code: `demo/lanes/go/parity.go`.

| page | go endpoint | status |
|---|---|---|
| routes | `GET /lane/go/session` (existing), `GET /lane/go/info` | ok |
| search | `GET /lane/go/search?q=&limit=` (also `/search`) | new; results identical to `/lane/php/search` |
| export | `/export/products.{csv,json}` | existing |
| shop | `/lane/go/shop`, `/cart` | existing |
| session | `/lane/go/session`, `POST /lane/go/csrf` | existing |
| cache | `/lane/go/cache`, `/cache/remember`, `POST /lock` | existing |
| queue | `POST /lane/go/queue` | existing |
| models | `GET /lane/go/products?limit=` | existing |
| sanctum | `/lane/go/round2`, `POST /tokens`, `/me`, `/me/export` | existing |
| shadow | `GET /api/v2/products?q=` and `/lane/go/api/v2/products` (no `lane` field, so diff vs PHP is data only) | new |
| canary / canary-live | `/lane/go/canary/failing`, `/demo/canary-live/hit` | existing |
| fallback | whole lane answers (`pages.go`, `shop`, `inertia`) | existing |
| rcache | `GET /lane/go/rcache/catalog` (tag `products`), `POST /lane/go/rcache/product` (needs `X-Laneshift-Demo: 1`) | new; proxy only caches it if a route entry `cache: {tags:[products]}` points at it (config, not Go) |
| bench | `GET /lane/go/products`, `/lane/go/search`, `/lane/go/ping` | existing/new; bench results are `docs/bench/results.json` (harness output, not an endpoint) |
| console | `GET /lane/go/info` (`uptime_seconds`, `down`, `flags`, request id); stats stay at proxy `/__laneshift/stats` | new |
| signed | `GET /lane/go/signed/make`, `/signed/dl/{id}` | existing |
| crypt | `POST /lane/go/crypt`, `/crypt/decrypt`, `/hash`, `/hash/check` | existing (paths differ from Rust's `/crypt/encrypt`, `/hash/make`) |
| validation | `POST /lane/go/validate` | existing |
| contracts | `billing.invoice.*` via `registerContracts` | existing |
| resources | `GET /lane/go/resources?kind=` | existing (Rust path is `/products/page`) |
| storage | `/lane/go/storage/*`, `/tagged` | existing |
| broadcast | `POST /lane/go/broadcast/event`, `/auth`, `GET /received` | existing |
| inertia | `/lane/go/inertia` | existing |
| livewire | `GET /lane/go/search` (sibling list; same CSRF header works) + `GET /lane/go/info`. Livewire itself stays PHP-pinned | new |
| ops | `GET /lane/go/flags` (alias of `/features`), `/maintenance`, `POST /maintenance/{down,up}` | flags alias new |
| doctor | `GET /__laneshift/health` + `GET /lane/go/info` | new |
| edge | `/lane/go/sse`, `/ws`, `/ping`, `/rate-limit`, `/trace`, `/logs` | existing |

Cannot be a Go lane: `livewire` components and the PHP-side parts of `ops`/`doctor`/`console`/`routes` (artisan, config export, `laneshift:top`) are PHP by nature; the Go lane answers the probe endpoints above.

# Lane parity (demo pages x lanes)

Per-lane tables: page | endpoint | status.

## Rust lane (ws15-parity-rust)

Probe every endpoint with `X-Laneshift-Demo: 1` on POSTs; the proxy sets `X-Laneshift-Lane: rust` on every `/lane/rust/*` answer.

| page | rust endpoint | status |
|---|---|---|
| routes | `GET /lane/rust/info` (lane, version, pid, uptime, db/redis/maintenance checks) | new, curl-verified |
| search | `GET /search` | existing |
| export | `GET /lane/rust/export/products.csv`, `.json` (also `/export/products.*` if the route map points there) | new, curl-verified (same columns as Go) |
| shop | `GET /lane/rust/shop`, `/shop/{slug}`, `/cart` | existing |
| session | `GET /lane/rust/session`, `POST /lane/rust/csrf` | existing |
| cache | `/lane/rust/cache`, `/cache/remember`, `POST /lock` | existing |
| queue | `POST /lane/rust/queue` | existing |
| models | `GET /lane/rust/products` | existing |
| sanctum | `/lane/rust/lab`, `tokens`, `protected`, `whoami` | existing |
| shadow | `GET /api/v2/products` (shadowed route) | existing |
| canary | `GET /lane/rust/canary/failing` (state) | new, curl-verified; the canary route itself is a route-map entry, not a lane endpoint |
| canary-live | `GET /demo/canary-live/hit` (500 while switch on), `GET/POST /lane/rust/canary/failing?on=1` | new, curl-verified; route-map canary lane is still Go until ws14 adds a rust variant |
| fallback | `GET /lane/rust/info` + exported pages fallback | info new; fallback existing |
| rcache | `GET /lane/rust/tagged`, `POST /lane/rust/tagged/forget`, `GET /lane/rust/rcache/catalog` (tag `products`), `POST /lane/rust/rcache/product` | new, curl-verified; proxy-side caching needs the two new route-map rows in `demo/config/laneshift.php` (added) and a proxy restart |
| bench | `GET /lane/rust/ping`, `/lane/rust/products` | existing |
| console | `GET /lane/rust/info`, `/lane/rust/logs`, `/lane/rust/trace` | info new, rest existing |
| edge | `/lane/rust/ping`, `sse`, `ws`, `limited`, `trace`, `logs` | existing |
| signed | `/lane/rust/signed/*` | existing |
| crypt | `/lane/rust/crypt/*`, `/hash/*` | existing |
| validation | `POST /lane/rust/validate` | existing |
| contracts | contracts_impl router | existing |
| resources | `GET /lane/rust/products/page` | existing |
| storage | `/lane/rust/upload`, `uploads`, `s3/presign` | existing |
| broadcast | `/lane/rust/broadcast*` | existing |
| inertia | `/lane/rust/inertia`, `POST /lane/rust/inertia/items` | existing |
| livewire | `GET /lane/rust/info` (`siblings` = routes this lane serves next to the Livewire page) | new, curl-verified; Livewire itself is PHP-only |
| ops | `GET /lane/rust/features` (flags, Go shape, read-only), `GET /lane/rust/maintenance`, `POST /lane/rust/maintenance/down` and `/up` (writes the same down file as `artisan down`) | new, curl-verified |
| doctor | `GET /lane/rust/info` `.checks` | new, curl-verified |

Cannot do in Rust: **feature-flag writes** (`POST /lane/go/features` equivalent). The Rust crate's `Flags` is read-only by design (PHP writes the PHP-serialized record); `/lane/rust/features` reads them instead.

# Lane parity: PHP (ws15-parity-php)

Every endpoint the Rust and Go lanes serve under `/lane/<lane>/...` is served by the PHP lane at `/lane/php/...`, native Laravel, through the real proxy (`X-Laneshift-Lane: php`).
Code: `app/Http/Controllers/LaneParityController.php`, routes `routes/widgets/lane-php.php`, test `tests/Feature/LanePhpEndpointsTest.php`.

**Conventions**
- Where Rust and Go name or shape one thing differently, PHP serves **both paths** and answers with the **union of both bodies' keys** (so a page written for either shape works).
- POSTs need `X-Laneshift-Demo: 1` (Go style) **or** a valid `X-CSRF-TOKEN` (Rust style); they are CSRF-exempt otherwise. Session POSTs elsewhere keep Laravel CSRF.
- PHP keeps no memory between requests, so the log ring, canary switch, broadcast log and upload owners live in the Laravel cache (Redis).
- `/lane/php/maintenance*` and `/lane/php/info` are excepted from maintenance mode (they stay answerable while the app is down).

| page | endpoint (PHP lane) | status |
|---|---|---|
| routes | `GET /lane/php/info` (health, version, maintenance, flags, route count), `GET /lane/php/maintenance?path=` (reports whether a secret is set, never the secret) | ok |
| search | `GET /lane/php/search` | ok (existing) |
| export | `GET /lane/php/export/products.csv`, `.../products.json` (Go: `/export/products.*`) | ok |
| shop | `GET /lane/php/shop`, `/shop/{slug}`, `/cart` | ok (existing) |
| session | `GET /lane/php/session`, `POST /lane/php/csrf` | ok (existing) |
| cache | `GET/POST /lane/php/cache`, `GET /cache/remember`, `POST /lock` | ok (existing) |
| queue | `POST /lane/php/queue` | ok (existing) |
| models | `GET /lane/php/products` | ok (existing) |
| sanctum | `POST /lane/php/tokens`, `GET /whoami`, `GET /protected?ability=` (Rust shape), `GET /me`, `GET /me/export` (Go shape, Sanctum's 401/403 messages) | ok |
| shadow | `GET /api/v2/products` (the replay target), `GET /lane/php/ping` | ok (existing) |
| canary | `GET /lane/php/ping` (the 30 % canary target of `/lane/go/ping`) | ok (existing) |
| canary-live | `GET/POST /lane/php/canary/failing?on=1\|0` and `GET /demo/canary-live/hit` (500s while failing) | ok |
| fallback | `GET /lane/php/info`; the header lane menu (cookie `laneshift_lane`) | ok |
| rcache | `GET /lane/php/tagged` (cache entry in `config/laneshift.php`), `POST /lane/php/tagged/forget` | ok (MISS then HIT verified) |
| bench | `GET /lane/php/ping`, `GET /lane/php/products` | ok (existing) |
| console | `GET /lane/php/info`, `GET /lane/php/trace`, `GET /lane/php/logs` | ok |
| signed | `GET /lane/php/signed/link`, `POST /signed/verify`, `GET /signed/download/{id}`; Go names `GET /signed/make` | ok |
| crypt | `POST /lane/php/crypt/encrypt`, `/decrypt`, `/cookie`, `/hash/make`, `/hash/check`; Go names `POST /crypt`, `POST /hash` | ok |
| validation | `POST /lane/php/validate` | ok (existing) |
| contracts | PHP is already a lane of the matrix (`/demo/contracts/matrix` runs php, rust, go) | ok |
| resources | `GET /lane/php/resources` (Go), `GET /lane/php/products/page` (Rust); `kind=length\|simple\|cursor` | ok |
| storage | `GET /lane/php/uploads` (= Go `storage/list`), `POST /upload` (= Go `storage/upload`), `POST /uploads/delete` (= Go `storage/delete`), `GET /files/{disk}/{path}` (signed), `GET /s3/presign` (= Go `storage/s3`), `GET /round3`. Disks `demo-public` / `demo-private` map to Laravel `public` / `local`. | ok |
| broadcast | `POST /lane/php/broadcast` (Rust) / `/broadcast/event` (Go), `POST /broadcast/auth`, `GET /broadcast/log` (= Go `broadcast/received`) | ok, loopback only (see below) |
| inertia | `GET /lane/php/inertia`, `POST /lane/php/inertia/items` (same page as `/demo/inertia`) | ok |
| livewire | pinned to PHP by design; `GET /lane/php/info` reports `livewire_pinned`; the page's lane calls use `/lane/php/search` | ok |
| ops | `GET /lane/php/features` (= Rust `flags`), `POST /features`, `GET /maintenance`, `POST /maintenance/down`, `POST /maintenance/up` (real `artisan down/up`) | ok |
| doctor | `GET /lane/php/doctor` (runs `laneshift:doctor`) | ok (existing) |
| edge | `GET /lane/php/limited` (= Go `rate-limit`, 5 per 30 s, Laravel RateLimiter), `DELETE /limited` (= `POST /rate-limit/reset`), `GET /sse`, `GET /ping`, `GET /trace`, `GET /logs` | ok except WebSocket |

## What PHP cannot do
- **WebSocket** (`/lane/php/ws`, `/lane/php/broadcast/ws`): a PHP request is a process and cannot be upgraded. Both answer `426 {"lane":"php","websocket":false,...}`. The edge page's WebSocket row and the broadcast page's live socket are Rust/Go only; SSE works in PHP.
- **Real Reverb/Pusher delivery**: no `pusher-php-server` or Reverb here, so `broadcast` signs a genuine Pusher HTTP API request (`body_md5`, `string_to_sign`, HMAC-SHA256) and verifies it in-process (`mode: "loopback"`, the same stance as Go's loopback). Channel auth (`/broadcast/auth`) returns a real Pusher `key:signature`.
- **S3 presign**: no AWS SDK installed; the SigV4 query presign is computed by hand with sample credentials unless `AWS_*` is configured (nothing is contacted, like Go's sample disk).

## Known shape differences (not PHP's)
- Rust `/s3/presign` needs a `path` query (400 without) and Go `/storage/s3` answered 500 in this stack; PHP answers 200 with both lanes' keys.

## Docs widget endpoints

`POST /lane/{php,rust,go}/widgets/inertia` (runs the posted request through that lane's Inertia engine, writes nothing) and
`GET /demo/widgets/probe` (matched by no route, so the fallback lane answers; `?down=1` makes rust/go answer 503).
`GET /lane/php/widgets/{suggest,models}` are PHP only: they are artisan commands.

## Fallback lane (whole site, per visitor)

With the `laneshift_lane` cookie on `rust` or `go`, that lane answers every unrouted GET: the marketing site, the docs, `/shared/*`, `/art/*`, `/build/*`, the exported demo shells and `/shop`, `/shop/{slug}`, `/cart` (rendered natively). Same content types and cache policy in all three lanes. PHP-only routes are listed with reasons in `demo/serve-matrix.md`. Checked by `tests/Feature/ServeAllParityTest.php` (`LANESHIFT_TEST_BASE=...`).

# Security demo pages (ws21-pages-security)

`/demo/signed`, `/demo/crypt`, `/demo/validation`, `/demo/resources`, `/demo/storage`, `/demo/broadcast` are one page each, exported
shells served by php, rust or go; their live calls default to the lane that rendered them. The old `-rust` and `rust-` names redirect.
Every data call is a `/lane/{php,rust,go}/...` endpoint with one shared shape, so none needs a PHP-only fragment. Test:
`tests/Feature/SecurityLaneParityTest.php`.

- Broadcasting: PHP sends (`/lane/php/broadcast/signed`) but cannot hold a WebSocket, so the receiver is rust or go; the page says so.
- Go keeps two Go-only names for the docs widgets: `/lane/go/signed/make` (+ `/signed/dl/{id}`) and `/lane/go/resources` (`lanes/go/round3a_names.go`).
- This replaces the `signed`, `crypt`, `resources`, `storage` and `broadcast` rows of the older per-lane tables above where they differ.


## Framework pages: contracts, inertia, livewire (ws21)

Served by Rust and Go when they are the fallback lane; `tests/Feature/FrameworkPagesParityTest.php` checks all three lanes.

| page | from the lane | stays on PHP, and why |
|---|---|---|
| `/demo/contracts` | exported shell; `GET /demo/contracts/data?op=` (the JSON PHP produced at `demo:export-pages` time) | `POST /matrix` and `/break`: `laneshift:contracts:test` / `diff` are PHP tools |
| `/demo/inertia` | `GET /demo/inertia` (lane's own Inertia handler), `POST /lane/<lane>/inertia/items` | `/demo/inertia/start`: creates the Laravel session; `/build/*` (pinned for every page) |
| `/demo/livewire` | exported shell; search and CSRF calls go to the lane that built the page (Rust when PHP did) | `GET /demo/livewire/counter` + `/livewire/*`: PHP renders the component and signs its state for the request's origin |
