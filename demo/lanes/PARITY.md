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
