//! Rust as a canary lane (`/demo/canary-live/hit-rust`, php stable) with the same failing switch Go has,
//! plus the response-cache demo route `/lane/rust/tagged` (tags header) and its ForgetTag.
use crate::{fail, reply, AppState};
use axum::{extract::{Query, State}, http::{HeaderMap, HeaderValue}, response::{IntoResponse, Response}};
use serde::Deserialize;
use serde_json::json;
use std::sync::atomic::{AtomicBool, Ordering};

static FAILING: AtomicBool = AtomicBool::new(false);
const TAG: &str = "demo-tagged-rust";

pub(crate) async fn hit() -> Response {
    if FAILING.load(Ordering::Relaxed) {
        return reply(500, json!({"lane": "rust", "ok": false, "error": "induced failure"}));
    }
    reply(200, json!({"lane": "rust", "ok": true}))
}

pub(crate) async fn failing_get() -> Response {
    reply(200, json!({"lane": "rust", "failing": FAILING.load(Ordering::Relaxed)}))
}

#[derive(Deserialize)]
pub(crate) struct On {
    on: Option<String>,
}

pub(crate) async fn failing_set(headers: HeaderMap, Query(q): Query<On>) -> Response {
    if headers.get("x-laneshift-demo").and_then(|v| v.to_str().ok()) != Some("1") {
        return reply(403, json!({"lane": "rust", "error": "missing X-Laneshift-Demo header"}));
    }
    FAILING.store(q.on.as_deref() == Some("1"), Ordering::Relaxed);
    failing_get().await
}

/// A cacheable response: with `cache: {ttl}` on its route the proxy stores it and indexes it under TAG.
pub(crate) async fn tagged() -> Response {
    let mut r = reply(200, json!({"lane": "rust", "generated_at": chrono::Local::now().format("%H:%M:%S%.3f").to_string(), "tags": [TAG]}));
    laneshift::rcache::tag_response(r.headers_mut(), &[TAG]);
    r.headers_mut().insert("cache-control", HeaderValue::from_static("public, max-age=60"));
    r.into_response()
}

pub(crate) async fn forget(State(s): State<AppState>, headers: HeaderMap) -> Response {
    if headers.get("x-laneshift-demo").and_then(|v| v.to_str().ok()) != Some("1") {
        return reply(403, json!({"lane": "rust", "error": "missing X-Laneshift-Demo header"}));
    }
    match s.ls.response_cache() {
        Ok(rc) => match rc.forget_tag(TAG).await {
            Ok(n) => reply(200, json!({"lane": "rust", "tag": TAG, "forgot_entries": n})),
            Err(e) => fail(e),
        },
        Err(e) => fail(e),
    }
}
