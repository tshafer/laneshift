//! Shared feature flags (ARCHITECTURE.md §11): one Redis HASH `<redis.prefix>laneshift:flags`, field = flag name,
//! value = JSON. PHP writes (`Laneshift\Flags`, `artisan laneshift:flags`); lanes only read.
//! Truthy: `true`, a non-zero number, a non-empty string, an array/object. Missing, `false`, `0`, `""`, `null`: off.
use crate::{Laneshift, Result};
use redis::aio::ConnectionManager;
use serde_json::Value;

#[derive(Clone)]
pub struct Flags {
    conn: ConnectionManager,
    key: String,
}

pub fn truthy(v: &Value) -> bool {
    match v {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Number(n) => n.as_f64().is_some_and(|f| f != 0.0),
        Value::String(s) => !s.is_empty(),
        Value::Array(_) | Value::Object(_) => true,
    }
}

impl Flags {
    pub(crate) fn new(ls: &Laneshift) -> Result<Self> {
        let c = ls.config();
        Ok(Self { conn: ls.redis()?, key: format!("{}{}", c.redis.prefix, c.flags.key) })
    }

    /// The stored JSON value (`None` = no such flag). Unparseable values read as `None`.
    pub async fn value(&self, name: &str) -> Result<Option<Value>> {
        let raw: Option<Vec<u8>> = redis::cmd("HGET").arg(&self.key).arg(name).query_async(&mut self.conn.clone()).await?;
        Ok(raw.and_then(|r| serde_json::from_slice(&r).ok()))
    }

    pub async fn active(&self, name: &str) -> Result<bool> {
        Ok(self.value(name).await?.is_some_and(|v| truthy(&v)))
    }

    /// Every flag, sorted by name.
    pub async fn all(&self) -> Result<Vec<(String, Value)>> {
        let raw: Vec<(String, Vec<u8>)> = redis::cmd("HGETALL").arg(&self.key).query_async(&mut self.conn.clone()).await?;
        let mut out: Vec<_> = raw.into_iter().filter_map(|(k, v)| Some((k, serde_json::from_slice(&v).ok()?))).collect();
        out.sort_by(|a, b| a.0.cmp(&b.0));
        Ok(out)
    }
}
