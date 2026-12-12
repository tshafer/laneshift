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

## 11. Edge: streaming, tracing, rate limit, bench (proxy round 2)
**Streaming.** `Accept: text/event-stream` / `Content-Type: text/event-stream` responses are flushed per write (no buffering; `X-Accel-Buffering: no` added). A single `Upgrade: websocket` request (no body) is tunnelled: the proxy replays the handshake to the lane, requires a `101` with `Upgrade: websocket`, then hijacks and pipes bytes both ways. A non-101 answer is relayed as a normal response; any other `Upgrade` is rejected. No server read/write timeout; instead dial 5s, response-header 60s, WS handshake 10s, stream idle 5m (flags `--dial-timeout --header-timeout --ws-handshake-timeout --stream-idle-timeout`). Shadowing is skipped for SSE. Lanes need no change.

**Request id and trace.** Every request gets `X-Laneshift-Request-Id` (an inbound valid one is kept) and a W3C `traceparent` (an inbound valid one is joined: same trace id and flags, new span id; `tracestate` is forwarded). Lanes receive both headers; the client gets `X-Laneshift-Request-Id`, `X-Laneshift-Trace-Id`, `X-Laneshift-Lane` back. Shadow requests share the trace with their own span.

**Access log.** `--access-log` (default `-` = stdout, `off` disables, else an appended file): one JSON object per request with `ts, request_id, trace_id, span_id, parent_span_id, method, path, query (sensitive keys redacted), status, bytes, duration_ms, lane, route, remote, user_agent, kind (http|sse|websocket), rate_limited, shadow, error`.

**Edge rate limit.** Optional. Route level `rate_limit: {max, window}` (window in seconds) and top level `rate_limit: {redis, prefix, default: {max, window}}`. `redis` falls back to `--redis`/`$REDIS_URL`, `prefix` to `--cache-prefix`/`$CACHE_PREFIX` (Laravel's `cache.prefix`; the proxy cannot read it itself). The proxy uses the keys Laravel's `RateLimiter` uses so both tiers share one counter: `<prefix>sha1("|"+ip)` for the plain throttle (named limiters: `<prefix>md5(name+ip)`), the hit count in that key and its expiry marker in `<key>:timer`, raw integers, updated atomically by a Lua script. Blocked requests do not increment. Over the limit: `429` JSON with `Retry-After`, `X-RateLimit-Limit/Remaining/Reset`, `X-Served-By: proxy`. Redis errors fail open. Client IP is the TCP peer; the proxy is the edge and does not trust inbound `X-Forwarded-For`.
**Contract note for the php workstream:** `RouteMap::export()` currently drops `rate_limit`; it should pass route-level and top-level `rate_limit` through. Until then the demo adds them in `php artisan demo:export-config`.

**Bench.** `laneshift-bench` (`proxy/cmd/bench`) measures one endpoint implemented in every lane through the proxy (and with `--direct` straight at each lane) and writes `docs/bench/results.json` (machine, methodology, p50/p95/p99, req/s). Never hand-edit it; the demo page `/demo/bench` renders the file.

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
