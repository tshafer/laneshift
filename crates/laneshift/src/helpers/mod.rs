//! Helper layer: Laravel-flavoured one-liners over the raw lane API. Every helper is a thin wrapper and
//! documents the raw call it expands to (`// raw:`). Import everything with `use laneshift::prelude::*;`.
//! Nothing here replaces the raw API; `app.raw()` hands you the `Laneshift` handle for the fast path.
pub mod cache;
pub mod flags;
pub mod lock;
pub mod queue;
#[cfg(feature = "axum")]
pub mod web;

use crate::{Config, Laneshift, Result};
use std::sync::{Arc, OnceLock};

static APP: OnceLock<App> = OnceLock::new();

/// Booted application: config + connections + the queue handler registry. Cheap to clone.
#[derive(Clone)]
pub struct App {
    ls: Laneshift,
    handlers: queue::Handlers,
}

/// Boot once from the environment the lane already uses: `LANESHIFT_CONFIG` (default
/// `storage/laneshift/config.json`), `APP_KEY`, `REDIS_URL`, `CACHE_PREFIX`, `DATABASE_URL`,
/// `SESSION_COOKIE`, `SESSION_DRIVER`. Later calls return the same app.
/// raw: `Config::load(path)` + env overrides + `Laneshift::connect(cfg).await`
pub async fn boot() -> Result<App> {
    if let Some(a) = APP.get() {
        return Ok(a.clone());
    }
    let path = std::env::var("LANESHIFT_CONFIG").unwrap_or_else(|_| "storage/laneshift/config.json".into());
    let mut cfg = Config::load(path)?;
    if let Ok(c) = std::env::var("SESSION_COOKIE") {
        cfg.session.cookie = c;
    }
    if let Ok(d) = std::env::var("SESSION_DRIVER") {
        cfg.session.driver = d;
    }
    let app = App::new(Laneshift::connect(cfg).await?);
    Ok(APP.get_or_init(|| app).clone())
}

/// The app `boot()` created. Panics if `boot()` has not run (a programming error, like Laravel's `app()` before bootstrap).
pub fn app() -> &'static App {
    APP.get().expect("laneshift::boot().await must run before app()")
}

impl App {
    /// Wrap an already connected `Laneshift` (tests, custom config). raw: n/a
    pub fn new(ls: Laneshift) -> Self {
        Self { ls, handlers: Arc::default() }
    }
    /// The raw handle, for the explicit fast path.
    pub fn raw(&self) -> &Laneshift {
        &self.ls
    }
}
