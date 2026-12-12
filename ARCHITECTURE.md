# laneshift contract

Every workstream codes against this file. Change it only in its own PR/commit and say so.

## Lanes
`php` (default, Laravel), `rust`, `go`. A lane service is an HTTP server on `127.0.0.1:<port>`; the proxy sends it the original request unchanged plus headers:
`X-Laneshift-Lane`, `X-Laneshift-Request-Id`, `X-Forwarded-*`. `laneshift-proxy` is the edge and rewrites `X-Forwarded-*` itself, except that `X-Forwarded-Proto`/`-Host` from a loopback peer (a local TLS terminator such as Paddock or Caddy) are kept, so lanes see https.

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

## 11. Sanctum token auth
Lanes authenticate `Authorization: Bearer <id>|<secret>` against Laravel's `personal_access_tokens` table, exactly like `Laravel\Sanctum\PersonalAccessToken::findToken()`: row `id` + `hash_equals(token, sha256(secret))`; a bare token without `|` is looked up by `sha256(token)`. A token is rejected when `expires_at` is past, when `created_at` is older than `sanctum.expiration` minutes, or when `tokenable_type` is not the configured provider model. On success `last_used_at`/`updated_at` are written. Abilities are the JSON array in `abilities` (`*` = all). Tokens minted by a lane are `<id>|<40 random chars><crc32b hex>` stored as sha256, so Laravel accepts them. Cookie-session fallback (Sanctum's stateful guard) is **off** unless stateful domains are configured, and then requires a matching `Referer`/`Origin` host plus CSRF proof on unsafe methods.
API: Rust/Go `Sanctum::authenticate(request) -> AccessToken{id, tokenable_type, tokenable_id, name, abilities, last_used_at}`, `can(ability)`, `create_token(...)`, `revoke(id)`, middleware `sanctum.middleware(abilities...)` (401 `{"message":"Unauthenticated."}`, 403 `{"message":"Invalid ability provided."}`).

## 12. Shared rate limiting
Same Redis keys and layout as `Illuminate\Cache\RateLimiter`: counter `<cache_prefix><clean(key)>` (raw integer, ttl = decay) and timer `<cache_prefix><clean(key)>:timer` (raw unix timestamp), `clean(key) = preg_replace('/&([a-z])[a-z]+;/i', '$1', htmlentities(key))`. `ThrottleRequests` keys: named limiter `md5(name . limitKey)`; authenticated signature `sha1(user identifier)`; guest signature `sha1(domain|ip)`. Responses carry `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and on 429 `Retry-After` + `X-RateLimit-Reset`. Client IP honours `X-Forwarded-For` only from trusted proxies (default loopback, the laneshift proxy), taking the right-most untrusted hop.
API: `RateLimiter::{hit, attempts, too_many_attempts, remaining, available_in, clear, attempt}`, `Limit::per_minute(n).by(key)`, middleware `throttle(name, resolver)`.

## 13. Tracing
The proxy sets `X-Laneshift-Request-Id` (lanes mint a UUID if absent or malformed) and forwards/creates a W3C `traceparent` (`00-<32 hex>-<16 hex>-<flags>`, `tracestate` passed through). A lane continues the trace as a child span (new span id, caller's span as parent, flags kept) and echoes `X-Laneshift-Request-Id` and its own `traceparent` on the response. Outgoing HTTP calls propagate both headers (client child span). Logs are one JSON object per line (`time, level, msg, lane, request_id, trace_id, span_id` + fields); the access log never contains the query string; `/__laneshift/health` is not logged. Optional OTLP/HTTP JSON export (`POST <endpoint>/v1/traces`, ids hex, nanos as strings) is enabled by `tracing.otlp_endpoint` or `OTEL_EXPORTER_OTLP_(TRACES_)ENDPOINT`; also `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_SERVICE_NAME`, `LANESHIFT_LOG_LEVEL`. Unsampled spans (flags bit 0 clear) are not exported. Config section: `"tracing": {"service_name","otlp_endpoint","otlp_headers","log_level"}`.

## 18. Maintenance mode and shared feature flags
**Maintenance** follows Laravel exactly: down when `storage/framework/down` exists (JSON from `php artisan down`) or, for the cache driver, key `<cache_prefix>illuminate:foundation:down` holds the PHP-serialized payload. Payload keys: `except, redirect, retry, refresh, secret, status, template`. Lanes answer like `PreventRequestsDuringMaintenance`: `except` and configured paths pass (matched against the canonical path only), `/<secret>` sets the `laravel_maintenance` cookie (`base64(json{expires_at, mac=hmac_sha256(expires_at, secret)})`, 12 h) and redirects to `/`, a valid cookie passes, otherwise redirect / `template` / 503 with `Retry-After` and `Refresh`. Unreadable payload fails closed (503).
**Feature flags** (this contract is defined here; no PHP side existed when written): flag `<name>` is the cache entry `<cache_prefix>laneshift:feature:<name>`, stored forever, PHP-serialized array `['enabled' => bool, 'percentage' => int 0..100, 'users' => string[], 'lanes' => string[]]` (a bare bool is shorthand for `enabled` at 100%). Missing = off. Evaluation: not enabled → off; user id in `users` → on; `lanes` non-empty and current lane absent → off; `percentage >= 100` → on; `percentage <= 0` or guest → off; else `crc32("<name>:<user id>") % 100 < percentage`. API: `Features::{get,set,delete,enabled(name, who)}`, `Flag::on`, `bucket(name, user)`, middleware `require(name)`.

## 19. Edge: streaming, tracing, rate limit, bench (proxy round 2)
**Streaming.** `Accept: text/event-stream` / `Content-Type: text/event-stream` responses are flushed per write (no buffering; `X-Accel-Buffering: no` added). A single `Upgrade: websocket` request (no body) is tunnelled: the proxy replays the handshake to the lane, requires a `101` with `Upgrade: websocket`, then hijacks and pipes bytes both ways. A non-101 answer is relayed as a normal response; any other `Upgrade` is rejected. No server read/write timeout; instead dial 5s, response-header 60s, WS handshake 10s, stream idle 5m (flags `--dial-timeout --header-timeout --ws-handshake-timeout --stream-idle-timeout`). Shadowing is skipped for SSE. Lanes need no change.

**Request id and trace.** Every request gets `X-Laneshift-Request-Id` (an inbound valid one is kept) and a W3C `traceparent` (an inbound valid one is joined: same trace id and flags, new span id; `tracestate` is forwarded). Lanes receive both headers; the client gets `X-Laneshift-Request-Id`, `X-Laneshift-Trace-Id`, `X-Laneshift-Lane` back. Shadow requests share the trace with their own span.

**Access log.** `--access-log` (default `-` = stdout, `off` disables, else an appended file): one JSON object per request with `ts, request_id, trace_id, span_id, parent_span_id, method, path, query (sensitive keys redacted), status, bytes, duration_ms, lane, route, remote, user_agent, kind (http|sse|websocket), rate_limited, shadow, error`.

**Edge rate limit.** Optional. Route level `rate_limit: {max, window}` (window in seconds) and top level `rate_limit: {redis, prefix, default: {max, window}}`. `redis` falls back to `--redis`/`$REDIS_URL`, `prefix` to `--cache-prefix`/`$CACHE_PREFIX` (Laravel's `cache.prefix`; the proxy cannot read it itself). The proxy uses the keys Laravel's `RateLimiter` uses so both tiers share one counter: `<prefix>sha1("|"+ip)` for the plain throttle (named limiters: `<prefix>md5(name+ip)`), the hit count in that key and its expiry marker in `<key>:timer`, raw integers, updated atomically by a Lua script. Blocked requests do not increment. Over the limit: `429` JSON with `Retry-After`, `X-RateLimit-Limit/Remaining/Reset`, `X-Served-By: proxy`. Redis errors fail open. Client IP is the TCP peer; the proxy is the edge and does not trust inbound `X-Forwarded-For`.
`RouteMap::export()` passes route-level and top-level `rate_limit` through unchanged.

**Bench.** `laneshift-bench` (`proxy/cmd/bench`) measures one endpoint implemented in every lane through the proxy (and with `--direct` straight at each lane) and writes `docs/bench/results.json` (machine, methodology, p50/p95/p99, req/s). Never hand-edit it; the demo page `/demo/bench` renders the file.

## 20. Round-2 PHP commands (php workstream)
- `laneshift:make:lane rust|go <name> [--route=/x/*]` -> `lanes/<name>/` (health, maintenance per §18, flags per §18, `--route` example handler, models from `laneshift:models`; wires `config/laneshift.php` when it is the published shape). Scaffolds are dependency-free beyond std (+ serde_json for Rust).
- `laneshift:suggest [--json] [--limit=N]` ranks `route:list --json` + shadow report: `safe` (read-only, stateless, no auth, no shadow diffs) and `value` (shadowed PHP p95 latency x traffic, name hints otherwise).
- `laneshift:compose` -> `docker-compose.laneshift.yml` + `docker/{php,rust,go,proxy}.Dockerfile`; lane dir/binary come from `laneshift.dev.lanes.<kind>.cwd`; lanes get `LANESHIFT_CONFIG`, `LANESHIFT_DOWN_FILE`, `REDIS_URL`, `HOST=0.0.0.0` and a read-only mount of `./storage`.
- Shadow report reader accepts both the proxy's nested `primary{lane,status,ms}`/`shadow{...}` lines and flat `lane_ms`/`php_ms`.
- `laneshift:flags list|set|forget` and `Laneshift\Flags` write/read the §18 flag entries through Laravel's cache store (`laneshift.flags.store`); `Laneshift\Maintenance::decide()` is the PHP reference for the §18 maintenance rules.
- `RouteMap::export()` passes route-level and top-level `rate_limit` through (§19).

## Layout and ownership
```
src/                    PHP package (Laneshift\)          — workstream php
crates/laneshift/       Rust helper crate                  — workstream rust
go/                     Go module github.com/dply-io/laneshift/go — workstream go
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

# Round 3 contract (features 21-28). Binding for every round-3 workstream.

## 21. Canary rollout with auto-rollback (proxy + php)
Route option `canary: {percent, lane, sticky: "session"|"ip"|"none", rollback: {max_error_rate, max_diff_rate, min_requests, window_seconds}}` on a route whose `lane` is `php` (the canary lane takes `percent`% of traffic) or the reverse. Bucket = `crc32(<sticky key>) % 100 < percent` (`session` = decrypted-cookie-free: the raw `laravel_session` cookie value; `ip` = client IP). Live state in Redis hash `<prefix>laneshift:canary:<route-key>` fields `percent, rolled_back_at, reason, updated_at` (`route-key` = md5 of `methods|path`); the proxy reads it at most every 2s and it wins over config. The proxy counts 5xx rate (and shadow diff rate if the route also shadows) over `window_seconds`; when `max_*` exceeded after `min_requests`, it sets `percent=0`, `rolled_back_at`, `reason`. PHP: `php artisan laneshift:canary list|set <route> <percent>|promote <route>|rollback <route>`. Response header `X-Laneshift-Canary: canary|stable`.

## 22. Response cache with tag invalidation (proxy + php + lanes)
Route option `cache: {ttl, vary: [header names], tags: [..]}`; GET/HEAD, status 200, no `Set-Cookie`, no `Authorization` header unless listed in `vary`. Entry key `<prefix>laneshift:rcache:<sha1(method|host|path|sorted query|vary values)>` (value = JSON `{status, headers, body_b64}`, `EX ttl`). A lane (or PHP) can add tags per response with header `X-Laneshift-Cache-Tags: a,b` (stripped before the client); tags index = set `<prefix>laneshift:rctag:<tag>` of entry keys. Invalidate: PHP `Laneshift\Cache::forgetTag('products')` / `php artisan laneshift:cache:forget --tag=products|--all`, and lane APIs `ResponseCache::forget_tag(tag)` (Rust) / `ResponseCache.ForgetTag(tag)` (Go): `SMEMBERS` + `DEL` + `DEL` the set, atomically via Lua. Response header `X-Laneshift-Cache: HIT|MISS|BYPASS|STALE`.

## 23. Live console (proxy)
The proxy serves `GET /__laneshift/console` (HTML, console look), `GET /__laneshift/stats` (JSON: per lane `rps, p50, p95, p99, errors, inflight`; per route `lane, hits, canary state, cache hit rate, shadow diff rate`; uptime) and `GET /__laneshift/stream` (SSE, one stats JSON per second). Access: loopback only, or `Authorization: Bearer <console.token>` when `console.token` is set in config (`laneshift:export-config` writes `console: {token}`). PHP: `php artisan laneshift:top` prints the same stats as a terminal table, refreshed every second.

## 24. Signed URLs (rust + go)
Same as `Illuminate\Routing\UrlGenerator::signedRoute/temporarySignedRoute` + `hasValidSignature`: signature = lowercase hex `hmac_sha256(url_without_signature_param, APP_KEY)` over the full URL (with `expires` included when temporary; query keys in the original order, `signature` removed). `Signed::make(url, expires_at: Option)`, `Signed::verify(request_url, ignore: &[&str]) -> Result<(), SignedError{Invalid, Expired}>`; `relative` variant signs the path+query only. Keys: current `APP_KEY` and `APP_PREVIOUS_KEYS`.

## 25. Crypt and Hash (rust + go)
`Crypt::encrypt(value)`/`decrypt` and `encrypt_string/decrypt_string` exactly as `Illuminate\Encryption\Encrypter` (AES-256-CBC with HMAC-SHA256 mac, or AES-256-GCM, JSON `{iv,value,mac,tag}` base64; serialize flag for `encrypt`). `Hash::check(plain, hashed)` for bcrypt (`$2y$`, `$2a$`, `$2b$`) and argon2id (`$argon2id$`); `Hash::make(plain)` bcrypt cost from `HASH_COST` (default 12) with `$2y$` prefix; `Hash::needs_rehash(hashed)`.

## 26. Validation (rust + go)
`Validator::make(input: JSON, rules: map<field, "rule|rule:arg,arg">)`, `.validate() -> Result<Validated, ValidationErrors>`. Rules: required, nullable, sometimes, string, integer, numeric, boolean, array, email, url, uuid, alpha, alpha_num, alpha_dash, date, min, max, between, size, in, not_in, regex, confirmed, same, different, accepted, digits, exists:table,column, unique:table,column[,ignore_id[,id_column]] (via the lane's DB connection), dot/wildcard fields (`items.*.qty`). Messages are Laravel's English `validation.php` strings with `:attribute` = field name with `_` -> space. Failure shape (HTTP 422): `{"message":"The email field is required. (and 1 more error)","errors":{"email":["The email field is required."],...}}`.

## 27. API resources and pagination (rust + go)
`Resource::make(item)` / `collection(items)` wrap in `{"data": ...}`; `paginate(items, total, per_page, page, path, query)` returns Laravel's LengthAwarePaginator JSON: `{"data":[...],"links":{"first","last","prev","next"},"meta":{"current_page","from","last_page","links":[{url,label,active}],"path","per_page","to","total"}}`; `simple_paginate` (no total, `next_page_url`) and `cursor_paginate` (`next_cursor`, `prev_cursor`, `path`, `per_page`) per Laravel 11/12.

## 28. Storage (rust + go) and Broadcasting (rust + go)
**Storage.** `laneshift:export-config` adds `disks: {name: {driver: local|s3, root, url, visibility, bucket, region, key, secret, endpoint, use_path_style_endpoint}}` from `config/filesystems.php` (secrets included, file mode 0600). API `Storage::disk(name)`: `put(path, bytes, opts)`, `get`, `exists`, `delete`, `size`, `list(dir)`, `url(path)`, `temporary_url(path, expires)` (S3 SigV4 presign; local = a signed URL per feature 24 to `/storage/...`), and `Upload::from_multipart(request, field) -> stored path`. Path semantics match Flysystem (root-relative, no `..`).
**Broadcasting.** Config `broadcast: {driver: reverb|pusher, app_id, key, secret, host, port, scheme}` from `config/broadcasting.php` / `REVERB_*`/`PUSHER_*`. `Broadcast::event(channels, event_name, data, socket_id: Option)` POSTs to `/apps/{app_id}/events` with Pusher auth (`auth_key, auth_timestamp, auth_version=1.0, body_md5`, HMAC-SHA256 signature) exactly like Laravel's PusherBroadcaster; `Broadcast::auth(channel, socket_id, user: Option<{id, info}>)` returns `{"auth": "<key>:<sig>"}` (+ `channel_data` for presence). Channel name rules per Laravel (`private-`, `presence-`).

## Round 3 ownership (do not cross)
rust agents: `crates/laneshift/src/{signed,crypt,hash,validation,resource,storage,broadcast}.rs` (split between the two rust agents by section: A = 24-27, B = 28 + the Rust side of 22); go agents mirror in `go/` with identical API names; proxy agent: 21-23 in `proxy/`; php agent: `src/` for 21 (laneshift:canary, route map export `canary`/`cache`), 22 (`Cache::forgetTag`, `laneshift:cache:forget`), 23 (`laneshift:top`), and `disks`/`broadcast`/`console` export. Each feature gets a demo page in `demo/` (own view file + one line each in layout nav and home cards; resolve conflicts on those two files by keeping both) and a docs page.

## Round 3 php notes (decisions the contract left open)
- Canary route key: `md5(implode(',', strtoupper(methods)) . '|' . path)` with methods in config order, `''` when none, e.g. `md5('GET,POST|/api/v2/*')`, `md5('|/shop/*')`. `laneshift:canary set|promote|rollback` write fields `percent, updated_at` (set also deletes `rolled_back_at`, `reason`; rollback writes `percent=0, rolled_back_at, reason=manual`; promote = `percent=100`).
- `RouteMap` accepts `lane: php` on a route that has `canary` or `cache`; canary needs exactly one side `php`. `export()` passes `canary` (typed, no defaults filled in) and `cache` (`ttl`, non-empty `vary`/`tags`) through.
- Tag-set members are the full entry keys as stored in Redis. PHP's `forgetTag` passes the set name as `KEYS[1]` (the client prefix is applied by the Redis client); members are used verbatim by the Lua script.
- `laneshift:export-config` also writes `disks`, `broadcast` (default reverb/pusher connection; Pusher host `api-<cluster>.pusher.com` when none) and `console: {token}` when set; the file is chmod 0600. `laneshift:doctor` compares the file with that exact output.
- `laneshift:top` reads stats tolerantly: `lanes` and `routes` may be maps or lists; keys `path|route|name`, `cache_hit_rate` (or `cache.hit_rate`), `shadow_diff_rate`, `uptime_seconds`.

## 30. Livewire coexistence (proxy + php + demo)
Lanes cannot run Livewire components (PHP objects with server-side state, snapshots signed with `APP_KEY`, hydrated by PHP). So Livewire traffic is **pinned to PHP**, deliberately and unconditionally; everything else on a Livewire page (JSON, fragments, search endpoints called from `wire:init` / Alpine `fetch`) can still be a lane.
- **Pins.** Config top level `pins`: list of `{"path": glob, "methods": [..]?, "reason": "livewire"}` (same glob rules as §1; no `methods` = any). A request matching a pin is served by **PHP**, before and instead of: the route map (even an explicit `lane: rust` rule), canary (§21), shadowing (§9), the fallback lane and its failover (§29, which only ever applies to requests no route and no pin matched). Response header `X-Laneshift-Lane: php` plus `X-Laneshift-Pinned: livewire` (pin `reason`; the path glob is in the access log `route` field). The edge rate limit (§11) still applies.
- **Built-in reserved pins** (compiled into the proxy, always active, merged with the exported ones, cannot be removed): `/livewire*/update`, `/livewire*/upload-file`, `/livewire*/preview-file/*`, `/livewire*/livewire.js`, `/livewire*/livewire.min.js`, `/livewire*/livewire.min.js.map`, `/livewire*/livewire.csp.min.js`. (`*` spans `/`, so both `/livewire/update` and Livewire 3.6's hashed `/livewire-<hash>/update` match.) Only these, not all of `/livewire*`.
- **Exported pins** (`laneshift:export-config` → `pins`): computed from the real router (`Laneshift\Livewire::pins()`): every route Livewire registered (name `livewire.*`: update, upload-file, preview-file, the js assets, at their actual URIs) and every page route whose action is a Livewire component (`Route::get('/x', Counter::class)`, `Livewire\Volt\Volt::route`, `[Counter::class, '__invoke']`, any `uses` class that extends `Livewire\Component`), with `{param}` → `*` and `methods` from the route (HEAD added with GET). App-defined extra pins come from `config('laneshift.pins')` (a glob string or `{path, methods?, reason?}`): a Blade page that embeds `<livewire:x />` is an ordinary route the router cannot see into, so list it there. Empty list when there are none; then `pins` is omitted. `laneshift:doctor` compares the file with that exact output (§10).
- **Doctor.** If the app has Livewire routes, a route-map rule whose lane is not `php` and that matches a pinned path (and an overlapping method) **fails**: `route '/counter*' → rust would match Livewire page /counter; the proxy pins it to php anyway, so narrow the rule (e.g. '/counter/api/*') or remove it`. A `fallback_lane` other than php on a Livewire app passes (pins win), and is reported as an info line.
- **Suggest.** `laneshift:suggest` does not rank Livewire-backed routes; it lists them as `pinned: Livewire` (`--json`: entries with `"pinned":"Livewire"` and no score, after the ranked ones).
- **What does work.** Non-Livewire routes called from a Livewire page share the session and CSRF: Livewire's `@livewireScripts`/Blade `@csrf` token is the session `_token`, which `X-CSRF-TOKEN` (§3) lets a lane verify; the `laravel_session` cookie is the same one. Migrating a heavy endpoint = move the controller route to a lane and `fetch()` it with the meta-tag token. Out of scope: lanes dispatching Livewire events, broadcasting into components, Livewire file uploads.
- **Demo.** `/demo/livewire`: a real Livewire v3 counter (PHP lane, `/livewire/update` through the proxy) next to an Alpine list calling the Rust lane's `/search*` with the CSRF header, and a "what the proxy did" trace table (path, lane, pinned?) fed from response headers.
