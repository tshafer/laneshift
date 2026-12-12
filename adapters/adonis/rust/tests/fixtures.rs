//! Values produced by the real AdonisJS libraries (`../demo/scripts/fixtures.mjs`).
use http::{header::COOKIE, HeaderMap, Method};
use laneshift_adonis::{Adonis, Config, Driver, Error};
use serde_json::Value;

fn fixtures() -> Value {
    serde_json::from_str(include_str!("../../testdata/fixtures.json")).unwrap()
}

fn s<'a>(f: &'a Value, path: &str) -> &'a str {
    f.pointer(path).unwrap().as_str().unwrap()
}

fn app(f: &Value, keys: &[&str], driver: Driver) -> Adonis {
    let mut cfg = Config::new("", driver);
    cfg.app_keys = keys.iter().map(|k| s(f, k).to_owned()).collect();
    Adonis::new(cfg).unwrap()
}

fn cookies(list: &[&str]) -> HeaderMap {
    let mut h = HeaderMap::new();
    h.insert(COOKIE, list.join("; ").parse().unwrap());
    h
}

fn no_session<T>(r: Result<T, Error>) -> bool {
    matches!(r, Err(Error::NoSession))
}

fn undecodable<T>(r: Result<T, Error>) -> bool {
    matches!(r, Err(Error::Undecodable))
}

#[test]
fn signed_id_cookie() {
    let f = fixtures();
    let a = app(&f, &["/key"], Driver::Cookie);
    let id = |c: &str| a.session_id(&cookies(&[c]));
    let good = s(&f, "/current/idCookie");
    assert_eq!(id(good).unwrap(), s(&f, "/sessionId"));
    assert!(no_session(id(&format!("{}AAAA", &good[..good.len() - 4]))));
    assert!(no_session(id(s(&f, "/current/wrongPurposeCookie"))));
    assert!(no_session(id(s(&f, "/old/idCookie"))), "unknown key");
    let rotated = app(&f, &["/key", "/oldKey"], Driver::Cookie);
    assert!(rotated
        .session_id(&cookies(&[s(&f, "/old/idCookie")]))
        .is_ok());
}

// The cookie driver needs no I/O, so a hand-rolled poll is enough (no tokio macros here).
fn block_on<F: std::future::Future>(f: F) -> F::Output {
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    let mut f = std::pin::pin!(f);
    loop {
        if let std::task::Poll::Ready(v) = f.as_mut().poll(&mut cx) {
            return v;
        }
    }
}

#[test]
fn cookie_store_with_key_rotation() {
    let f = fixtures();
    let a = app(&f, &["/key", "/oldKey"], Driver::Cookie);
    for set in ["current", "old"] {
        let h = cookies(&[
            s(&f, &format!("/{set}/idCookie")),
            s(&f, &format!("/{set}/dataCookie")),
        ]);
        let session = block_on(a.session(&h)).unwrap();
        assert_eq!(session.user_id().as_deref(), Some("7"));
        assert_eq!(session.data["name"], f["values"]["name"]);
        assert_eq!(session.get("nested.a"), Some(&f["values"]["nested"]["a"]));
    }
    let h = cookies(&[s(&f, "/current/idCookie"), s(&f, "/old/dataCookie")]);
    assert!(undecodable(block_on(
        app(&f, &["/key"], Driver::Cookie).session(&h)
    )));
}

#[test]
fn stored_values() {
    let f = fixtures();
    let a = app(&f, &["/key"], Driver::Database);
    let sid = s(&f, "/sessionId");
    let session = a.decode(sid, s(&f, "/storeValue")).unwrap();
    assert_eq!(session.user_id().as_deref(), Some("7"));
    assert!(no_session(a.decode(sid, s(&f, "/expiredStoreValue"))));
    assert!(undecodable(a.decode(sid, s(&f, "/wrongPurposeStoreValue"))));
    assert!(undecodable(
        a.decode(sid, s(&f, "/current/encryptedStoreValue"))
    ));
    assert!(undecodable(a.decode(sid, "garbage")));

    let mut cfg = Config::new(s(&f, "/key"), Driver::Database);
    cfg.encrypted = true;
    let enc = Adonis::new(cfg).unwrap();
    let value = s(&f, "/current/encryptedStoreValue");
    assert!(enc.decode(sid, value).is_ok());
    assert!(undecodable(enc.decode("other", value)));
}

#[test]
fn csrf() {
    let f = fixtures();
    let a = app(&f, &["/key"], Driver::Database);
    let session = a.decode(s(&f, "/sessionId"), s(&f, "/storeValue")).unwrap();
    let post = |name: &'static str, value: &str| {
        let mut h = HeaderMap::new();
        h.insert(name, value.parse().unwrap());
        a.verify_csrf(&Method::POST, &h, None, Some(&session))
    };
    assert!(post("x-csrf-token", s(&f, "/csrfToken")));
    assert!(post("x-xsrf-token", s(&f, "/current/xsrfHeader")));
    assert!(a.verify_csrf(
        &Method::POST,
        &HeaderMap::new(),
        Some(s(&f, "/csrfToken")),
        Some(&session)
    ));
    let minted = session.csrf_token().unwrap();
    assert!(post("x-csrf-token", &minted) && Some(minted) != session.csrf_token());
    assert!(!post("x-csrf-token", s(&f, "/wrongCsrfToken")));
    assert!(!post("x-xsrf-token", s(&f, "/old/xsrfHeader")));
    assert!(!a.verify_csrf(&Method::POST, &HeaderMap::new(), None, Some(&session)));
    assert!(!a.verify_csrf(&Method::POST, &HeaderMap::new(), None, None));
    assert!(a.verify_csrf(&Method::GET, &HeaderMap::new(), None, None));
}
