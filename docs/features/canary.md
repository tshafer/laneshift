# 21. Canary rollout with auto-rollback

Send a share of one route to another lane, and take it back automatically if that lane starts failing.

```php
// config/laneshift.php
['path' => '/api/v2/*', 'lane' => 'php', 'canary' => [
    'percent' => 10,                 // 10% of requests go to the canary lane
    'lane' => 'rust',
    'sticky' => 'session',           // session | ip | none
    'rollback' => ['max_error_rate' => 0.05, 'min_requests' => 50, 'window_seconds' => 60],
]],
```

A request is in the canary when `crc32(<sticky key>) % 100 < percent` (`session` = the raw `laravel_session` cookie, `ip` = client IP). Either side of the route may be `php`; the other is `rust` or `go`. The response carries `X-Laneshift-Canary: canary|stable`.

`php artisan laneshift:export-config` validates the options and writes them to `config.json`. The live percentage is a Redis hash `<cache_prefix>laneshift:canary:<md5("METHODS|path")>` (fields `percent`, `rolled_back_at`, `reason`, `updated_at`). The proxy reads it at most every 2 s and it wins over config. If the 5xx rate (or shadow diff rate) passes `max_*` after `min_requests` within `window_seconds`, the proxy writes `percent=0`, `rolled_back_at` and `reason`.

## Commands

```bash
php artisan laneshift:canary list                     # config vs live percent, rolled back or not
php artisan laneshift:canary set /api/v2/* 50         # 0-100; also re-arms a rolled-back canary
php artisan laneshift:canary promote /api/v2/*        # 100%; then change the route's lane in config
php artisan laneshift:canary rollback /api/v2/*       # 0% now, reason "manual"
```

`<route>` is the path as written in config, or the route key (md5). From PHP: `(new Laneshift\Canary(app(RouteMap::class)))->set($route, 25)`.

::: code-group
```php [PHP]
$canary = new Laneshift\Canary(app(Laneshift\RouteMap::class));
$route = $canary->find('/api/v2/*');
$canary->set($route, 25);
$canary->state($route);   // ['percent' => 25, 'rolled_back_at' => null, 'reason' => null, 'updated_at' => ...]
```
```rust [Rust]
// Nothing to do: the proxy chooses the lane. The lane only has to answer the route.
// Read the verdict you were given, if you want to log it:
let side = headers.get("x-laneshift-canary");
```
```go [Go]
// Nothing to do: the proxy chooses the lane. The lane only has to answer the route.
side := r.Header.Get("X-Laneshift-Canary")
```
:::

Both sides must answer the route's path, since the canary lane receives the original request unchanged. Demo: `/demo/canary`.
