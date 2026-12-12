//! Reads `storage/laneshift/config.json` (the file written by `laneshift:export-config`).
//!
//! Besides `lanes`/`routes` from the route map, the exporter may add the runtime sections below;
//! every one of them falls back to the matching Laravel env var so a lane can run from `.env` alone.
//! ```json
//! { "lanes": {...}, "routes": [...],
//!   "app_key": "base64:...", "previous_keys": [], "cipher": "AES-256-CBC",
//!   "session": {"driver": "redis", "cookie": "laravel_session", "table": "sessions", "lifetime": 120},
//!   "cache": {"prefix": "laravel-cache-"}, "redis": {"url": "redis://127.0.0.1/0", "prefix": ""},
//!   "database": {"url": "sqlite://db.sqlite"},
//!   "queue": {"failed_table": "failed_jobs", "retry_after": 60},
//!   "sanctum": {"expiration": null, "track_last_used_at": true},
//!   "maintenance": {"driver": "file", "file": "/abs/storage/framework/down"},
//!   "flags": {"key": "laneshift:flags"} }
//! ```
use crate::{Error, Result};
use serde::Deserialize;
use std::{collections::HashMap, path::Path};

#[derive(Debug, Clone, Deserialize, Default)]
pub struct Lane {
    pub url: String,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct SessionCfg {
    pub driver: String,
    pub cookie: String,
    pub table: String,
    pub lifetime: i64,
}
impl Default for SessionCfg {
    fn default() -> Self {
        Self { driver: "redis".into(), cookie: "laravel_session".into(), table: "sessions".into(), lifetime: 120 }
    }
}

#[derive(Debug, Clone, Deserialize, Default)]
#[serde(default)]
pub struct Url {
    pub url: String,
    pub prefix: String,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct QueueCfg {
    pub failed_table: String,
    pub retry_after: i64,
}
impl Default for QueueCfg {
    fn default() -> Self {
        Self { failed_table: "failed_jobs".into(), retry_after: 60 }
    }
}

/// Sanctum: `expiration` is `config('sanctum.expiration')` in minutes (null = never).
#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct SanctumCfg {
    pub expiration: Option<i64>,
    pub track_last_used_at: bool,
    pub table: String,
    /// `tokenable_type` of the users this lane may treat as the logged-in user (morph alias or class name).
    pub user_model: String,
    pub users_table: String,
}
impl Default for SanctumCfg {
    fn default() -> Self {
        Self {
            expiration: None,
            track_last_used_at: true,
            table: "personal_access_tokens".into(),
            user_model: "App\\Models\\User".into(),
            users_table: "users".into(),
        }
    }
}

/// Maintenance mode: `file` driver reads `storage/framework/down`; `cache` driver reads the
/// serialized payload Laravel's `CacheBasedMaintenanceMode` stores under `key` in the cache.
#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct MaintenanceCfg {
    pub driver: String,
    pub file: String,
    pub key: String,
    /// Honor the `secret` bypass cookie like Laravel does. Off by default: ARCHITECTURE.md §12 leaves bypass to the proxy/PHP tier.
    pub bypass: bool,
}
impl Default for MaintenanceCfg {
    fn default() -> Self {
        Self { driver: "file".into(), file: "storage/framework/down".into(), key: "illuminate:foundation:down".into(), bypass: false }
    }
}

/// Feature flags hash (see `flags`): field name inside the Redis hash key `<redis.prefix><key>`.
#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct FlagsCfg {
    pub key: String,
}
impl Default for FlagsCfg {
    fn default() -> Self {
        Self { key: "laneshift:flags".into() }
    }
}

#[derive(Debug, Clone, Deserialize, Default)]
#[serde(default)]
pub struct Config {
    pub lanes: HashMap<String, Lane>,
    pub routes: Vec<serde_json::Value>,
    pub app_key: String,
    pub previous_keys: Vec<String>,
    pub cipher: String,
    pub session: SessionCfg,
    pub cache: Url,
    pub redis: Url,
    pub database: Url,
    pub queue: QueueCfg,
    pub sanctum: SanctumCfg,
    pub maintenance: MaintenanceCfg,
    pub flags: FlagsCfg,
}

fn env(k: &str) -> Option<String> {
    std::env::var(k).ok().filter(|v| !v.is_empty())
}

impl Config {
    /// `<laravel root>/storage/laneshift/config.json`.
    pub fn load_from_root(root: impl AsRef<Path>) -> Result<Self> {
        Self::load(root.as_ref().join("storage/laneshift/config.json"))
    }

    pub fn load(path: impl AsRef<Path>) -> Result<Self> {
        let p = path.as_ref();
        let s = std::fs::read_to_string(p).map_err(|e| Error::Config(format!("{}: {e}", p.display())))?;
        Self::from_json(&s)
    }

    pub fn from_json(s: &str) -> Result<Self> {
        let mut c: Config = serde_json::from_str(s)?;
        c.apply_env();
        Ok(c)
    }

    fn apply_env(&mut self) {
        let fill = |f: &mut String, k: &str| {
            if f.is_empty() {
                if let Some(v) = env(k) {
                    *f = v;
                }
            }
        };
        fill(&mut self.app_key, "APP_KEY");
        fill(&mut self.redis.url, "REDIS_URL");
        fill(&mut self.redis.prefix, "REDIS_PREFIX");
        fill(&mut self.cache.prefix, "CACHE_PREFIX");
        fill(&mut self.database.url, "DATABASE_URL");
        if self.previous_keys.is_empty() {
            self.previous_keys = env("APP_PREVIOUS_KEYS").map(|v| v.split(',').map(str::to_string).collect()).unwrap_or_default();
        }
        if let Some(f) = env("LANESHIFT_DOWN_FILE") {
            self.maintenance.file = f;
        }
        if self.cipher.is_empty() {
            self.cipher = env("APP_CIPHER").unwrap_or_else(|| "AES-256-CBC".into());
        }
    }

    /// Key as Redis sees it for the cache store: connection prefix + cache prefix + name.
    pub fn cache_key(&self, name: &str) -> String {
        format!("{}{}{}", self.redis.prefix, self.cache.prefix, name)
    }
}
