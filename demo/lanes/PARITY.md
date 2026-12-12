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
