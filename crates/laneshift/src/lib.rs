//! laneshift: serve selected Laravel routes from Rust while sharing sessions, cache, locks and queues.
pub mod cache;
pub mod config;
pub mod crypt;
mod error;
pub mod php;
pub mod queue;
pub mod session;

pub use cache::{Cache, Guard, Lock};
pub use config::Config;
pub use error::{Error, Result};
pub use php::Value;
pub use queue::{Job, Queue};
pub use session::{verify_csrf, Session};

use sqlx::AnyPool;
use std::sync::Arc;

pub const LANE: &str = "rust";

struct Inner {
    config: Config,
    enc: crypt::Encrypter,
    redis: Option<redis::aio::ConnectionManager>,
    db: Option<AnyPool>,
    postgres: bool,
}

/// Shared handle (cheap to clone) holding config, decrypter, Redis and DB connections.
#[derive(Clone)]
pub struct Laneshift(Arc<Inner>);

impl Laneshift {
    /// Connects to Redis and the database for whichever of them the config names.
    pub async fn connect(config: Config) -> Result<Self> {
        sqlx::any::install_default_drivers();
        let cipher = if config.cipher.eq_ignore_ascii_case("AES-256-GCM") { crypt::Cipher::Gcm } else { crypt::Cipher::Cbc };
        let enc = crypt::Encrypter::new(&config.app_key, &config.previous_keys, cipher)?;
        let redis = match config.redis.url.as_str() {
            "" => None,
            url => Some(redis::aio::ConnectionManager::new(redis::Client::open(url)?).await?),
        };
        let db = match config.database.url.as_str() {
            "" => None,
            url => Some(AnyPool::connect(url).await?),
        };
        let postgres = config.database.url.starts_with("postgres");
        Ok(Self(Arc::new(Inner { config, enc, redis, db, postgres })))
    }

    pub fn config(&self) -> &Config {
        &self.0.config
    }
    pub fn encrypter(&self) -> &crypt::Encrypter {
        &self.0.enc
    }
    pub fn db(&self) -> Option<&AnyPool> {
        self.0.db.as_ref()
    }
    pub(crate) fn redis(&self) -> Result<redis::aio::ConnectionManager> {
        self.0.redis.clone().ok_or_else(|| Error::Config("redis.url (or REDIS_URL) not set".into()))
    }
    /// SQL placeholder for the nth bind parameter (1-based).
    pub(crate) fn ph(&self, n: usize) -> String {
        if self.0.postgres { format!("${n}") } else { "?".into() }
    }
    pub fn cache(&self) -> Result<Cache> {
        Cache::new(self)
    }
    pub fn queue(&self) -> Result<Queue> {
        Queue::new(self, LANE)
    }
}

/// Body for `GET /__laneshift/health`.
pub fn health_json() -> serde_json::Value {
    serde_json::json!({"ok": true, "lane": LANE})
}

#[cfg(feature = "axum")]
pub mod axum_support {
    //! `health_router()` and a `Session` extractor (needs `Laneshift: FromRef<State>`).
    use super::*;
    use axum::{extract::{FromRef, FromRequestParts}, http::{request::Parts, StatusCode}, routing::get, Json, Router};

    pub fn health_router<S: Clone + Send + Sync + 'static>() -> Router<S> {
        Router::new().route("/__laneshift/health", get(|| async { Json(health_json()) }))
    }

    impl<S> FromRequestParts<S> for Session
    where
        Laneshift: FromRef<S>,
        S: Send + Sync,
    {
        type Rejection = (StatusCode, String);
        async fn from_request_parts(parts: &mut Parts, state: &S) -> std::result::Result<Self, Self::Rejection> {
            Session::load(&Laneshift::from_ref(state), &parts.headers)
                .await
                .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))
        }
    }
}
