# laneshift-proxy

Route-map reverse proxy with shadow requests (see ARCHITECTURE.md §1, §9).

    go build -o laneshift-proxy . && ./laneshift-proxy --listen :8080 --config storage/laneshift/config.json --php http://127.0.0.1:8000

- Reads `storage/laneshift/config.json`; hot-reloads on content change (poll, `--reload-interval`) or `SIGHUP`. Invalid configs are rejected and the previous one kept.
- `lanes.php.url` in the config overrides `--php`. Unmatched routes fall back to PHP.
- `GET /__laneshift/health` aggregates every lane's health (503 if any is down).
- Shadow: routes with `shadow: true`, GET/HEAD, sampled by `shadow.sample` (default 0.1); the request is replayed to PHP and a JSON line (status, key-sorted body match, latency) is appended to `shadow.report`.
