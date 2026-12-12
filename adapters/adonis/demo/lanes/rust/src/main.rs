//! The demo's Rust lane: who is logged in, and a shared cache entry.
use std::{env, sync::Arc, time::Duration};

use axum::{
    extract::{Path, Request, State},
    http::{HeaderMap, Method, StatusCode},
    routing::get,
    Json, Router,
};
use laneshift_adonis::{redis, Adonis, Cache, Config, Driver, Error, Session};
use serde_json::{json, Value};

struct App {
    adonis: Adonis,
    cache: Cache,
    database: Option<String>,
}

type Reply = (StatusCode, Json<Value>);

fn ok(body: Value) -> Reply {
    (StatusCode::OK, Json(body))
}

fn fail(status: StatusCode, message: &str) -> Reply {
    (status, Json(json!({ "lane": "rust", "message": message })))
}

impl App {
    async fn session(&self, headers: &HeaderMap) -> Result<Session, Error> {
        let Some(path) = &self.database else {
            return self.adonis.session(headers).await;
        };
        let id = self.adonis.session_id(headers)?;
        // knex stores a Date in sqlite as epoch milliseconds.
        // ponytail: a blocking one-row read per request; use a pool for real traffic.
        let data: String = rusqlite::Connection::open(path)
            .and_then(|db| {
                db.query_row(
                    "SELECT data FROM sessions WHERE id = ?1 AND expires_at > unixepoch('subsec') * 1000",
                    [&id],
                    |row| row.get(0),
                )
            })
            .map_err(|_| Error::NoSession)?;
        self.adonis.decode(&id, &data)
    }

    /// The logged-in user, with CSRF checked on unsafe methods.
    async fn auth(
        &self,
        method: &Method,
        headers: &HeaderMap,
        field: Option<&str>,
    ) -> Result<String, Reply> {
        let session = match self.session(headers).await {
            Ok(session) => session,
            Err(Error::NoSession) => {
                return Err(fail(StatusCode::UNAUTHORIZED, "Unauthenticated."))
            }
            Err(e) => {
                eprintln!("session: {e}");
                return Err(fail(StatusCode::INTERNAL_SERVER_ERROR, "Server Error"));
            }
        };
        let user = session
            .user_id()
            .ok_or_else(|| fail(StatusCode::UNAUTHORIZED, "Unauthenticated."))?;
        if !self
            .adonis
            .verify_csrf(method, headers, field, Some(&session))
        {
            return Err(fail(StatusCode::FORBIDDEN, "Invalid CSRF token."));
        }
        Ok(user)
    }
}

async fn whoami(State(app): State<Arc<App>>, headers: HeaderMap) -> Result<Reply, Reply> {
    let user = app.auth(&Method::GET, &headers, None).await?;
    Ok(ok(json!({ "lane": "rust", "userId": user })))
}

async fn cache_get(
    State(app): State<Arc<App>>,
    Path(key): Path<String>,
    headers: HeaderMap,
) -> Result<Reply, Reply> {
    app.auth(&Method::GET, &headers, None).await?;
    let value = app
        .cache
        .get(&key)
        .await
        .map_err(|_| fail(StatusCode::INTERNAL_SERVER_ERROR, "Server Error"))?;
    Ok(ok(json!({ "lane": "rust", "value": value })))
}

async fn cache_put(
    State(app): State<Arc<App>>,
    Path(key): Path<String>,
    request: Request,
) -> Result<Reply, Reply> {
    let (parts, body) = request.into_parts();
    let body = axum::body::to_bytes(body, 64 * 1024)
        .await
        .map_err(|_| fail(StatusCode::PAYLOAD_TOO_LARGE, "Too large."))?;
    let form = axum::extract::Query::<std::collections::HashMap<String, String>>::try_from_uri(
        &format!("http://x/?{}", String::from_utf8_lossy(&body))
            .parse()
            .map_err(|_| fail(StatusCode::BAD_REQUEST, "Bad form."))?,
    )
    .map_err(|_| fail(StatusCode::BAD_REQUEST, "Bad form."))?;
    let field = form.get("_csrf").map(String::as_str);
    app.auth(&parts.method, &parts.headers, field).await?;
    let value = json!(form.get("value").cloned().unwrap_or_default());
    app.cache
        .put(&key, &value, Duration::from_secs(300))
        .await
        .map_err(|_| fail(StatusCode::INTERNAL_SERVER_ERROR, "Server Error"))?;
    Ok(ok(json!({ "lane": "rust", "ok": true })))
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let var = |name: &str| env::var(name).map_err(|_| format!("{name} is not set"));
    let client = redis::Client::open(format!(
        "redis://{}:{}/{}",
        var("REDIS_HOST")?,
        var("REDIS_PORT")?,
        var("REDIS_DB")?
    ))?;
    let conn = redis::aio::ConnectionManager::new(client).await?;
    let prefix = var("REDIS_KEY_PREFIX")?;
    let mut database = None;
    let driver = match var("SESSION_DRIVER")?.as_str() {
        "cookie" => Driver::Cookie,
        "redis" => Driver::Redis {
            conn: conn.clone(),
            key_prefix: prefix.clone(),
        },
        "database" => {
            database = Some(format!("../../tmp/{}", var("DB_DATABASE")?));
            Driver::Database
        }
        other => return Err(format!("unsupported SESSION_DRIVER {other}").into()),
    };
    let app = Arc::new(App {
        adonis: Adonis::new(Config::new(var("APP_KEY")?, driver))?,
        cache: Cache::new(conn, &prefix),
        database,
    });

    let router = Router::new()
        .route(
            "/__laneshift/health",
            get(|| async { Json(json!({ "ok": true, "lane": "rust" })) }),
        )
        .route("/rust/whoami", get(whoami))
        .route("/rust/cache/{key}", get(cache_get).post(cache_put))
        .with_state(app);
    let listener = tokio::net::TcpListener::bind("127.0.0.1:18622").await?;
    axum::serve(listener, router).await?;
    Ok(())
}
