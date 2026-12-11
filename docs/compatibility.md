# Compatibility and gotchas

## Sessions
- Supported stores: `redis`, `database`. `file`, `cookie`, `array`, `dynamodb` and `memcached` are not.
- Payload must be PHP `serialize`. If you set `SESSION_SERIALIZATION=json`, lanes cannot decode it.
- The lane needs the same `APP_KEY` and any `APP_PREVIOUS_KEYS`; rotating keys in only one place logs everyone out of the lane.
- Session cookie names and prefixes must match (`SESSION_COOKIE`, `SESSION_PATH`, `SESSION_DOMAIN`).
- Lanes read sessions; let PHP write them (login, logout, flash data) to avoid format drift.

## Cache
- Use the same `CACHE_PREFIX` and Redis connection/database number as Laravel.
- Values are PHP-serialized. Caching a PHP object that a lane cannot decode is an error; cache scalars and arrays when sharing.

## Queue and `failed_jobs`
`failed_jobs` must have: `uuid, connection, queue, payload, exception, failed_at`. Tables created before Laravel 8 lack `uuid`; add it with `queue:failed-table` migration or `doctor` will fail. Payloads are Laravel's JSON, and lane jobs are tagged `data.lane`; a plain `queue:work` will not know how to run them, so run a lane worker for them.

## Other
- Only `GET`/`HEAD` are shadowed.
- Glob `*` crosses `/`: `/api*` also matches `/apiary`. Use `/api/*`.
- The proxy sets `X-Forwarded-*`; configure Laravel's trusted proxies so URL generation uses the public host.
- Middleware does not run for lane routes. Auth, throttling and logging you rely on must be reimplemented in the lane.
