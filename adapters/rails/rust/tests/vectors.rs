//! Bytes produced by Rails itself (`../test/vectors.rb`).
use base64::{engine::general_purpose::STANDARD as B64, Engine};
use http::{HeaderMap, Method};
use laneshift_rails::*;
use serde_json::json;

fn vectors(store: &str) -> (Rails, Value) {
    let all: Value = serde_json::from_str(include_str!("../../test/vectors.json")).unwrap();
    let v = all[store].clone();
    let cfg = serde_json::from_value(json!({
        "session": {"store": "cookie", "cookie": "_app_session", "key": v["key"]},
        "signed_cookie": {"key": v["signed_key"], "digest": "sha1"},
        "csrf": {"per_form": true, "origin_check": true},
    }))
    .unwrap();
    (Rails::offline(cfg).unwrap(), v)
}

fn headers(pairs: &[(&str, &str)]) -> HeaderMap {
    pairs.iter().map(|(k, v)| (http::HeaderName::from_bytes(k.as_bytes()).unwrap(), v.parse().unwrap())).collect()
}

fn text(v: &Value) -> &str {
    v.as_str().unwrap()
}

#[tokio::test]
async fn cookie_session_devise_and_rails_auth() {
    let (rails, v) = vectors("cookie");
    let cookie = text(&v["login"]["cookie"]);
    let h = headers(&[("cookie", cookie)]);
    let s = rails.session(&h).await.unwrap().expect("session");
    assert_eq!(s.get("greeting").unwrap(), "héllo/wörld");
    let salt = text(&v["login"]["salt"]).to_string();
    assert_eq!(s.warden("user"), Some((json!(1), salt.as_str())));
    assert_eq!(rails.rails_session_id(&h), Some(42));

    let ok = rails.devise_user(&s, "user", |_| async { Ok::<_, std::io::Error>(Some(salt.clone())) }).await.unwrap();
    assert_eq!(ok, Some(json!(1)));
    let changed = rails.devise_user(&s, "user", |_| async { Ok::<_, std::io::Error>(Some("new".into())) }).await.unwrap();
    assert_eq!(changed, None, "a password change must sign the session out");

    let tampered = cookie.replace("_app_session=", "_app_session=AAAA");
    assert!(rails.session(&headers(&[("cookie", &tampered)])).await.unwrap().is_none());
    // a signed cookie moved to another name fails the purpose check
    let moved = cookie.replace("session_id=", "other_id=").replace("_app_session=", "session_id=");
    assert_eq!(rails.rails_session_id(&headers(&[("cookie", &moved)])), None);
}

#[tokio::test]
async fn csrf() {
    let (rails, v) = vectors("cookie");
    let s = rails.session(&headers(&[("cookie", text(&v["login"]["cookie"]))])).await.unwrap().unwrap();
    let (global, per_form, other) = (text(&v["login"]["global"]), text(&v["login"]["per_form"]), text(&v["guest"]["global"]));
    let real = s.csrf_token().unwrap().to_string();
    let post = |path: &str, header: &str, param: &str, origin: &str| {
        let mut h = vec![("host", "app.test")];
        if !header.is_empty() {
            h.push(("x-csrf-token", header));
        }
        if !origin.is_empty() {
            h.push(("origin", origin));
        }
        rails.verify_csrf(&Method::POST, path, &headers(&h), (!param.is_empty()).then_some(param), Some(&s))
    };
    assert!(post("/submit", global, "", ""));
    assert!(post("/anything", "", global, ""));
    assert!(post("/submit", "", per_form, "http://app.test"));
    assert!(!post("/other", "", per_form, ""));
    // bound to POST: a form_with token for one method is not good for another
    assert!(!rails.verify_csrf(&Method::DELETE, "/submit", &headers(&[]), Some(per_form), Some(&s)));
    assert!(post("/x", &real, "", ""));
    assert!(!post("/submit", "", "", ""));
    assert!(!post("/submit", other, "", ""));
    assert!(!post("/submit", "!!!", "", ""));
    assert!(!post("/submit", global, "", "http://evil.test"));
    assert!(!post("/submit", global, "", "null"));
}

#[test]
fn cache_store_session() {
    let (_, v) = vectors("cache");
    let raw = B64.decode(text(&v["login"]["redis_value"])).unwrap();
    let Some(Value::Object(data)) = decode_entry(&raw).unwrap() else { panic!("not a hash") };
    let s = Session { data };
    assert_eq!(s.warden("user"), Some((json!(1), text(&v["login"]["salt"]))));
    assert_eq!(s.get("greeting").unwrap(), "héllo/wörld");
    assert!(s.csrf_token().is_some());
}

#[test]
fn cache_entries() {
    let (_, v) = vectors("cookie");
    assert_eq!(decode_entry(&B64.decode(text(&v["expired_entry"])).unwrap()).unwrap(), None, "expired");
    for (name, entry) in v["cache"].as_object().unwrap() {
        let raw = B64.decode(text(&entry["raw"])).unwrap();
        let got = decode_entry(&raw);
        if name == "binary" {
            assert!(got.is_err(), "binary values are reported, not mangled");
            continue;
        }
        assert_eq!(got.unwrap().unwrap(), entry["json"], "{name}");
    }
}

#[test]
fn marshal_round_trip_and_garbage() {
    let v = json!({"a": [0, 122, 123, -123, -124, 70000, (1 << 30) - 1, 1 << 30, i64::MIN, u64::MAX / 4, 2.5, true, false, null, "é"]});
    assert_eq!(marshal::load(&marshal::dump(&v).unwrap()).unwrap(), v);
    for bad in [&b""[..], b"\x04\x08", b"\x04\x08[\x7f", b"\x04\x08o:\x06X\x00", b"\x04\x08[\x06@\x00", b"\x04\x08i\x04"] {
        assert!(marshal::load(bad).is_err(), "{bad:?}");
    }
}

/// Read by `../../test/writes.rb`, which hands each entry to Rails' cache coder.
#[test]
fn emit_entries() {
    let values: Vec<Value> = serde_json::from_str(include_str!("../../test/writes.json")).unwrap();
    for v in values {
        println!("ENTRY {}", B64.encode(encode_entry(&v, Some(std::time::Duration::from_secs(3600))).unwrap()));
    }
}
