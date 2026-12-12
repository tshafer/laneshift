# Compatibility and gotchas

## Sessions
- Supported stores: `redis`, `database`. `file`, `cookie`, `array`, `dynamodb` and `memcached` are not.
- Payload must be PHP `serialize`. If you set `SESSION_SERIALIZATION=json`, lanes cannot decode it.
- The lane needs the same `APP_KEY` and any `APP_PREVIOUS_KEYS`; rotating keys in only one place logs everyone out of the lane.
- Session cookie names and prefixes must match (`SESSION_COOKIE`, `SESSION_PATH`, `SESSION_DOMAIN`).
- Lanes read sessions; let PHP write them (login, logout, flash data) to avoid format drift.

### Sessions on a new Laravel 13 app
The Laravel 13 app skeleton differs from what the lanes expect. Before a lane reads a session:
- In `config/session.php`, set `'serialization' => 'php'` (the skeleton hard-codes `json`; the Rust crate cannot decode it). This signs out existing sessions.
- Set `SESSION_COOKIE` in `.env`, in the environment of the lanes too. The skeleton names the cookie `<app>-session`, while the Go helper assumes `<app>_session`.

## Cache
- Use the same `CACHE_PREFIX` and Redis connection/database number as Laravel.
- Values are PHP-serialized. Caching a PHP object that a lane cannot decode is an error; cache scalars and arrays when sharing.

## Queue and `failed_jobs`
`failed_jobs` must have: `uuid, connection, queue, payload, exception, failed_at`. Tables created before Laravel 8 lack `uuid`; add it with `queue:failed-table` migration or `doctor` will fail. Payloads are Laravel's JSON, and lane jobs are tagged `data.lane`; a plain `queue:work` will not know how to run them, so run a lane worker for them.

## Other
- Only `GET`/`HEAD` are shadowed.
- Glob `*` crosses `/`: `/api*` also matches `/apiary`. Use `/api/*`.
- The proxy sets `X-Forwarded-*`; configure Laravel's trusted proxies so URL generation uses the public host.
- Middleware does not run for lane routes. Auth, throttling and logging you rely on must be reimplemented in the lane. laneshift ships [Sanctum tokens](/features/sanctum), [rate limiting](/features/rate-limit), [tracing](/features/tracing) and [maintenance mode](/features/flags-maintenance) for exactly that; anything else (policies, custom middleware) is yours.
- Redis keys are `<connection prefix><cache prefix><key>`. Rust adds both; Go and the proxy use the single prefix you give them, so include the connection prefix (`database.redis.options.prefix`) or set it empty in Laravel.
- Sanctum expiry is compared in UTC. Keep `app.timezone` at UTC, or configure the lane.
