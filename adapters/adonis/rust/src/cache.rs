use std::time::Duration;

use redis::{aio::ConnectionManager, AsyncCommands, RedisResult};
use serde_json::{json, Value};

/// The entries of a redis-only `@adonisjs/cache` store.
#[derive(Clone)]
pub struct Cache {
    conn: ConnectionManager,
    prefix: String,
}

impl Cache {
    /// Takes the redis connection's `keyPrefix`; `bentocache:` is the driver's default prefix.
    pub fn new(conn: ConnectionManager, key_prefix: &str) -> Self {
        Self {
            conn,
            prefix: format!("{key_prefix}bentocache:"),
        }
    }

    async fn entry(&self, key: &str) -> RedisResult<Option<Value>> {
        let raw: Option<String> = self
            .conn
            .clone()
            .get(format!("{}{key}", self.prefix))
            .await?;
        Ok(raw.and_then(|r| serde_json::from_str(&r).ok()))
    }

    /// Expired and tag-invalidated entries are misses.
    pub async fn get(&self, key: &str) -> RedisResult<Option<Value>> {
        let Some(mut e) = self.entry(key).await? else {
            return Ok(None);
        };
        if e["logicalExpiration"].as_i64().unwrap_or(0) <= now_ms() {
            return Ok(None);
        }
        for tag in e["tags"].as_array().into_iter().flatten() {
            let tag_key = format!("___bc:t:{}", tag.as_str().unwrap_or_default());
            let invalidated = self
                .entry(&tag_key)
                .await?
                .and_then(|t| t["value"].as_i64());
            if invalidated.is_some_and(|at| e["createdAt"].as_i64().unwrap_or(0) <= at) {
                return Ok(None);
            }
        }
        Ok(e.get_mut("value").map(Value::take))
    }

    /// Writes an entry AdonisJS reads with `cache.get`. `ttl` must be at least 1ms.
    pub async fn put(&self, key: &str, value: &Value, ttl: Duration) -> RedisResult<()> {
        let now = now_ms();
        let body = json!({
            "value": value,
            "createdAt": now,
            "logicalExpiration": now + ttl.as_millis() as i64,
            "tags": [],
        });
        redis::cmd("SET")
            .arg(format!("{}{key}", self.prefix))
            .arg(body.to_string())
            .arg("PX")
            .arg(ttl.as_millis() as u64)
            .query_async(&mut self.conn.clone())
            .await
    }

    pub async fn delete(&self, key: &str) -> RedisResult<()> {
        self.conn.clone().del(format!("{}{key}", self.prefix)).await
    }
}

fn now_ms() -> i64 {
    chrono::Utc::now().timestamp_millis()
}
