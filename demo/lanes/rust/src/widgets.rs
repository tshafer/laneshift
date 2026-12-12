//! Docs widgets: the Rust side of the Inertia echo (PHP: demo/app/Http/Controllers/Widgets/InertiaWidget.php) and the fallback probe.
use crate::{reply, AppState};
use axum::{
    extract::Query,
    http::{HeaderMap, HeaderName, HeaderValue},
    response::Response,
    routing::{any, post},
    Json, Router,
};
use laneshift::inertia::{ErrorBags, Inertia, InertiaConfig, InertiaRequest, InertiaResponse, PageMode, Prop, Props, SessionState};
use serde::Deserialize;
use serde_json::{json, Map, Value as J};
use std::collections::{BTreeMap, HashMap};

const VERSION: &str = "b2c1d4e5f60718293a4b5c6d7e8f9012";
const ORIGIN: &str = "http://localhost";

pub fn routes() -> Router<AppState> {
    Router::new().route("/lane/rust/widgets/inertia", post(inertia)).route("/demo/widgets/probe", any(probe))
}

/// `/demo/widgets/probe` is matched by no route: the fallback lane answers. `?down=1` fails it, so the proxy retries on PHP.
async fn probe(Query(q): Query<HashMap<String, String>>) -> Response {
    if q.get("down").is_some_and(|v| v == "1") {
        return reply(503, json!({"lane": "rust", "ok": false, "error": "induced failure"}));
    }
    reply(200, json!({"lane": "rust", "ok": true}))
}

#[derive(Deserialize)]
struct In {
    method: String,
    uri: String,
    #[serde(default)]
    headers: HashMap<String, String>,
    #[serde(default)]
    session: Session,
    #[serde(default)]
    respond: Respond,
    #[serde(default)]
    encrypt_history: bool,
    #[serde(default)]
    attribute: bool,
}

#[derive(Deserialize, Default)]
struct Session {
    #[serde(default)]
    errors: BTreeMap<String, BTreeMap<String, Vec<String>>>,
    #[serde(default)]
    flash: Map<String, J>,
    #[serde(default)]
    clear_history: bool,
}

#[derive(Deserialize, Default)]
struct Respond {
    redirect: Option<String>,
    location: Option<String>,
    #[serde(default)]
    empty: bool,
}

fn props() -> Props {
    Props::new()
        .set("users", Prop::lazy(|| json!([{"id": 1, "name": "Ann"}, {"id": 2, "name": "Bo"}])))
        .value("title", "Users")
        .set("filters", Prop::object(Props::new().value("q", "").value("page", 1)))
        .set("stats", Prop::optional(|| json!({"total": 2})))
        .set("revenue", Prop::defer(|| json!(1200), "slow"))
        .set("notice", Prop::always("always-on"))
        .set("feed", Prop::merge(json!([1, 2, 3])))
        .set("plans", Prop::once(|| json!(["free", "pro"])).as_key("plans-key"))
}

async fn inertia(Json(i): Json<In>) -> Response {
    if !i.uri.starts_with('/') {
        return reply(422, json!({"lane": "rust", "error": "uri must start with /"}));
    }
    let engine = Inertia::new(InertiaConfig {
        version: Some(VERSION.into()),
        encrypt_history: i.encrypt_history,
        page_mode: if i.attribute { PageMode::Attribute } else { PageMode::Script },
        ..Default::default()
    });
    let mut headers = HeaderMap::new();
    for (k, v) in &i.headers {
        if let (Ok(k), Ok(v)) = (HeaderName::from_bytes(k.as_bytes()), HeaderValue::from_str(v)) {
            headers.insert(k, v);
        }
    }
    let errors: ErrorBags = i.session.errors.into_iter().map(|(bag, f)| (bag, f.into_iter().collect())).collect();
    let auth = Props::new().set("auth", Prop::object(Props::new().set("user", Prop::lazy(|| json!({"id": 7, "name": "Demo"})))));
    let req = InertiaRequest::new(&i.method, &i.uri, headers)
        .with_origin(ORIGIN)
        .with_session(SessionState { errors, flash: i.session.flash, clear_history: i.session.clear_history, ..Default::default() })
        .with_shared(auth);
    let abs = |u: String| if u.starts_with('/') { format!("{ORIGIN}{u}") } else { u };
    let res = if let Some(to) = i.respond.redirect {
        engine.redirect(&req, &abs(to))
    } else if let Some(to) = i.respond.location {
        engine.location(&req, &abs(to))
    } else if i.respond.empty {
        InertiaResponse::new(200, "").with_header("content-type", "text/html; charset=utf-8")
    } else {
        engine.render(&req, "Users/Index", props())
    };
    let res = engine.finish(&req, res);
    let headers: Map<String, J> = res.headers.iter().map(|(k, v)| (k.to_string(), v.to_str().unwrap_or("").into())).collect();
    reply(200, json!({"lane": "rust", "status": res.status, "headers": headers, "body": res.body}))
}
