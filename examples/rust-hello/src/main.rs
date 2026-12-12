//! Minimal lane: `cargo run` from a Laravel app root (reads storage/laneshift/config.json).
//! Route it with `['path' => '/rust/*', 'lane' => 'rust']` and `lanes.rust.url = http://127.0.0.1:7001`.
use axum::{extract::{FromRef, State}, routing::get, Json, Router};
use laneshift::{axum_support::health_router, Config, Laneshift, Session};
use serde_json::{json, Value};
use std::time::Duration;

#[derive(Clone)]
struct App(Laneshift);
impl FromRef<App> for Laneshift {
    fn from_ref(a: &App) -> Laneshift {
        a.0.clone()
    }
}

async fn hello(session: Session, State(App(ls)): State<App>) -> Json<Value> {
    // Same Redis keys Laravel's Cache::increment-style counters use: shared with PHP.
    let cache = ls.cache().unwrap();
    let hits = cache.get("rust-hello:hits").await.ok().flatten().and_then(|v| v.as_i64()).unwrap_or(0) + 1;
    let _ = cache.put("rust-hello:hits", &laneshift::Value::Int(hits), Duration::from_secs(3600)).await;
    Json(json!({"hello": "from rust", "user_id": session.user_id, "logged_in": session.user_id.is_some(), "hits": hits}))
}

#[tokio::main]
async fn main() {
    let root = std::env::var("LARAVEL_ROOT").unwrap_or_else(|_| ".".into());
    let ls = Laneshift::connect(Config::load_from_root(root).expect("config.json")).await.expect("connect");
    let app = Router::new().route("/rust/hello", get(hello)).merge(health_router()).with_state(App(ls));
    let listener = tokio::net::TcpListener::bind("127.0.0.1:7001").await.unwrap();
    axum::serve(listener, app).await.unwrap();
}
