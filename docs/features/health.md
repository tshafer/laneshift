# 5. Health contract

Every lane, in any language, serves:

```
GET /__laneshift/health  →  200 {"ok":true,"lane":"rust"}
```

`laneshift:doctor` calls it for each lane in the route map, and the proxy aggregates them at its own `/__laneshift/health` (503 if any is down).

::: code-group
```php [PHP]
// Registered by the package for the PHP lane.
Route::get('/__laneshift/health', fn () => ['ok' => true, 'lane' => 'php']);
```
```rust [Rust]
let app = Router::new()
    .route("/__laneshift/health", get(|| async { Json(json!({"ok": true, "lane": "rust"})) }));
```
```go [Go]
mux.HandleFunc("/__laneshift/health", func(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]any{"ok": true, "lane": "go"})
})
```
:::
