# Concepts

## Lanes

A **lane** is an HTTP server bound to `127.0.0.1:<port>`. There are three:

| Lane | Role |
|---|---|
| `php` | Default. Your Laravel app. Receives every request no route claims. |
| `rust` | A Rust service built on the `laneshift` crate. |
| `go` | A Go service built on `github.com/tshafer/laneshift/go`. |

The proxy forwards the original request unchanged, plus these headers:

| Header | Meaning |
|---|---|
| `X-Laneshift-Lane` | Lane that received the request. |
| `X-Laneshift-Request-Id` | Id shared by the primary and shadow request. |
| `X-Forwarded-*` | Standard forwarding headers (host, proto, for). |

Every lane must answer `GET /__laneshift/health` with `{"ok":true,"lane":"<name>"}`.

## Route map

`config/laneshift.php` is the single source of truth. Rules are evaluated top to bottom and **the first
match wins**; no match means PHP. Paths are globs where `*` matches any characters, including `/`.
The PHP side validates it with `Laneshift\RouteMap`; the proxy and lanes read the JSON export at
`storage/laneshift/config.json`.

## How it works

```
        ┌──────────────────────────────────────────────────┐
        │                  laneshift-proxy                 │
 req ──►│ 1. match path/method against route map           │
        │ 2. add X-Laneshift-* headers                     │
        │ 3. forward to lane, stream response back         │
        │ 4. (shadow routes) replay GET to PHP, diff, log  │
        └───────┬───────────────┬──────────────┬───────────┘
                ▼               ▼              ▼
             Rust lane       Go lane       Laravel (PHP)
                └───────┬───────┴──────────────┘
                        ▼
        shared state: Redis / SQL (sessions, cache, locks, queues)
```

The lanes never talk to each other. They agree on **formats**, not on a protocol: the same encrypted
cookie, the same Redis keys, the same job payloads. That is why a user logged in through PHP is logged in
inside Rust, and why a job pushed from Go can be run by a Rust worker or by `queue:work`.

## Config flow

```
config/laneshift.php ──laneshift:export-config──► storage/laneshift/config.json ──► proxy, Rust, Go
                     └─laneshift:proxy──► Caddy / Nginx / Traefik snippet
```

The proxy hot-reloads the JSON when it changes (or on `SIGHUP`) and keeps the previous config if the new one is invalid.
