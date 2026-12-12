# laneshift

## Run everything locally

```bash
./run.sh            # then open http://localhost:8080/
```

One command builds and serves the whole product on one origin through `laneshift-proxy`:

| URL | What |
|---|---|
| `http://localhost:8080/` | marketing site (`site/`) |
| `http://localhost:8080/docs/` | documentation (`docs/`) |
| `http://localhost:8080/demo/home` | live demo: PHP shop plus Rust and Go lanes, one page per feature |

Needs `php`, `composer`, `go`, `cargo`, `node`/`npm`, `redis-server` (the PHP `redis` extension too). If `redis-server`
is not on your PATH, `./run.sh` looks in DBngin (`/Users/Shared/DBngin/redis/*/bin`) and otherwise tells you what to install.
Overrides: `PORT=9090` (the proxy, default 8080), `PHP_PORT=8123` (Laravel, default 8000; the next free port is used
if it is taken), `REDIS_PORT` (private Redis, default 6390). Every URL is printed when the stack is up; Ctrl-C stops it all.
### https://laneshift.test with Paddock

```bash
./paddock.sh        # registers: paddock proxy laneshift 8080 --secure --command "PORT={port} ./run.sh"
open https://laneshift.test/
```

Paddock starts `./run.sh` on the first visit (the first run compiles Rust and Go, so give it a few minutes; the page
Paddock shows meanwhile refreshes itself) and stops it when idle. `run.sh` honours `PORT`, so Paddock chooses the port.
Behind Paddock the visitor's scheme and host reach Laravel: `laneshift-proxy` keeps `X-Forwarded-Proto/Host` from a
loopback peer (and discards them from anyone else), so URLs, redirects and the session cookie (`Secure`, `SameSite=Lax`)
are correct over https. No `APP_URL` or `SESSION_DOMAIN` change is needed; leave `SESSION_DOMAIN` unset.

Demo login: `demo@example.com` / `password`. `./run.sh` wraps `demo/run.sh`, which does the actual building.

Run selected routes of an existing Laravel app in **Rust** or **Go**, behind one domain.
PHP keeps serving everything else. Inspired by [Oxidize for Laravel](https://oxidize.lipinskijakub.pl), but
polyglot: each route can pick a lane.

```
client ──► proxy (Caddy/Nginx) ─┬─ /search   ──► Rust service
                                ├─ /export   ──► Go service
                                └─ everything else ──► Laravel (PHP)
```

## Plan (v0)

1. `composer require tomshafer/laneshift` — Laravel package.
2. `php artisan laneshift:install` — writes `config/laneshift.php` (route → lane map) and scaffolds `lanes/rust` and `lanes/go`.
3. `php artisan laneshift:proxy` — generates the Caddy/Nginx rules from the route map.
4. Shared state the lanes read: sessions, auth, CSRF, cache, queues (Redis/Postgres), via small crates/modules in `crates/` and `go/`.
5. `php artisan laneshift:doctor` — checks session format, `failed_jobs` columns, proxy rules.

## Layout

- `src/` — Laravel package (PHP)
- `crates/laneshift` — Rust helper crate
- `go/` — Go helper module

Status: scaffold only.
