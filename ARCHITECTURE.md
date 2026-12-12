# laneshift contract

Every workstream codes against this file. Change it only in its own PR/commit and say so.

## Lanes
`php` (default, Laravel), `rust`, `go`. A lane service is an HTTP server on `127.0.0.1:<port>`; the proxy sends it the original request unchanged plus headers:
`X-Laneshift-Lane`, `X-Laneshift-Request-Id`, `X-Forwarded-*`.

## 1. Route map — `config/laneshift.php`
```php
return [
  'lanes' => ['rust' => ['url' => 'http://127.0.0.1:7001'], 'go' => ['url' => 'http://127.0.0.1:7002']],
  'routes' => [               // first match wins; PHP is the fallback
    ['path' => '/search*',  'lane' => 'rust'],
    ['path' => '/export/*', 'lane' => 'go', 'methods' => ['GET','POST']],
    ['path' => '/api/v2/*', 'lane' => 'rust', 'shadow' => true],   // see 9
  ],
  'shadow' => ['sample' => 0.1, 'report' => storage_path('laneshift/shadow.jsonl')],
];
```
`path` globs: `*` matches any chars incl. `/`. PHP class `Laneshift\RouteMap` loads/validates it; Rust and Go read the same file via `laneshift:export-config` → `storage/laneshift/config.json` (same shape, JSON).

## 3. Shared sessions, auth, CSRF
- Cookie: Laravel encrypted cookie (AES-256-CBC/GCM per `APP_KEY`, `base64:` prefix handled, `APP_PREVIOUS_KEYS` tried), payload is `session_id` (HMAC cookie-value-prefix handling as in Laravel 11/12 `EncryptCookies`).
- Stores: `redis` and `database` (`sessions` table). PHP-serialized payload (`serialize`) is the default; lanes must decode it (`login_web_<hash>` key = user id; `_token` = CSRF token).
- CSRF: `X-CSRF-TOKEN` / `X-XSRF-TOKEN` header or `_token` field checked against the session `_token`.
- Public API in both libs: `Session::load(request) -> Session{id, user_id: Option, csrf_token, get(key)}`, `verify_csrf(request, session) -> bool`.

## 6. Cache and locks
Same Redis keys as Laravel: `<cache_prefix><key>`; values PHP-serialized (or raw ints). Lock = `<prefix><name>` key with owner token, `SET NX PX`; release via compare-and-delete Lua (same as Laravel `RedisLock`). API: `Cache::get/put/forget/remember`, `Lock::acquire(name, ttl) -> Option<Guard>`.

## 7. Queue bridge
Laravel Redis queue format: list `queues:<name>`, delayed zset `queues:<name>:delayed`, reserved `queues:<name>:reserved`. Job payload JSON = Laravel's (`uuid, displayName, job, maxTries, data{commandName, command}, attempts, id`). Lane API: `Queue::push(queue, display_name, handler, data, delay)` pushes a payload with `job = Laneshift\Jobs\LaneJob`-style handler class `Laneshift\Bridge\RunLaneJob`; and `Queue::work(queue, handler_fn)` consumes jobs addressed to a lane (`data.lane = "rust"|"go"`). Failures write to `failed_jobs` (uuid, connection, queue, payload, exception, failed_at).

## 8. Model import — `php artisan laneshift:models`
Reads Eloquent models + DB schema, emits `lanes/rust/src/models.rs` (serde + sqlx `FromRow`) and `lanes/go/models/models.go` (struct tags `db:"" json:""`). Casts map: int→i64/int64, bool→bool, datetime→chrono DateTime<Utc>/time.Time, json/array→serde_json::Value/json.RawMessage, decimal→String.

## 9. Shadow requests
The proxy tier is a small Go binary `laneshift-proxy` (own module `proxy/`) that implements the route map, forwards, and for routes with `shadow: true` also replays the request to the PHP lane (GET/HEAD only, sampled), diffing status, normalized body (JSON-key-sorted), and latency → appends JSON lines to the report file. `laneshift:shadow:report` (PHP) summarizes. `laneshift:proxy` also still generates Caddy/Nginx/Traefik snippets for people who don't use the binary.

## 10. Doctor — `php artisan laneshift:doctor`
Checks: config valid, APP_KEY present, session driver supported, `failed_jobs`/`jobs`/`sessions`/`migrations` columns, each lane URL answers `GET /__laneshift/health` → `{"ok":true,"lane":"rust"}`, proxy rules in sync with route map. Exit code non-zero on failure.

## 11. Feature flags (round 2)
One Redis HASH shared by PHP and every lane: key `<redis_prefix>laneshift:flags` (`redis_prefix` = Laravel's `database.redis.options.prefix`, i.e. `REDIS_PREFIX`; the same prefix lanes already use for queue keys), **field = flag name, value = JSON** (`true`, `false`, `25`, `"beta"`, an object...).
- Lane read: `HGET <prefix>laneshift:flags <name>`. Missing field = off. Truthy = JSON `true`, non-zero number, non-empty string, array/object; `false`, `0`, `""`, `null` = off. Percentages/variants are the lane's business: the value is opaque to the store.
- PHP: `Laneshift\Flags` (`enabled/get/set/forget/all`, container singleton, connection `laneshift.flags.connection`) and `php artisan laneshift:flags list|set|forget`. Writers: PHP only; lanes only read.

## 12. Maintenance mode (round 2)
Lanes honor `php artisan down` by reading Laravel's own file, `storage/framework/down` (override path with env `LANESHIFT_DOWN_FILE`; read per request, so `up`/`down` take effect immediately). JSON keys used: `status` (default 503), `retry` (`Retry-After`), `refresh` (`Refresh`), `redirect` (302 unless the request is already there), `template` (HTML body), `except` (paths, `*` = any chars, compared with leading/trailing `/` trimmed).
- Always exempt: `GET /__laneshift/health`, which stays `200` and gains `"maintenance": true|false` (`ok`/`lane` unchanged, so doctor still passes).
- Otherwise: `template` HTML, else `{"message":"Service Unavailable"}` for `Accept: ...json`, else plain `Service Unavailable`.
- Not honored: `secret` bypass cookies (the proxy/PHP tier owns that); a lane under `down` answers 503 even to a bypassing admin.
- Reference implementation: `Laneshift\Maintenance::decide()`; the `make:lane` scaffolds (Rust, Go) implement the same rules and are tested against real `artisan down`.

## 13. Round-2 PHP commands
- `laneshift:make:lane rust|go <name> [--route=/x/*]` -> `lanes/<name>/` (health, maintenance, flags, `--route` example handler, models from `laneshift:models`; wires `config/laneshift.php` when it is the published shape). Scaffolds are dependency-free beyond std (+ serde_json for Rust).
- `laneshift:suggest [--json] [--limit=N]` ranks `route:list --json` + shadow report: `safe` (read-only, stateless, no auth, no shadow diffs) and `value` (shadowed PHP p95 latency x traffic, name hints otherwise).
- `laneshift:compose` -> `docker-compose.laneshift.yml` + `docker/{php,rust,go,proxy}.Dockerfile`; lane dir/binary come from `laneshift.dev.lanes.<kind>.cwd`; lanes get `LANESHIFT_CONFIG`, `LANESHIFT_DOWN_FILE`, `REDIS_URL`, `HOST=0.0.0.0` and a read-only mount of `./storage`.
- Shadow report reader accepts both the proxy's nested `primary{lane,status,ms}`/`shadow{...}` lines and flat `lane_ms`/`php_ms`.

## Layout and ownership
```
src/                    PHP package (Laneshift\)          — workstream php
crates/laneshift/       Rust helper crate                  — workstream rust
go/                     Go module github.com/tshafer/laneshift/go — workstream go
proxy/                  Go proxy + shadow binary           — workstream proxy
demo/                   demo Laravel app + rust/ + go/ lanes — after the above
docs/  site/            docs + marketing site              — after the above
```
Each workstream stays inside its directory; touch others only via a note to the coordinator. Every lane serves `/__laneshift/health`. Commit small, push your branch, open a PR to `main`.
