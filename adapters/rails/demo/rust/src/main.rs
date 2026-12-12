//! The demo's Rust lane: whoami and visit, under /rust and the movable /api.
use axum::{
    extract::{rejection::FormRejection, Form, State},
    http::{HeaderMap, Method, StatusCode, Uri},
    response::{IntoResponse, Redirect, Response},
    routing::{get, post},
    Json, Router,
};
use laneshift_rails::{Rails, Value};
use serde_json::json;
use sqlx::{sqlite::SqlitePoolOptions, SqlitePool};
use std::time::Duration;

#[derive(Clone)]
struct App {
    rails: Rails,
    db: SqlitePool,
}

fn env(key: &str, fallback: &str) -> String {
    std::env::var(key).unwrap_or_else(|_| fallback.into())
}

fn server_error(e: impl std::fmt::Display) -> Response {
    eprintln!("{e}");
    (StatusCode::INTERNAL_SERVER_ERROR, "server error").into_response()
}

/// Rails 8 authentication: signed cookie, then the `sessions` row.
async fn user(app: &App, headers: &HeaderMap) -> Result<(i64, String), Response> {
    let db = &app.db;
    let id = app
        .rails
        .rails_user(headers, |sid| async move {
            let row: Option<(i64,)> = sqlx::query_as("SELECT user_id FROM sessions WHERE id = ?").bind(sid).fetch_optional(db).await?;
            Ok::<_, sqlx::Error>(row.map(|r| Value::from(r.0)))
        })
        .await
        .map_err(server_error)?
        .and_then(|v| v.as_i64());
    let Some(id) = id else { return Err((StatusCode::UNAUTHORIZED, "Unauthenticated.").into_response()) };
    let (email,): (String,) = sqlx::query_as("SELECT email_address FROM users WHERE id = ?").bind(id).fetch_one(db).await.map_err(server_error)?;
    Ok((id, email))
}

async fn whoami(State(app): State<App>, headers: HeaderMap) -> Result<Response, Response> {
    let (id, email) = user(&app, &headers).await?;
    let read = |key: &'static str| {
        let rails = app.rails.clone();
        async move { rails.cache_read(key).await.map_err(server_error) }
    };
    Ok(Json(json!({
        "lane": "rust", "runtime": "Rust, axum 0.8",
        "user": {"id": id, "email": email},
        "greeting": read("greeting").await?,
        "visits": read("visits").await?.unwrap_or(json!(0)),
        "last_write": read("last_write").await?,
    }))
    .into_response())
}

#[derive(serde::Deserialize, Default)]
struct Params {
    authenticity_token: Option<String>,
}

async fn visit(State(app): State<App>, method: Method, uri: Uri, headers: HeaderMap, form: Result<Form<Params>, FormRejection>) -> Result<Response, Response> {
    // a fetch() without a form body sends the token in X-CSRF-Token instead
    let params = form.map(|f| f.0).unwrap_or_default();
    let session = app.rails.session(&headers).await.map_err(server_error)?;
    if !app.rails.verify_csrf(&method, uri.path(), &headers, params.authenticity_token.as_deref(), session.as_ref()) {
        return Err((StatusCode::UNPROCESSABLE_ENTITY, "Invalid authenticity token.").into_response());
    }
    let (_, email) = user(&app, &headers).await?;
    let ttl = Some(Duration::from_secs(3600));
    app.rails.cache_increment("visits", 1, ttl).await.map_err(server_error)?;
    app.rails.cache_write("last_write", &json!({"lane": "rust", "by": email}), ttl).await.map_err(server_error)?;
    Ok(Redirect::to("/?lane=rust&wrote=1").into_response())
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let rails = Rails::open(env("LANESHIFT_CONFIG", "../storage/laneshift/config.json")).await?;
    let url = format!("sqlite://{}?mode=ro", env("DEMO_DB", "../storage/development.sqlite3"));
    let db = SqlitePoolOptions::new().connect(&url).await?;
    let router = Router::new()
        .route("/__laneshift/health", get(|| async { Json(json!({"ok": true, "lane": "rust"})) }))
        .route("/rust/whoami", get(whoami))
        .route("/rust/visit", post(visit))
        .route("/api/whoami", get(whoami)) // the route the proxy can move between runtimes
        .route("/api/visit", post(visit))
        .with_state(App { rails, db });
    let listener = tokio::net::TcpListener::bind(env("LISTEN", "127.0.0.1:3918")).await?;
    axum::serve(listener, router).await?;
    Ok(())
}
