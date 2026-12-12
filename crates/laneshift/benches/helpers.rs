//! Helper vs raw. Needs Redis at $LANESHIFT_TEST_REDIS (default redis://127.0.0.1:6379/15).
//! `cargo bench --features axum --bench helpers`
use axum::{body::Body, http::Request, routing::get, Router};
use criterion::{criterion_group, criterion_main, Criterion};
use laneshift::{prelude::*, Config, Laneshift, Lock, Session, Value};
use std::time::Duration;
use tower::ServiceExt;

const KEY: &str = "base64:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=";

fn bench(c: &mut Criterion) {
    let rt = tokio::runtime::Runtime::new().unwrap();
    let url = std::env::var("LANESHIFT_TEST_REDIS").unwrap_or_else(|_| "redis://127.0.0.1:6379/15".into());
    let cfg = serde_json::json!({"app_key": KEY, "redis": {"url": url}, "cache": {"prefix": "bench_"}, "session": {"driver": "redis"}});
    let ls = rt.block_on(Laneshift::connect(Config::from_json(&cfg.to_string()).unwrap())).unwrap();
    let app = App::new(ls.clone());
    let raw = ls.cache().unwrap();
    let cache = app.cache();
    rt.block_on(async {
        raw.put("k", &Value::str("hello world"), Duration::from_secs(600)).await.unwrap();
    });

    let mut g = c.benchmark_group("cache_get");
    g.bench_function("raw", |b| b.to_async(&rt).iter(|| async { raw.get("k").await.unwrap() }));
    g.bench_function("helper", |b| b.to_async(&rt).iter(|| async { cache.get::<String>("k").await.unwrap() }));
    g.finish();

    // CPU only (no Redis): what the helper adds on top of the raw `Value` round trip.
    let mut g = c.benchmark_group("cache_codec_string");
    let bytes = laneshift::php::serialize(&Value::str("hello world"));
    g.bench_function("raw", |b| b.iter(|| laneshift::php::unserialize(std::hint::black_box(&bytes)).unwrap()));
    g.bench_function("helper", |b| {
        b.iter(|| serde_json::from_value::<String>(laneshift::php::unserialize(std::hint::black_box(&bytes)).unwrap().to_json()).unwrap())
    });
    g.finish();
    let mut g = c.benchmark_group("cache_codec_struct");
    let doc = serde_json::json!({"id": 7, "name": "Lamp", "tags": ["a", "b"], "price": 12.5});
    let pv = laneshift::helpers::cache::to_php(&doc);
    let pb = laneshift::php::serialize(&pv);
    g.bench_function("raw(Value in/out)", |b| {
        b.iter(|| {
            let v = laneshift::php::unserialize(std::hint::black_box(&pb)).unwrap();
            laneshift::php::serialize(&v)
        })
    });
    g.bench_function("helper(serde struct in/out)", |b| {
        b.iter(|| {
            let v: serde_json::Value = serde_json::from_value(laneshift::php::unserialize(std::hint::black_box(&pb)).unwrap().to_json()).unwrap();
            laneshift::php::serialize(&laneshift::helpers::cache::to_php(&v))
        })
    });
    g.finish();

    let mut g = c.benchmark_group("cache_put");
    g.bench_function("raw", |b| b.to_async(&rt).iter(|| async { raw.put("p", &Value::str("hello world"), Duration::from_secs(60)).await.unwrap() }));
    g.bench_function("helper", |b| b.to_async(&rt).iter(|| async { cache.put("p", &"hello world", 60).await.unwrap() }));
    g.finish();

    let mut g = c.benchmark_group("lock");
    g.bench_function("raw", |b| {
        b.to_async(&rt).iter(|| async {
            let gd = Lock::acquire(&raw, "l", Duration::from_secs(10)).await.unwrap().unwrap();
            gd.release().await.unwrap();
        })
    });
    g.bench_function("helper", |b| b.to_async(&rt).iter(|| async { app.lock("l", 10).get(|| async {}).await.unwrap().unwrap() }));
    g.finish();

    // session load: guest request (no cookie) is the pure-overhead case; the router adds axum + the full web stack.
    let headers = http::HeaderMap::new();
    let mut g = c.benchmark_group("session_load");
    g.bench_function("raw", |b| b.to_async(&rt).iter(|| async { Session::load(&ls, &headers).await.unwrap() }));
    let router = Router::new().route("/", get(|ctx: Ctx| async move { ctx.user_id().map(|i| i.to_string()).unwrap_or_default() })).web_api(&app);
    let raw_router = {
        let ls = ls.clone();
        Router::new().route("/", get(|h: axum::http::HeaderMap| async move { Session::load(&ls, &h).await.unwrap().user_id.map(|i| i.to_string()).unwrap_or_default() }))
    };
    g.bench_function("raw_in_router", |b| b.to_async(&rt).iter(|| async { raw_router.clone().oneshot(Request::get("/").body(Body::empty()).unwrap()).await.unwrap() }));
    // the same three layers written out by hand: this is the fair raw comparison for web_api
    let raw_stack = {
        let (ls, ls2) = (ls.clone(), ls.clone());
        Router::new()
            .route("/", get(|h: axum::http::HeaderMap| async move { Session::load(&ls2, &h).await.unwrap().user_id.map(|i| i.to_string()).unwrap_or_default() }))
            .layer(axum::middleware::from_fn_with_state(ls.clone(), laneshift::axum_support::maintenance_layer))
            .layer(axum::middleware::from_fn(laneshift::axum_support::trace_layer))
    };
    g.bench_function("raw_stack_in_router(trace+maintenance+session by hand)", |b| {
        b.to_async(&rt).iter(|| async { raw_stack.clone().oneshot(Request::get("/").body(Body::empty()).unwrap()).await.unwrap() })
    });
    g.bench_function("helper_ctx_in_router(web_api: trace+maintenance+session)", |b| {
        b.to_async(&rt).iter(|| async { router.clone().oneshot(Request::get("/").body(Body::empty()).unwrap()).await.unwrap() })
    });
    g.finish();
}

criterion_group!(benches, bench);
criterion_main!(benches);
