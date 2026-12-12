# Introduction

laneshift lets an existing Laravel application serve **selected routes from Rust or Go** while PHP keeps
serving everything else, all behind one domain. You pick routes, assign each a *lane*, and move on.
Nothing about the rest of the app changes.

<RouteHero />

Type a path above: the table is the same first-match-wins matching the proxy and `RouteMap::match()` use.

```
client ──► laneshift-proxy ─┬─ /search*   ──► Rust service  (127.0.0.1:7001)
                            ├─ /export/*  ──► Go service    (127.0.0.1:7002)
                            └─ everything else ──► Laravel  (PHP)
```

## Why

Most Laravel apps have a handful of endpoints that are hot, CPU-bound or streaming-heavy. Rewriting the
whole app is not worth it, but rewriting those endpoints is. The hard part is not the handler. It is
everything around it: the user's session, CSRF, cache keys, locks, queued jobs and model definitions.
laneshift ships small libraries so a Rust or Go handler can share all of that with Laravel, and a proxy
that routes by a single config file.

## What you get

| | |
|---|---|
| **Route map** | One PHP config decides which path goes to which lane. |
| **Shared state** | Sessions, auth, CSRF, cache, locks and queues interoperate with Laravel. |
| **API tokens** | Sanctum bearer tokens work in lanes and are mintable from Go. |
| **Rate limiting** | One Redis counter shared by PHP, lanes and the proxy. |
| **Tracing** | Request id, W3C `traceparent`, JSON logs and optional OTLP export. |
| **Streaming** | SSE flushed per write; WebSocket tunnelled by the proxy. |
| **Flags and maintenance** | `php artisan down` and shared feature flags honoured by every lane. |
| **Generators** | `make:lane`, `suggest`, `compose`, model import, proxy config. |
| **Shadow requests** | Replay traffic against PHP and diff the results before you cut over. |
| **Benchmarks** | Reproducible numbers, rendered from the file the tool wrote. |
| **Doctor** | One command that tells you what is misconfigured. |

## Pieces

| Piece | Where | Language |
|---|---|---|
| Laravel package (`laneshift:*` commands, `RouteMap`) | `src/` | PHP |
| Rust helper crate `laneshift` | `crates/laneshift/` | Rust |
| Go helper module `github.com/tshafer/laneshift/go` | `go/` | Go |
| `laneshift-proxy` | `proxy/` | Go |

Start with the [Quick start](/quick-start), then read [Concepts](/concepts).
