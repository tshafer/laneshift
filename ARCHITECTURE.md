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

## 14. Rust lane, round 2: Sanctum, rate limits, tracing (`crates/laneshift`)
(Flags and maintenance are §11/§12, owned by the php workstream; the crate implements them as written there. Additions: `maintenance.bypass` in config turns on Laravel's `secret` bypass cookie, default off per §12; the 503 body is JSON `{"message":"Service Unavailable"}` for `Accept: ...json`.)
- **Sanctum**: `Authorization: Bearer <id>|<token>` (last case-insensitive `Bearer `, cut at `,`) -> row `id` in `personal_access_tokens`, `hash_equals(token, sha256(<token>))`; a bare token without `|` is looked up by hash. Rejected: `expires_at` past, `created_at` older than `sanctum.expiration` minutes, non-digit id, empty secret, deleted user. Abilities: JSON array, `*` = all. `last_used_at` is updated unless `sanctum.track_last_used_at=false`. Session cookie wins over a bearer token (Sanctum guard order). A token only yields `user_id` if `tokenable_type == sanctum.user_model` (default `App\Models\User`). Timestamps compared in UTC. API: `Laneshift::authenticate(headers) -> Auth::{Session,Token,Guest}`.
- **Rate limiter**: `Illuminate\Cache\RateLimiter` over the cache Redis store: counter key `<redis_prefix><cache_prefix><key>`, timer `<...><key>:timer` (value = reset unix time, TTL = decay), both raw integers, `<key>` first passed through `cleanRateLimiterKey` (`htmlentities` + `&xxx;` -> first letter). Named limiters (`throttle:api`) use `md5(name . key)`. Not covered: `ThrottleRequestsWithRedis`/`DurationLimiter` (different layout). API: `Laneshift::rate_limiter()`: `hit/attempts/too_many_attempts/remaining/available_in/clear/throttle`.
- **Tracing**: lanes adopt `X-Laneshift-Request-Id` (else mint a uuid) and the W3C `traceparent` (malformed/`ff`/all-zero = absent; own span id, caller's span becomes parent, flags kept), echo both on the response, and pass `traceparent` + request id to anything they call (`TraceContext::inject`). One JSON log line per request with `request_id`, `trace_id`, `span_id`. Optional OTLP/HTTP-JSON export when `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` (or `OTEL_EXPORTER_OTLP_ENDPOINT` + `/v1/traces`) is set; plain `http://` only. Go lane should do the same header handling.
