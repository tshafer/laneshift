# laneshift-proxy

Route-map reverse proxy with shadow requests (see ARCHITECTURE.md §1, §9).

    go build -o laneshift-proxy . && ./laneshift-proxy --listen :8080 --config storage/laneshift/config.json --php http://127.0.0.1:8000

- Reads `storage/laneshift/config.json`; hot-reloads on content change (poll, `--reload-interval`) or `SIGHUP`. Invalid configs are rejected and the previous one kept.
- `lanes.php.url` in the config overrides `--php`. Unmatched routes fall back to PHP.
- `GET /__laneshift/health` aggregates every lane's health (503 if any is down).
- Shadow: routes with `shadow: true`, GET/HEAD, sampled by `shadow.sample` (default 0.1); the request is replayed to PHP and a JSON line (status, key-sorted body match, latency) is appended to `shadow.report`.

## Fallback lane (feature 29)

`fallback_lane` / `fallback_failover` in the config pick who serves requests no route matches (see ARCHITECTURE.md §29); the live override is the Redis string `<cache_prefix>laneshift:fallback`, re-read at most once a second. `--force` starts (and accepts reloads) even when the fallback lane's `/__laneshift/health` fails; without it an unhealthy non-PHP fallback is refused after about five seconds. `GET /__laneshift/fallback` reports the effective lane and the failover count.

## Round 2: streaming, tracing, rate limit, bench

    ./laneshift-proxy --listen :8080 --config config.json --access-log access.jsonl --redis redis://127.0.0.1:6379/0 --cache-prefix laravel_cache_

- **SSE** is flushed per event and passes through unbuffered. **WebSocket** upgrades are tunnelled (hijack, validated `101`, idle deadlines, closed on shutdown). Only `Upgrade: websocket` is accepted.
- **Timeouts**: `--dial-timeout 5s`, `--header-timeout 60s`, `--ws-handshake-timeout 10s`, `--stream-idle-timeout 5m`. There is deliberately no whole-response timeout so streams can live.
- **Trace**: `X-Laneshift-Request-Id` + W3C `traceparent` are generated or joined and sent to lanes and back to the client.
- **Access log**: JSON lines, see ARCHITECTURE.md §11 for the fields. The Redis URL is never logged.
- **Rate limit**: `rate_limit` on a route or a top-level default; same Redis keys as Laravel's `RateLimiter` (§11). Fails open if Redis is down.
- **Bench**: `go run ./cmd/bench --base http://127.0.0.1:8080 --config ../demo/storage/laneshift/config.json --direct --out ../docs/bench/results.json`. Every proxied row is verified against `X-Laneshift-Lane`; a wrong lane or non-2xx aborts instead of publishing numbers.
- Tests: `go test -race ./...` (Redis tests start a private `redis-server` and skip if it is not installed).
