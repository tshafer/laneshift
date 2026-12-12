//! Cross-language tests: real Illuminate (PHP) <-> this crate, against a real Redis and real sqlite.
//! Needs `php`, `composer` (first run only) and Redis at $LANESHIFT_TEST_REDIS (default db 15 on localhost).
use laneshift::{crypt::{Cipher, Encrypter}, session::verify_csrf, Config, Lock, Laneshift, Session, Value};
use serde_json::{json, Value as J};
use std::{process::Command, sync::Once, time::Duration};

const KEY: &str = "base64:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=";
const OLD: &str = "base64:Hh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4=";

fn dir() -> String {
    format!("{}/tests/php", env!("CARGO_MANIFEST_DIR"))
}
fn redis_url() -> String {
    std::env::var("LANESHIFT_TEST_REDIS").unwrap_or_else(|_| "redis://127.0.0.1:6379/15".into())
}
fn rid() -> String {
    uuid_like()
}
fn uuid_like() -> String {
    (0..10).map(|_| (b'a' + rand_u8() % 26) as char).collect()
}
fn rand_u8() -> u8 {
    use std::time::{SystemTime, UNIX_EPOCH};
    static N: std::sync::atomic::AtomicU64 = std::sync::atomic::AtomicU64::new(0);
    let n = N.fetch_add(0x9E37_79B9, std::sync::atomic::Ordering::Relaxed) ^ SystemTime::now().duration_since(UNIX_EPOCH).unwrap().as_nanos() as u64;
    (n.wrapping_mul(0x2545F4914F6CDD1D) >> 33) as u8
}

/// Run `laravel.php <cmd> <args>` and parse its JSON output.
fn php(cmd: &str, mut args: J) -> J {
    static INSTALL: Once = Once::new();
    INSTALL.call_once(|| {
        if !std::path::Path::new(&format!("{}/vendor/autoload.php", dir())).exists() {
            let ok = Command::new("composer").args(["install", "-q", "--no-interaction"]).current_dir(dir()).status().expect("composer");
            assert!(ok.success(), "composer install failed");
        }
    });
    args["redis"] = redis_url().into();
    let out = Command::new("php").arg(format!("{}/laravel.php", dir())).arg(cmd).arg(args.to_string()).output().expect("php");
    assert!(out.status.success(), "php {cmd} failed: {}{}", String::from_utf8_lossy(&out.stdout), String::from_utf8_lossy(&out.stderr));
    serde_json::from_slice(&out.stdout).unwrap_or_else(|e| panic!("php {cmd} bad json {e}: {}", String::from_utf8_lossy(&out.stdout)))
}

async fn ls(extra: J) -> Laneshift {
    let mut c = json!({"app_key": KEY, "redis": {"url": redis_url()}, "cache": {"prefix": format!("t{}_", rid())}});
    for (k, v) in extra.as_object().unwrap() {
        c[k] = v.clone();
    }
    Laneshift::connect(Config::from_json(&c.to_string()).unwrap()).await.unwrap()
}

fn headers(pairs: &[(&str, &str)]) -> http::HeaderMap {
    let mut h = http::HeaderMap::new();
    for (k, v) in pairs {
        h.insert(http::HeaderName::from_bytes(k.as_bytes()).unwrap(), v.parse().unwrap());
    }
    h
}

const SID: &str = "abcdefghij0123456789abcdefghij0123456789";

#[test]
fn cookies_php_to_rust_and_back() {
    for (cipher, c) in [("AES-256-CBC", Cipher::Cbc), ("AES-256-GCM", Cipher::Gcm)] {
        let enc = Encrypter::new(KEY, &[], c).unwrap();
        let from_php = php("encrypt_cookie", json!({"key": KEY, "cipher": cipher, "name": "c", "value": "héllo|wörld"}));
        assert_eq!(enc.decrypt_cookie("c", from_php.as_str().unwrap()).as_deref(), Some("héllo|wörld"), "{cipher}");
        assert_eq!(enc.decrypt_cookie("other", from_php.as_str().unwrap()), None, "prefix is bound to the cookie name");

        let from_rust = enc.encrypt_cookie("c", "value-1").unwrap();
        let r = php("decrypt_cookie", json!({"key": KEY, "cipher": cipher, "name": "c", "cookie": from_rust}));
        assert_eq!(r, json!({"valid": true, "value": "value-1"}), "{cipher}");
    }
}

#[test]
fn previous_keys_and_tampering() {
    let enc = Encrypter::new(KEY, &[OLD.into()], Cipher::Cbc).unwrap();
    let old = php("encrypt_cookie", json!({"key": OLD, "name": "c", "value": "x"}));
    assert_eq!(enc.decrypt_cookie("c", old.as_str().unwrap()).as_deref(), Some("x"));
    assert_eq!(Encrypter::new(KEY, &[], Cipher::Cbc).unwrap().decrypt_cookie("c", old.as_str().unwrap()), None);
    let good = php("encrypt_cookie", json!({"key": KEY, "name": "c", "value": "x"}));
    let mut bad = good.as_str().unwrap().to_string();
    bad.insert(10, 'A');
    assert_eq!(enc.decrypt_cookie("c", &bad), None);
}

#[tokio::test]
async fn redis_session_user_and_csrf() {
    let l = ls(json!({"session": {"driver": "redis"}})).await;
    let args = json!({"key": KEY, "cache_prefix": l.config().cache.prefix, "id": SID, "csrf": "csrf-123", "user": 42});
    let cookie = php("session_redis", args.clone());
    let h = headers(&[("cookie", &format!("a=b; laravel_session={}; z=1", cookie.as_str().unwrap()))]);

    let s = Session::load(&l, &h).await.unwrap();
    assert!(s.exists);
    assert_eq!((s.id.as_str(), s.user_id, s.csrf_token.as_deref()), (SID, Some(42), Some("csrf-123")));
    assert_eq!(s.get("flash").unwrap().to_json(), json!({"a": 1, "b": [true, null, 1.5]}));

    assert!(verify_csrf(&l, &headers(&[("x-csrf-token", "csrf-123")]), None, &s));
    assert!(verify_csrf(&l, &headers(&[]), Some("csrf-123"), &s));
    assert!(!verify_csrf(&l, &headers(&[("x-csrf-token", "nope")]), None, &s));
    let xsrf = php("xsrf", json!({"key": KEY, "value": "csrf-123"}));
    assert!(verify_csrf(&l, &headers(&[("x-xsrf-token", xsrf.as_str().unwrap())]), None, &s));
    let wrong = php("xsrf", json!({"key": KEY, "value": "other"}));
    assert!(!verify_csrf(&l, &headers(&[("x-xsrf-token", wrong.as_str().unwrap())]), None, &s));

    // guests: no cookie, garbage cookie, valid cookie for a session that no longer exists
    for h in [headers(&[]), headers(&[("cookie", "laravel_session=garbage")])] {
        let g = Session::load(&l, &h).await.unwrap();
        assert!(!g.exists && g.user_id.is_none());
        assert!(!verify_csrf(&l, &headers(&[("x-csrf-token", "csrf-123")]), None, &g));
    }
    l.cache().unwrap().forget(SID).await.unwrap();
    assert!(!Session::load(&l, &h).await.unwrap().exists);
}

#[tokio::test]
async fn redis_session_without_login_has_no_user() {
    let l = ls(json!({})).await;
    let id = "zyxwvutsrq9876543210zyxwvutsrq9876543210";
    let cookie = php("session_redis", json!({"key": KEY, "cache_prefix": l.config().cache.prefix, "id": id, "csrf": "t"}));
    let s = Session::load(&l, &headers(&[("cookie", &format!("laravel_session={}", cookie.as_str().unwrap()))])).await.unwrap();
    assert!(s.exists && s.user_id.is_none());
    l.cache().unwrap().forget(id).await.unwrap();
}

#[tokio::test]
async fn database_session() {
    let path = std::env::temp_dir().join(format!("laneshift-{}.sqlite", rid()));
    std::fs::File::create(&path).unwrap();
    let url = format!("sqlite://{}", path.display());
    let l = ls(json!({"session": {"driver": "database"}, "database": {"url": url}})).await;
    sqlx::query("CREATE TABLE sessions (id VARCHAR PRIMARY KEY, user_id INTEGER NULL, ip_address VARCHAR NULL, user_agent TEXT NULL, payload TEXT NOT NULL, last_activity INTEGER NOT NULL)")
        .execute(l.db().unwrap()).await.unwrap();
    let cookie = php("session_db", json!({"key": KEY, "db": path, "id": SID, "csrf": "db-csrf", "user": 9}));
    let h = headers(&[("cookie", &format!("laravel_session={}", cookie.as_str().unwrap()))]);
    let s = Session::load(&l, &h).await.unwrap();
    assert!(s.exists);
    assert_eq!((s.user_id, s.csrf_token.as_deref()), (Some(9), Some("db-csrf")));
    // expired
    sqlx::query("UPDATE sessions SET last_activity = 1").execute(l.db().unwrap()).await.unwrap();
    assert!(!Session::load(&l, &h).await.unwrap().exists);
    let _ = std::fs::remove_file(path);
}

#[tokio::test]
async fn cache_shares_keys_and_encoding() {
    let l = ls(json!({"redis": {"url": redis_url(), "prefix": "pfx:"}})).await;
    let c = l.cache().unwrap();
    let base = json!({"key": KEY, "cache_prefix": l.config().cache.prefix, "redis_prefix": "pfx:"});
    let put = |k: &str, v: J| php("cache_put", {let mut a = base.clone(); a["k"] = k.into(); a["v"] = v; a});
    let get = |k: &str| php("cache_get", {let mut a = base.clone(); a["k"] = k.into(); a});

    put("n", json!(5));
    put("s", json!("hello"));
    put("f", json!(1.5));
    put("arr", json!({"a": [1, 2], "b": "x"}));
    assert_eq!(c.get("n").await.unwrap(), Some(Value::Int(5)));
    assert_eq!(c.get("s").await.unwrap().unwrap().as_str(), Some("hello"));
    assert_eq!(c.get("f").await.unwrap(), Some(Value::Float(1.5)));
    assert_eq!(c.get("arr").await.unwrap().unwrap().to_json(), json!({"a": [1, 2], "b": "x"}));
    assert_eq!(c.get("missing").await.unwrap(), None);

    let v: Value = (&json!({"k": [1, "two", null, true]})).into();
    c.put("from_rust", &v, Duration::from_secs(60)).await.unwrap();
    c.put("int_rust", &Value::Int(77), Duration::from_secs(60)).await.unwrap();
    c.put("str_rust", &Value::str("naïve"), Duration::from_secs(60)).await.unwrap();
    assert_eq!(get("from_rust"), json!({"k": [1, "two", null, true]}));
    assert_eq!(get("int_rust"), json!("77")); // Laravel returns raw numerics as numeric strings
    assert_eq!(get("str_rust"), json!("naïve"));

    let calls = std::sync::atomic::AtomicUsize::new(0);
    for _ in 0..2 {
        let r = c.remember("rem", Duration::from_secs(60), || async { calls.fetch_add(1, std::sync::atomic::Ordering::SeqCst); Value::str("computed") }).await.unwrap();
        assert_eq!(r.as_str(), Some("computed"));
    }
    assert_eq!(calls.load(std::sync::atomic::Ordering::SeqCst), 1);
    assert_eq!(get("rem"), json!("computed"));

    assert!(c.forget("n").await.unwrap());
    assert_eq!(get("n"), J::Null);
    assert!(!c.forget("n").await.unwrap());
    for k in ["s", "f", "arr", "from_rust", "int_rust", "str_rust", "rem"] {
        c.forget(k).await.unwrap();
    }
}

#[tokio::test]
async fn locks_are_mutually_exclusive_with_laravel() {
    let l = ls(json!({})).await;
    let c = l.cache().unwrap();
    let base = json!({"key": KEY, "cache_prefix": l.config().cache.prefix, "name": "job-lock"});

    // PHP holds it
    let owner = php("lock_acquire", base.clone());
    assert!(owner.is_string());
    assert!(Lock::acquire(&c, "job-lock", Duration::from_secs(10)).await.unwrap().is_none());
    let mut rel = base.clone();
    rel["owner"] = owner;
    assert_eq!(php("lock_release_owner", rel), json!(true));

    // Rust holds it
    let g = Lock::acquire(&c, "job-lock", Duration::from_secs(10)).await.unwrap().expect("free after PHP release");
    assert!(php("lock_acquire", base.clone()).is_null());
    let mut wrong = base.clone();
    wrong["owner"] = "not-the-owner".into();
    assert_eq!(php("lock_release_owner", wrong), json!(false));
    assert!(g.release().await.unwrap());
    assert!(php("lock_acquire", base.clone()).is_string());

    // TTL expiry makes a stale guard's release a no-op
    let c2 = Lock::acquire(&c, "ttl-lock", Duration::from_millis(50)).await.unwrap().unwrap();
    tokio::time::sleep(Duration::from_millis(120)).await;
    let _other = Lock::acquire(&c, "ttl-lock", Duration::from_secs(5)).await.unwrap().unwrap();
    assert!(!c2.release().await.unwrap(), "must not delete someone else's lock");
    let _ = _other.release().await;
    let mut rel = base.clone();
    rel["owner"] = "x".into();
}

async fn del_queue(q: &str) {
    let mut c = redis::Client::open(redis_url()).unwrap().get_multiplexed_async_connection().await.unwrap();
    let keys: Vec<String> = redis::cmd("KEYS").arg(format!("qp:queues:{q}*")).query_async(&mut c).await.unwrap();
    for k in keys {
        redis::cmd("DEL").arg(k).query_async::<()>(&mut c).await.unwrap();
    }
}

async fn queue_env() -> (Laneshift, std::path::PathBuf, String) {
    let path = std::env::temp_dir().join(format!("laneshift-q-{}.sqlite", rid()));
    std::fs::File::create(&path).unwrap();
    let l = ls(json!({"redis": {"url": redis_url(), "prefix": "qp:"}, "database": {"url": format!("sqlite://{}", path.display())}})).await;
    sqlx::query("CREATE TABLE failed_jobs (id INTEGER PRIMARY KEY AUTOINCREMENT, uuid VARCHAR NOT NULL UNIQUE, connection TEXT NOT NULL, queue TEXT NOT NULL, payload TEXT NOT NULL, exception TEXT NOT NULL, failed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)")
        .execute(l.db().unwrap()).await.unwrap();
    (l, path, format!("q{}", rid()))
}

fn qargs(q: &str) -> J {
    json!({"key": KEY, "redis_prefix": "qp:", "queue": q})
}

#[tokio::test]
async fn laravel_pushes_rust_works() {
    let (l, path, q) = queue_env().await;
    let mut a = qargs(&q);
    a.as_object_mut().unwrap().extend(json!({"lane": "rust", "handler": "resize", "args": {"w": 10, "tags": ["a", "b"]}}).as_object().unwrap().clone());
    php("queue_push", a);

    let seen = std::sync::Mutex::new(vec![]);
    let did = l.queue().unwrap().work_once(&q, |j| { seen.lock().unwrap().push(j.clone()); async { Ok(()) } }).await.unwrap();
    assert!(did);
    let j = seen.lock().unwrap()[0].clone();
    assert_eq!((j.lane.as_str(), j.handler.as_str(), j.attempts), ("rust", "resize", 1));
    assert_eq!(j.args, json!({"w": 10, "tags": ["a", "b"]}));
    assert!(!l.queue().unwrap().work_once(&q, |_| async { Ok(()) }).await.unwrap(), "queue drained and reserved entry removed");
    assert_eq!(php("queue_size", qargs(&q)), json!(0));
    del_queue(&q).await;
    let _ = std::fs::remove_file(path);
}

#[tokio::test]
async fn rust_pushes_laravel_pops() {
    let (l, path, q) = queue_env().await;
    let id = l.queue().unwrap().push(&q, "App\\Jobs\\Thumb", "thumb", &json!({"id": 5, "opts": {"fast": true}}), None).await.unwrap();
    let r = php("queue_pop", qargs(&q));
    assert_eq!(r["payload"]["uuid"], json!(id));
    assert_eq!(r["payload"]["displayName"], "App\\Jobs\\Thumb");
    assert_eq!(r["payload"]["data"]["commandName"], "Laneshift\\Bridge\\RunLaneJob");
    assert_eq!((&r["class"], &r["lane"], &r["handler"]), (&json!("Laneshift\\Bridge\\RunLaneJob"), &json!("rust"), &json!("thumb")));
    assert_eq!(r["args"], json!({"id": 5, "opts": {"fast": true}}));
    assert_eq!(r["attempts"], 1);

    // delayed jobs are invisible to Laravel until due
    l.queue().unwrap().push(&q, "X", "later", &json!({}), Some(Duration::from_secs(3600))).await.unwrap();
    assert!(php("queue_pop", qargs(&q)).is_null());
    del_queue(&q).await;
    let _ = std::fs::remove_file(path);
}

#[tokio::test]
async fn failures_retry_and_foreign_lanes() {
    let (l, path, q) = queue_env().await;
    let queue = l.queue().unwrap();

    // maxTries=1 default: handler error -> failed_jobs row, removed from reserved
    let id = queue.push(&q, "Boom", "boom", &json!({}), None).await.unwrap();
    assert!(queue.work_once(&q, |_| async { Err("kaput".to_string()) }).await.unwrap());
    assert_eq!(queue.failed_count(&id).await.unwrap(), 1);
    let (ex, payload): (String, String) = sqlx::query_as("SELECT exception, payload FROM failed_jobs WHERE uuid = ?").bind(&id).fetch_one(l.db().unwrap()).await.unwrap();
    assert_eq!(ex, "kaput");
    assert_eq!(serde_json::from_str::<J>(&payload).unwrap()["attempts"], 1);
    assert!(!queue.work_once(&q, |_| async { Ok(()) }).await.unwrap());

    // maxTries=3: first failure is released to the delayed set, not failed
    let id2 = queue.push(&q, "Retry", "retry", &json!({}), None).await.unwrap();
    let mut conn = redis::Client::open(redis_url()).unwrap().get_multiplexed_async_connection().await.unwrap();
    let raw: String = redis::cmd("LPOP").arg(format!("qp:queues:{q}")).query_async(&mut conn).await.unwrap();
    let mut p: J = serde_json::from_str(&raw).unwrap();
    p["maxTries"] = 3.into();
    redis::cmd("RPUSH").arg(format!("qp:queues:{q}")).arg(p.to_string()).query_async::<()>(&mut conn).await.unwrap();
    assert!(queue.work_once(&q, |_| async { Err("try later".to_string()) }).await.unwrap());
    assert_eq!(queue.failed_count(&id2).await.unwrap(), 0);
    let delayed: i64 = redis::cmd("ZCARD").arg(format!("qp:queues:{q}:delayed")).query_async(&mut conn).await.unwrap();
    assert_eq!(delayed, 1);

    // job addressed to another lane is not run by us
    let go = queue.push_to("go", &q, "G", "gojob", &json!({}), None).await.unwrap();
    let ran = std::sync::atomic::AtomicBool::new(false);
    assert!(queue.work_once(&q, |_| { ran.store(true, std::sync::atomic::Ordering::SeqCst); async { Ok(()) } }).await.unwrap());
    assert!(!ran.load(std::sync::atomic::Ordering::SeqCst));
    assert_eq!(queue.failed_count(&go).await.unwrap(), 0);

    del_queue(&q).await;
    let _ = std::fs::remove_file(path);
}

#[test]
fn health_payload() {
    assert_eq!(laneshift::health_json(), json!({"ok": true, "lane": "rust"}));
}

#[test]
fn php_serialize_roundtrip() {
    use laneshift::php::{serialize, unserialize};
    let v: Value = (&json!({"a": [1, 2.5, "x\"y", null, true], "é": {"n": -3}})).into();
    assert_eq!(unserialize(&serialize(&v)).unwrap(), v);
    assert!(unserialize(b"a:1:{s:1:\"a\";").is_err());
    assert!(unserialize(b"s:99:\"short\";").is_err());
}
