# Go API

Module `github.com/tshafer/laneshift/go`.

```bash
go get github.com/tshafer/laneshift/go
```

| Item | Description (per contract) |
|---|---|
| Session load | Returns a session with `id`, `user_id`, `csrf_token`, `get(key)` |
| CSRF verification | `verify_csrf(request, session) -> bool` |
| Cache `Get/Put/Forget/Remember` | Laravel-compatible keys and PHP-serialized values |
| Lock `Acquire(name, ttl)` | Returns a guard or nothing |
| Queue `Push` / `Work` | Laravel Redis queue format; consumes `data.lane = "go"` |

Generated models live in `lanes/go/models/models.go`.

::: warning
This page follows the architecture contract. Exact identifiers depend on the module as built; `go doc github.com/tshafer/laneshift/go` is authoritative.
:::
