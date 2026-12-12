# 23. Live console and `laneshift:top`

The proxy serves `GET /__laneshift/console` (HTML), `GET /__laneshift/stats` (JSON: per lane `rps, p50, p95, p99, errors, inflight`; per route `lane, hits, canary, cache hit rate, shadow diff rate`; uptime) and `GET /__laneshift/stream` (SSE, one snapshot a second). Access is loopback only, or `Authorization: Bearer <token>` when `console.token` is set.

```php
// config/laneshift.php
'console' => ['token' => env('LANESHIFT_CONSOLE_TOKEN')],   // exported to config.json as console: {token}
```

```bash
php artisan laneshift:top                    # refreshes every second
php artisan laneshift:top --once --url=http://127.0.0.1:8080/__laneshift/stats --token=secret
```

The URL defaults to `http://<laneshift.proxy.listen>/__laneshift/stats` and the token to `laneshift.console.token`.

::: code-group
```php [PHP]
$stats = Laneshift\Top::fetch('http://127.0.0.1:8080/__laneshift/stats', config('laneshift.console.token'));
[$head, $rows] = Laneshift\Top::lanes($stats);
```
```rust [Rust]
// Any HTTP client works: the stats are plain JSON.
let stats: serde_json::Value = reqwest::get("http://127.0.0.1:8080/__laneshift/stats").await?.json().await?;
```
```go [Go]
res, _ := http.Get("http://127.0.0.1:8080/__laneshift/stats")
var stats map[string]any
json.NewDecoder(res.Body).Decode(&stats)
```
:::

Demo: `/demo/console`.

## Other `config.json` sections (`laneshift:export-config`)

`disks` (local and s3 from `config/filesystems.php`), `broadcast` (the default reverb/pusher connection from `config/broadcasting.php`) and `console` are added to the exported file. `disks` and `broadcast` contain secrets, so the file is written with mode `0600`.
