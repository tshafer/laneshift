//! Canary state for the canary pages: the Redis hash the proxy reads (ARCHITECTURE §21), same shape as
//! LaneParityController::canaryState/canaryAct and Laneshift\Canary.
use crate::{fail, reply, AppState};
use axum::{extract::{Path, Query, State}, http::HeaderMap, response::Response, Json};
use md5::{Digest, Md5};
use redis::AsyncCommands;
use serde::Deserialize;
use serde_json::{json, Value as J};
use std::collections::HashMap;

/// The canary route `path` names, or the first one when path is empty.
fn route(routes: &[J], path: &str) -> Option<J> {
    routes.iter().find(|r| r["canary"].is_object() && (path.is_empty() || r["path"] == path)).cloned()
}

/// `<prefix>laneshift:canary:<md5("METHODS|path")>`, methods upper-cased in config order.
fn suffix(r: &J) -> String {
    let methods = r["methods"].as_array().map(|m| m.iter().filter_map(J::as_str).map(str::to_uppercase).collect::<Vec<_>>().join(",")).unwrap_or_default();
    let sum = Md5::digest(format!("{methods}|{}", r["path"].as_str().unwrap_or("")));
    format!("laneshift:canary:{}", sum.iter().map(|b| format!("{b:02x}")).collect::<String>())
}

/// A hash timestamp: PHP writes unix seconds, the proxy's rollback writes RFC 3339.
fn stamp(v: Option<&String>) -> J {
    v.and_then(|v| v.parse::<i64>().ok().or_else(|| chrono::DateTime::parse_from_rfc3339(v).ok().map(|t| t.timestamp()))).map_or(J::Null, J::from)
}

async fn redis(s: &AppState) -> redis::RedisResult<redis::aio::MultiplexedConnection> {
    // ponytail: one connection per request; pool it if these demo buttons ever get hot
    redis::Client::open(s.ls.config().redis.url.as_str())?.get_multiplexed_async_connection().await
}

async fn answer(s: &AppState, route: &J) -> Response {
    let key = s.ls.config().cache_key(&suffix(route));
    let h: HashMap<String, String> = match redis(s).await {
        Ok(mut c) => match c.hgetall(&key).await { Ok(h) => h, Err(e) => return fail(e) },
        Err(e) => return fail(e),
    };
    let percent = h.get("percent").and_then(|v| v.parse::<i64>().ok());
    let reason = h.get("reason").filter(|v| !v.is_empty());
    reply(200, json!({"lane": "rust", "path": route["path"], "key": key, "config": route["canary"],
        "live": {"percent": percent, "rolled_back_at": stamp(h.get("rolled_back_at")), "reason": reason, "updated_at": stamp(h.get("updated_at"))},
        "effective": percent.or_else(|| route["canary"]["percent"].as_i64())}))
}

fn missing() -> Response {
    reply(404, json!({"lane": "rust", "error": "no such canary route"}))
}

#[derive(Deserialize)]
pub struct PathQ {
    #[serde(default)]
    path: String,
}

pub async fn state(State(s): State<AppState>, Query(q): Query<PathQ>) -> Response {
    match route(&s.ls.config().routes, &q.path) {
        Some(r) => answer(&s, &r).await,
        None => missing(),
    }
}

#[derive(Deserialize)]
pub struct ActBody {
    #[serde(default)]
    path: String,
    percent: Option<f64>,
}

/// set | promote | rollback, exactly what Laneshift\Canary writes.
pub async fn act(State(s): State<AppState>, Path(action): Path<String>, h: HeaderMap, Json(b): Json<ActBody>) -> Response {
    if h.get("x-laneshift-demo").and_then(|v| v.to_str().ok()) != Some("1") {
        return reply(400, json!({"lane": "rust", "error": "missing X-Laneshift-Demo header"}));
    }
    let Some(r) = route(&s.ls.config().routes, &b.path) else { return missing() };
    let percent = match (action.as_str(), b.percent) {
        ("set", Some(p)) if (0.0..=100.0).contains(&p) => p as i64,
        ("set", _) => return reply(422, json!({"lane": "rust", "error": "percent must be 0-100"})),
        ("promote", _) => 100,
        ("rollback", _) => 0,
        _ => return missing(),
    };
    let key = s.ls.config().cache_key(&suffix(&r));
    let now = chrono::Utc::now().timestamp();
    let written: redis::RedisResult<()> = async {
        let mut c = redis(&s).await?;
        if action == "rollback" {
            c.hset_multiple(&key, &[("percent", "0".to_string()), ("rolled_back_at", now.to_string()), ("reason", "manual".to_string()), ("updated_at", now.to_string())]).await
        } else {
            let _: () = c.hset_multiple(&key, &[("percent", percent), ("updated_at", now)]).await?;
            c.hdel(&key, &["rolled_back_at", "reason"]).await // a manual set re-arms a rolled-back canary
        }
    }
    .await;
    match written {
        Ok(()) => answer(&s, &r).await,
        Err(e) => fail(e),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn key_and_stamp_match_php() {
        let r = json!({"path": "/demo/canary-live/hit", "methods": ["GET"], "canary": {}});
        assert_eq!(suffix(&r), format!("laneshift:canary:{:x}", Md5::digest("GET|/demo/canary-live/hit")));
        assert_eq!(stamp(Some(&"1700000000".into())), json!(1700000000));
        assert_eq!(stamp(Some(&"2023-11-14T22:13:20Z".into())), json!(1700000000));
        assert_eq!(stamp(None), J::Null);
    }
}
