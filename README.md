# laneshift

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
