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
| fallback | `GET /lane/php/info`, `POST /demo/serve-all` | ok |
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
