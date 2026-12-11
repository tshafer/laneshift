# 2. Lane scaffolding

`php artisan laneshift:install` creates a runnable starting point for each lane.

```bash
php artisan laneshift:install            # config + both lanes
```

It produces:

```
config/laneshift.php
lanes/rust/   Cargo.toml, src/main.rs      (axum-style server, health endpoint, one example route)
lanes/go/     go.mod, main.go              (net/http server, health endpoint, one example route)
storage/laneshift/config.json
```

Each scaffold already serves `/__laneshift/health` and loads the exported route map.

::: code-group
```rust [Rust lane]
// lanes/rust/src/main.rs
use laneshift::{Session, verify_csrf};

// handler: read the Laravel session, respond as JSON
async fn whoami(req: Request) -> Response {
    let session = Session::load(&req).await?;
    Json(json!({ "user_id": session.user_id }))
}
```
```go [Go lane]
// lanes/go/main.go
func whoami(w http.ResponseWriter, r *http.Request) {
    s, err := laneshift.LoadSession(r)
    if err != nil { http.Error(w, "unauthorized", 401); return }
    json.NewEncoder(w).Encode(map[string]any{"user_id": s.UserID})
}
```
```php [PHP side]
// nothing to write: PHP keeps serving unclaimed routes.
// Declare the route in config/laneshift.php, then re-export.
```
:::

::: tip
Exact generated file names follow the build you installed; check `lanes/` after install.
:::
