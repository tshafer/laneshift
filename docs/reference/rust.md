# Rust API

Crate `laneshift` (`crates/laneshift`).

```toml
[dependencies]
laneshift = { path = "../../crates/laneshift" }
```

| Item | Signature (per contract) |
|---|---|
| `Session::load` | `(request) -> Session { id, user_id: Option<_>, csrf_token, get(key) }` |
| `verify_csrf` | `(request, &session) -> bool` |
| `Cache::get / put / forget / remember` | Laravel-compatible keys and PHP-serialized values |
| `Lock::acquire` | `(name, ttl) -> Option<Guard>` |
| `Queue::push` | `(queue, display_name, handler, data, delay)` |
| `Queue::work` | `(queue, handler_fn)` consumes jobs with `data.lane = "rust"` |

Generated models live in `lanes/rust/src/models.rs`.

::: warning
This page follows the architecture contract. Exact types and async signatures depend on the crate as built; `cargo doc --open -p laneshift` is authoritative.
:::
