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
