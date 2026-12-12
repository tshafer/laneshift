//! Shared feature flags, read from Laravel Pennant's `database` driver table (`features`: `name`, `scope`, `value`).
//!
//! The lane reads what PHP stored; it cannot run PHP flag-resolver closures, so a flag with no stored row for the
//! scope is reported as `None` (and [`Flags::active`] says `false`). Have PHP resolve and persist flags
//! (`Feature::for($user)->active('x')` / `Feature::activate`) to make them visible to lanes.
use crate::{Error, Laneshift, Result};
use serde_json::Value;
use sqlx::Row;

/// Pennant's serialized scope for "no scope" (`Feature::active('x')` without a user).
pub const NULL_SCOPE: &str = "__laravel_null";

/// Pennant's scope string for an Eloquent model: `<class>|<key>`, e.g. `App\Models\User|1`.
pub fn model_scope(class: &str, key: impl std::fmt::Display) -> String {
    format!("{class}|{key}")
}

#[derive(Clone)]
pub struct Flags {
    ls: Laneshift,
}

impl Flags {
    pub(crate) fn new(ls: &Laneshift) -> Result<Self> {
        if ls.db().is_none() {
            return Err(Error::Config("database.url (or DATABASE_URL) not set".into()));
        }
        let t = &ls.config().flags.table;
        if !t.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'_') {
            return Err(Error::Config("bad flags table name".into()));
        }
        Ok(Self { ls: ls.clone() })
    }

    /// Stored value (JSON-decoded) for a feature and scope (`None` scope = Pennant's null scope).
    pub async fn value(&self, name: &str, scope: Option<&str>) -> Result<Option<Value>> {
        let sql = format!("SELECT value FROM {} WHERE name = {} AND scope = {}", self.ls.config().flags.table, self.ls.ph(1), self.ls.ph(2));
        let row = sqlx::query(&sql)
            .bind(name.to_string())
            .bind(scope.unwrap_or(NULL_SCOPE).to_string())
            .fetch_optional(self.ls.db().unwrap())
            .await?;
        row.map(|r| Ok(serde_json::from_str(&r.try_get::<String, _>(0)?)?)).transpose()
    }

    /// Pennant's `active()`: stored and `!== false`.
    pub async fn active(&self, name: &str, scope: Option<&str>) -> Result<bool> {
        Ok(self.value(name, scope).await?.is_some_and(|v| v != Value::Bool(false)))
    }

    /// Every stored `(name, scope, value)`, for dashboards.
    pub async fn all(&self) -> Result<Vec<(String, String, Value)>> {
        let sql = format!("SELECT name, scope, value FROM {} ORDER BY name, scope", self.ls.config().flags.table);
        let rows = sqlx::query(&sql).fetch_all(self.ls.db().unwrap()).await?;
        rows.iter()
            .map(|r| Ok((r.try_get(0)?, r.try_get(1)?, serde_json::from_str(&r.try_get::<String, _>(2)?)?)))
            .collect()
    }
}
