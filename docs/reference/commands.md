# Command reference

## Artisan

| Command | Purpose |
|---|---|
| `laneshift:install` | Publish `config/laneshift.php`, scaffold `lanes/rust` and `lanes/go`, export config. |
| `laneshift:export-config` | Write `storage/laneshift/config.json` from the route map. |
| `laneshift:proxy` | Generate Caddy, Nginx or Traefik rules from the route map. |
| `laneshift:models` | Generate Rust and Go structs from Eloquent models and the schema. |
| `laneshift:shadow:report` | Summarize the shadow JSONL report. |
| `laneshift:doctor` | Run checks; non-zero exit on failure. |
| `laneshift:canary` | `list`, `set <route> <percent>`, `promote`, `rollback` the live canary of a route. |
| `laneshift:cache:forget` | Drop cached responses by `--tag=` or `--all`. |
| `laneshift:top` | Terminal table of the proxy's `/__laneshift/stats`. |

Options per command: run `php artisan laneshift:<command> --help`.

## laneshift-proxy

```bash
laneshift-proxy [flags]
```

| Flag | Default | Meaning |
|---|---|---|
| `--listen` | `127.0.0.1:8080` | Address to listen on. |
| `--config` | `storage/laneshift/config.json` | Exported route map. |
| `--php` | `http://127.0.0.1:8000` | PHP lane URL, used when the config has no `lanes.php`. |
| `--reload-interval` | `1s` | How often to poll the config for changes. `SIGHUP` also reloads. |

Endpoints: `GET /__laneshift/health` aggregates all lanes.
