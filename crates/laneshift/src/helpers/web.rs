//! axum glue: `router.web(&app)`, the `Ctx` / `Auth` / `Csrf` extractors, `throttle`, `sanctum`, request-scoped log.
use super::App;
use crate::{
    axum_support::{maintenance_layer, trace_layer},
    ratelimit::named_key,
    sanctum::{bearer_token, AccessToken},
    session::verify_csrf,
    trace::{self, TraceContext},
    Auth as RawAuth, Session,
};
use axum::{
    extract::{FromRequestParts, Request, State},
    http::{request::Parts, Method, StatusCode},
    middleware::{from_fn, from_fn_with_state, Next},
    response::{IntoResponse, Response},
    Json, Router,
};
use serde_json::{json, Value as J};
use std::{sync::Arc, time::Duration};

struct Inner {
    app: App,
    trace: TraceContext,
    session: Session,
    token: Option<AccessToken>,
    csrf_ok: bool,
}

/// Everything known about the current request. Needs `router.web(&app)` (or `web_api`). Clone is an `Arc` bump.
#[derive(Clone)]
pub struct Ctx(Arc<Inner>);

impl Ctx {
    pub fn app(&self) -> &App {
        &self.0.app
    }
    /// raw: `session.user_id` (or the bearer token's user)
    pub fn user_id(&self) -> Option<i64> {
        self.0.session.user_id.or_else(|| self.0.token.as_ref().and_then(|t| t.user_id))
    }
    pub fn check(&self) -> bool {
        self.user_id().is_some()
    }
    pub fn guest(&self) -> bool {
        !self.check()
    }
    /// raw: `Session::load(&ls, &headers).await?`
    pub fn session(&self) -> &Session {
        &self.0.session
    }
    /// Sanctum token when the request authenticated with a bearer token.
    pub fn token(&self) -> Option<&AccessToken> {
        self.0.token.as_ref()
    }
    /// raw: `Auth::can(ability)`: session users can do everything, tokens what they were issued.
    pub fn can(&self, ability: &str) -> bool {
        match &self.0.token {
            Some(t) => t.can(ability),
            None => self.0.session.user_id.is_some(),
        }
    }
    /// raw: `verify_csrf(&ls, &headers, None, &session)` (computed once by the web layer; true for token requests and safe methods)
    pub fn csrf_ok(&self) -> bool {
        self.0.csrf_ok
    }
    pub fn trace(&self) -> &TraceContext {
        &self.0.trace
    }
    pub fn request_id(&self) -> &str {
        &self.0.trace.request_id
    }
    pub fn log(&self) -> Log<'_> {
        Log(&self.0.trace)
    }
    /// Flag evaluated for the current user. raw: `flags.value(name)` + rules
    pub async fn flag(&self, name: &str) -> crate::Result<bool> {
        self.0.app.flag(name).on_for(self.user_id()).await
    }
}

/// `ctx.log().info("msg", json!({..}))`: one JSON line carrying `request_id`, `trace_id`, `span_id`.
/// raw: `trace::log(level, &trace_context, msg, fields)`
pub struct Log<'a>(&'a TraceContext);
impl Log<'_> {
    pub fn info(&self, msg: &str, fields: J) {
        trace::log("info", self.0, msg, fields);
    }
    pub fn warn(&self, msg: &str, fields: J) {
        trace::log("warning", self.0, msg, fields);
    }
    pub fn error(&self, msg: &str, fields: J) {
        trace::log("error", self.0, msg, fields);
    }
}

fn msg(code: u16, m: &str) -> Response {
    (StatusCode::from_u16(code).unwrap(), Json(json!({"message": m}))).into_response()
}

fn misconfigured() -> Response {
    msg(500, "laneshift: apply router.web(&app) before using Ctx/Auth/Csrf")
}

impl<S: Send + Sync> FromRequestParts<S> for Ctx {
    type Rejection = Response;
    async fn from_request_parts(parts: &mut Parts, _: &S) -> Result<Self, Response> {
        parts.extensions.get::<Ctx>().cloned().ok_or_else(misconfigured)
    }
}

/// Requires a logged-in user (session or bearer token); 401 `{"message":"Unauthenticated."}` otherwise.
pub struct Auth {
    pub ctx: Ctx,
    pub id: i64,
}
impl Auth {
    pub fn id(&self) -> i64 {
        self.id
    }
    pub fn can(&self, ability: &str) -> bool {
        self.ctx.can(ability)
    }
}
impl<S: Send + Sync> FromRequestParts<S> for Auth {
    type Rejection = Response;
    async fn from_request_parts(parts: &mut Parts, s: &S) -> Result<Self, Response> {
        let ctx = Ctx::from_request_parts(parts, s).await?;
        match ctx.user_id() {
            Some(id) => Ok(Auth { ctx, id }),
            None => Err(msg(401, "Unauthenticated.")),
        }
    }
}

/// Rejects with 419 `{"message":"CSRF token mismatch."}` unless the CSRF check passed.
pub struct Csrf;
impl<S: Send + Sync> FromRequestParts<S> for Csrf {
    type Rejection = Response;
    async fn from_request_parts(parts: &mut Parts, s: &S) -> Result<Self, Response> {
        if Ctx::from_request_parts(parts, s).await?.csrf_ok() { Ok(Csrf) } else { Err(msg(419, "CSRF token mismatch.")) }
    }
}

async fn session_layer(State((app, enforce)): State<(App, bool)>, mut req: Request, next: Next) -> Response {
    let h = req.headers();
    let trace = req.extensions().get::<TraceContext>().cloned().unwrap_or_else(|| TraceContext::from_headers(h));
    let session = match Session::load(app.raw(), h).await {
        Ok(s) => s,
        Err(e) => return msg(500, &e.to_string()),
    };
    let token = if session.user_id.is_none() && bearer_token(h).is_some() {
        match app.raw().authenticate(h).await {
            Ok(RawAuth::Token(t)) => Some(t),
            _ => None,
        }
    } else {
        None
    };
    let unsafe_method = !matches!(*req.method(), Method::GET | Method::HEAD | Method::OPTIONS);
    let csrf_ok = token.is_some() || !unsafe_method || verify_csrf(app.raw(), h, None, &session);
    if enforce && !csrf_ok {
        return msg(419, "CSRF token mismatch.");
    }
    req.extensions_mut().insert(Ctx(Arc::new(Inner { app, trace, session, token, csrf_ok })));
    next.run(req).await
}

#[derive(Clone)]
struct Throttle {
    app: App,
    name: String,
    max: i64,
}

async fn throttle_layer(State(t): State<Arc<Throttle>>, req: Request, next: Next) -> Response {
    let by = match req.extensions().get::<Ctx>().and_then(Ctx::user_id) {
        Some(id) => id.to_string(),
        None => req.headers().get("x-forwarded-for").and_then(|v| v.to_str().ok()).and_then(|v| v.rsplit(',').next()).map(str::trim).unwrap_or("local").to_string(),
    };
    let key = named_key(&t.name, &by);
    let r = match t.app.raw().rate_limiter() {
        Ok(rl) => rl.throttle(&key, t.max, Duration::from_secs(60)).await,
        Err(e) => Err(e),
    };
    let th = match r {
        Ok(th) => th,
        Err(e) => return msg(500, &e.to_string()),
    };
    let mut res = if th.allowed { next.run(req).await } else { msg(429, "Too Many Requests.") };
    for (k, v) in th.headers() {
        if let (Ok(k), Ok(v)) = (axum::http::HeaderName::from_bytes(k.to_lowercase().as_bytes()), axum::http::HeaderValue::from_str(&v)) {
            res.headers_mut().insert(k, v);
        }
    }
    res
}

async fn sanctum_layer(State(abilities): State<Arc<Vec<String>>>, req: Request, next: Next) -> Response {
    let Some(ctx) = req.extensions().get::<Ctx>().cloned() else { return misconfigured() };
    if !ctx.check() {
        return msg(401, "Unauthenticated.");
    }
    if abilities.iter().any(|a| !ctx.can(a)) {
        return msg(403, "Invalid ability provided.");
    }
    next.run(req).await
}

/// One-liner middleware on `axum::Router`. Layer order matters in axum: later calls wrap earlier ones, so write
/// `router.sanctum(..).throttle(..).web(&app)` (web outermost).
pub trait RouterExt: Sized {
    /// Laravel's `web` group: trace + maintenance + session + CSRF (419 on mismatch for POST/PUT/PATCH/DELETE).
    /// raw: `from_fn(trace_layer)`, `from_fn_with_state(ls, maintenance_layer)`, `Session::load`, `verify_csrf`
    fn web(self, app: &App) -> Self;
    /// Laravel's `api` group: same without CSRF (handlers can still take the `Csrf` extractor).
    fn web_api(self, app: &App) -> Self;
    /// `throttle:name,max` per minute, by user id else client IP (right-most `X-Forwarded-For` hop, which the laneshift proxy sets; lanes bind 127.0.0.1 so clients cannot reach them directly), same Redis keys as `Illuminate\Cache\RateLimiter`.
    /// raw: `rate_limiter().throttle(&named_key(name, by), max, 60s)`
    fn throttle(self, app: &App, name: &str, per_minute: u32) -> Self;
    /// `auth:sanctum` + `abilities:..`: 401 `Unauthenticated.`, 403 `Invalid ability provided.`
    fn sanctum(self, abilities: &[&str]) -> Self;
}

impl<S: Clone + Send + Sync + 'static> RouterExt for Router<S> {
    fn web(self, app: &App) -> Self {
        stack(self, app, true)
    }
    fn web_api(self, app: &App) -> Self {
        stack(self, app, false)
    }
    fn throttle(self, app: &App, name: &str, per_minute: u32) -> Self {
        self.layer(from_fn_with_state(Arc::new(Throttle { app: app.clone(), name: name.into(), max: per_minute as i64 }), throttle_layer))
    }
    fn sanctum(self, abilities: &[&str]) -> Self {
        self.layer(from_fn_with_state(Arc::new(abilities.iter().map(|s| s.to_string()).collect::<Vec<_>>()), sanctum_layer))
    }
}

fn stack<S: Clone + Send + Sync + 'static>(r: Router<S>, app: &App, csrf: bool) -> Router<S> {
    r.layer(from_fn_with_state((app.clone(), csrf), session_layer))
        .layer(from_fn_with_state(app.raw().clone(), maintenance_layer))
        .layer(from_fn(trace_layer))
}
