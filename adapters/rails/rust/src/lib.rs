//! Lets a Rust lane share a Rails app's cookies, sessions, CSRF tokens and `Rails.cache`.
//! Formats: `../DESIGN.md`.
pub mod marshal;

use aes_gcm::{aead::Aead, Aes256Gcm, KeyInit, Nonce};
use base64::{engine::general_purpose::STANDARD as B64, engine::general_purpose::URL_SAFE_NO_PAD, Engine};
use hmac::{Hmac, Mac};
use http::{header, HeaderMap, Method};
use redis::aio::ConnectionManager;
use serde::Deserialize;
pub use serde_json::Value;
use sha2::{Digest, Sha256};
use std::{future::Future, io::Read, time::Duration};

#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error("laneshift: {0}")]
    Config(String),
    #[error("laneshift: {0}")]
    Format(String),
    #[error("laneshift: redis: {0}")]
    Redis(#[from] redis::RedisError),
    /// Your own lookup (database query) failed.
    #[error("laneshift: lookup: {0}")]
    Lookup(Box<dyn std::error::Error + Send + Sync>),
}
pub type Result<T> = std::result::Result<T, Error>;

/// The `rails` key of the config.json written by `rake laneshift:export`.
#[derive(Clone, Deserialize)]
pub struct Config {
    pub session: SessionConfig,
    pub signed_cookie: SignedCookieConfig,
    pub csrf: CsrfConfig,
    pub cache: Option<CacheConfig>,
}
#[derive(Clone, Deserialize)]
pub struct SessionConfig {
    /// `cookie` or `cache`
    pub store: String,
    pub cookie: String,
    /// base64, 32 bytes
    pub key: String,
}
#[derive(Clone, Deserialize)]
pub struct SignedCookieConfig {
    /// base64
    pub key: String,
    pub digest: String,
}
#[derive(Clone, Deserialize)]
pub struct CsrfConfig {
    pub per_form: bool,
    pub origin_check: bool,
}
#[derive(Clone, Deserialize)]
pub struct CacheConfig {
    pub redis: String,
    pub namespace: String,
}

/// A read-only Rails session.
#[derive(Debug, Clone)]
pub struct Session {
    pub data: serde_json::Map<String, Value>,
}

impl Session {
    pub fn get(&self, key: &str) -> Option<&Value> {
        self.data.get(key)
    }
    /// `session["_csrf_token"]`
    pub fn csrf_token(&self) -> Option<&str> {
        self.data.get("_csrf_token")?.as_str()
    }
    /// The id and salt Devise stored for a scope. Compare the salt before trusting the id
    /// (or use [`Rails::devise_user`]).
    pub fn warden(&self, scope: &str) -> Option<(Value, &str)> {
        let [key, salt] = self.data.get(&format!("warden.user.{scope}.key"))?.as_array()?.as_slice() else { return None };
        let [id] = key.as_array()?.as_slice() else { return None };
        let salt = salt.as_str().filter(|s| !s.is_empty())?;
        (!id.is_null()).then(|| (id.clone(), salt))
    }
}

/// `authenticity_token` and `_method` from the request's form, JSON body or query string.
#[derive(Default, Clone, Copy)]
pub struct CsrfParams<'a> {
    pub authenticity_token: Option<&'a str>,
    pub method_override: Option<&'a str>,
}

/// A lane's view of the Rails app (cheap to clone).
#[derive(Clone)]
pub struct Rails {
    cfg: Config,
    session_key: Vec<u8>,
    signed_key: Vec<u8>,
    redis: Option<ConnectionManager>,
}

impl Rails {
    /// Reads an exported config.json and connects to the cache Redis, if the app has one.
    pub async fn open(path: impl AsRef<std::path::Path>) -> Result<Self> {
        #[derive(Deserialize)]
        struct File {
            rails: Option<Config>,
        }
        let data = std::fs::read(&path).map_err(|e| Error::Config(format!("{}: {e}", path.as_ref().display())))?;
        let file: File = serde_json::from_slice(&data).map_err(|e| Error::Config(e.to_string()))?;
        let cfg = file.rails.ok_or_else(|| Error::Config("no \"rails\" key: run `rake laneshift:export`".into()))?;
        let mut rails = Self::offline(cfg)?;
        if let Some(cache) = &rails.cfg.cache {
            rails.redis = Some(ConnectionManager::new(redis::Client::open(cache.redis.as_str())?).await?);
        }
        if rails.cfg.session.store == "cache" && rails.redis.is_none() {
            return Err(Error::Config("cache session store needs a redis cache".into()));
        }
        Ok(rails)
    }

    /// No Redis: cookie sessions, signed cookies and CSRF only.
    pub fn offline(cfg: Config) -> Result<Self> {
        let decode = |k: &str| B64.decode(k).map_err(|_| Error::Config("cookie key is not base64".into()));
        let (session_key, signed_key) = (decode(&cfg.session.key)?, decode(&cfg.signed_cookie.key)?);
        if session_key.len() != 32 || signed_key.is_empty() {
            return Err(Error::Config("config has no cookie keys".into()));
        }
        Ok(Self { cfg, session_key, signed_key, redis: None })
    }

    pub fn config(&self) -> &Config {
        &self.cfg
    }

    /// Unwraps `{"_rails":{"message","exp","pur"}}`, enforcing purpose and expiry.
    fn open_envelope(data: &[u8], cookie: &str) -> Option<Vec<u8>> {
        let v: Value = serde_json::from_slice(data).ok()?;
        let e = v.get("_rails")?;
        if e.get("pur")?.as_str()? != format!("cookie.{cookie}") {
            return None;
        }
        if let Some(exp) = e.get("exp").filter(|v| !v.is_null()) {
            if chrono::DateTime::parse_from_rfc3339(exp.as_str()?).ok()? <= chrono::Utc::now() {
                return None;
            }
        }
        B64.decode(e.get("message")?.as_str()?).ok()
    }

    /// The AES-256-GCM encrypted cookie jar.
    fn decrypt_cookie(&self, headers: &HeaderMap, name: &str) -> Option<Vec<u8>> {
        let value = cookie(headers, name)?;
        let parts: Vec<_> = value.split("--").map(|p| B64.decode(p).ok()).collect::<Option<_>>()?;
        let [ct, iv, tag] = parts.as_slice() else { return None };
        if iv.len() != 12 || tag.len() != 16 {
            return None;
        }
        let cipher = Aes256Gcm::new_from_slice(&self.session_key).ok()?;
        let plain = cipher.decrypt(Nonce::from_slice(iv), [ct.as_slice(), tag].concat().as_slice()).ok()?;
        Self::open_envelope(&plain, name)
    }

    /// The signed cookie jar.
    fn verify_signed(&self, headers: &HeaderMap, name: &str) -> Option<Vec<u8>> {
        let value = cookie(headers, name)?;
        let (data, sum) = value.rsplit_once("--")?;
        let sum = hex::decode(sum).ok()?;
        if self.cfg.signed_cookie.digest == "sha256" {
            let mut mac = <Hmac<Sha256> as Mac>::new_from_slice(&self.signed_key).ok()?;
            mac.update(data.as_bytes());
            mac.verify_slice(&sum).ok()?;
        } else {
            let mut mac = <Hmac<sha1::Sha1> as Mac>::new_from_slice(&self.signed_key).ok()?;
            mac.update(data.as_bytes());
            mac.verify_slice(&sum).ok()?;
        }
        Self::open_envelope(&B64.decode(data).ok()?, name)
    }

    /// The `session_id` cookie of Rails 8's built-in authentication. Only a claim until
    /// the `sessions` row is found: see [`Rails::rails_user`].
    pub fn rails_session_id(&self, headers: &HeaderMap) -> Option<i64> {
        std::str::from_utf8(&self.verify_signed(headers, "session_id")?).ok()?.parse().ok()
    }

    /// Rails 8 authentication. `lookup` returns the `user_id` of the `sessions` row, if it still exists.
    pub async fn rails_user<F, Fut, E>(&self, headers: &HeaderMap, lookup: F) -> Result<Option<Value>>
    where
        F: FnOnce(i64) -> Fut,
        Fut: Future<Output = std::result::Result<Option<Value>, E>>,
        E: std::error::Error + Send + Sync + 'static,
    {
        match self.rails_session_id(headers) {
            Some(id) => lookup(id).await.map_err(|e| Error::Lookup(Box::new(e))),
            None => Ok(None),
        }
    }

    /// Devise. `current_salt` returns the user's `encrypted_password[0, 29]`, or `None` if gone.
    pub async fn devise_user<F, Fut, E>(&self, session: &Session, scope: &str, current_salt: F) -> Result<Option<Value>>
    where
        F: FnOnce(Value) -> Fut,
        Fut: Future<Output = std::result::Result<Option<String>, E>>,
        E: std::error::Error + Send + Sync + 'static,
    {
        let Some((id, salt)) = session.warden(scope) else { return Ok(None) };
        let current = current_salt(id.clone()).await.map_err(|e| Error::Lookup(Box::new(e)))?;
        Ok(current.filter(|c| constant_eq(c.as_bytes(), salt.as_bytes())).map(|_| id))
    }

    /// `None` is a guest: no cookie, a bad one, or no such session in Redis.
    pub async fn session(&self, headers: &HeaderMap) -> Result<Option<Session>> {
        let data = match self.cfg.session.store.as_str() {
            "cookie" => {
                let Some(raw) = self.decrypt_cookie(headers, &self.cfg.session.cookie) else { return Ok(None) };
                if raw.starts_with(&[4, 8]) {
                    return Err(Error::Format("Marshal cookie session; set cookies_serializer to :json".into()));
                }
                serde_json::from_slice(&raw).map_err(|e| Error::Format(format!("session json: {e}")))?
            }
            "cache" => {
                let Some(sid) = cookie(headers, &self.cfg.session.cookie) else { return Ok(None) };
                if sid.len() != 32 || !sid.bytes().all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f')) {
                    return Ok(None);
                }
                let key = format!("_session_id:2::{}", hex::encode(Sha256::digest(sid.as_bytes())));
                let Some(v) = self.cache_read(&key).await? else { return Ok(None) };
                v
            }
            other => return Err(Error::Config(format!("unknown session store {other:?}"))),
        };
        Ok(match data {
            Value::Object(data) => Some(Session { data }),
            _ => None,
        })
    }

    /// Mirrors `verified_request?`: GET and HEAD pass; anything else needs a matching
    /// Origin and authenticity token. `path` is the raw request path (`uri.path()`).
    pub fn verify_csrf(&self, method: &Method, path: &str, headers: &HeaderMap, params: CsrfParams, session: Option<&Session>) -> bool {
        if method == Method::GET || method == Method::HEAD {
            return true;
        }
        if self.cfg.csrf.origin_check && !origin_ok(headers) {
            return false;
        }
        let Some(real) = session.and_then(Session::csrf_token).and_then(decode_token).filter(|t| t.len() == 32) else { return false };
        // Rack::MethodOverride
        let mut verb = method.as_str();
        if method == Method::POST {
            let over = params.method_override.or_else(|| headers.get("x-http-method-override")?.to_str().ok());
            verb = over.filter(|m| !m.is_empty()).unwrap_or(verb);
        }
        let hmac = |id: String| {
            let mut mac = <Hmac<Sha256> as Mac>::new_from_slice(&real).expect("any key length");
            mac.update(id.as_bytes());
            mac.finalize().into_bytes().to_vec()
        };
        let header = headers.get("x-csrf-token").and_then(|h| h.to_str().ok());
        [params.authenticity_token, header].into_iter().flatten().filter_map(decode_token).any(|t| match t.len() {
            32 => constant_eq(&t, &real),
            64 => {
                let u: Vec<u8> = t[..32].iter().zip(&t[32..]).map(|(a, b)| a ^ b).collect();
                constant_eq(&u, &real)
                    || constant_eq(&u, &hmac("!real_csrf_token".into()))
                    || (self.cfg.csrf.per_form
                        && constant_eq(&u, &hmac(format!("{}#{}", path.strip_suffix('/').unwrap_or(path), verb.to_lowercase()))))
            }
            _ => false,
        })
    }

    fn redis(&self) -> Result<ConnectionManager> {
        self.redis.clone().ok_or_else(|| Error::Config("the Rails app has no redis cache_store".into()))
    }

    fn cache_key(&self, key: &str) -> String {
        match self.cfg.cache.as_ref().map(|c| c.namespace.as_str()) {
            Some(ns) if !ns.is_empty() => format!("{ns}:{key}"),
            _ => key.to_string(),
        }
    }

    /// `Rails.cache.read`
    pub async fn cache_read(&self, key: &str) -> Result<Option<Value>> {
        let raw: Option<Vec<u8>> = redis::cmd("GET").arg(self.cache_key(key)).query_async(&mut self.redis()?).await?;
        raw.map(|r| decode_entry(&r)).transpose().map(Option::flatten)
    }

    /// `Rails.cache.write`
    pub async fn cache_write(&self, key: &str, value: &Value, ttl: Option<Duration>) -> Result<()> {
        let mut cmd = redis::cmd("SET");
        cmd.arg(self.cache_key(key)).arg(encode_entry(value, ttl)?);
        if let Some(ttl) = ttl {
            cmd.arg("PX").arg(ttl.as_millis().max(1) as u64);
        }
        Ok(cmd.query_async(&mut self.redis()?).await?)
    }

    /// `Rails.cache.delete`
    pub async fn cache_delete(&self, key: &str) -> Result<()> {
        Ok(redis::cmd("DEL").arg(self.cache_key(key)).query_async(&mut self.redis()?).await?)
    }

    /// `Rails.cache.increment`; `ttl` applies only when the key has no expiry yet (Redis 7+).
    pub async fn cache_increment(&self, key: &str, by: i64, ttl: Option<Duration>) -> Result<i64> {
        let (key, mut conn) = (self.cache_key(key), self.redis()?);
        let n = redis::cmd("INCRBY").arg(&key).arg(by).query_async(&mut conn).await?;
        if let Some(ttl) = ttl {
            redis::cmd("EXPIRE").arg(&key).arg(ttl.as_secs().max(1)).arg("NX").query_async::<()>(&mut conn).await?;
        }
        Ok(n)
    }
}

fn now_secs() -> f64 {
    std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).map_or(0.0, |d| d.as_secs_f64())
}

/// A `Rails.cache` entry (format 7.1). `None` means expired.
pub fn decode_entry(raw: &[u8]) -> Result<Option<Value>> {
    let bad = |m: &str| Error::Format(m.into());
    if !raw.starts_with(&[0x00, 0x11]) {
        // increment/decrement counters and raw: true writes have no header
        let s = std::str::from_utf8(raw).map_err(|_| bad("binary raw cache value"))?;
        if matches!(raw.first(), Some(0 | 1)) {
            return Err(bad("cache format 7.0 entry; set cache_format_version to 7.1"));
        }
        return Ok(Some(s.parse::<i64>().map_or_else(|_| Value::from(s), Value::from)));
    }
    let head = raw.get(..15).ok_or_else(|| bad("truncated cache entry"))?;
    let kind = head[2];
    let expires = f64::from_le_bytes(head[3..11].try_into().unwrap());
    if expires >= 0.0 && expires <= now_secs() {
        return Ok(None);
    }
    let version = i32::from_le_bytes(head[11..15].try_into().unwrap()).max(0) as usize;
    let mut payload = raw.get(15 + version..).ok_or_else(|| bad("truncated cache entry"))?.to_vec();
    if kind & 0x80 != 0 {
        let mut out = Vec::new();
        flate2::read::ZlibDecoder::new(payload.as_slice()).read_to_end(&mut out).map_err(|_| bad("bad zlib cache entry"))?;
        payload = out;
    }
    match kind & 0x7f {
        1 => marshal::load(&payload).map(Some),
        2..=4 => String::from_utf8(payload).map(|s| Some(Value::String(s))).map_err(|_| bad("binary cache value")),
        k => Err(Error::Format(format!("unknown cache entry type {k:#x}"))),
    }
}

/// Strings are stored raw, everything else as Marshal; no compression (Rails reads either).
pub fn encode_entry(value: &Value, ttl: Option<Duration>) -> Result<Vec<u8>> {
    let (kind, payload) = match value {
        Value::String(s) => (2u8, s.clone().into_bytes()),
        v => (1u8, marshal::dump(v)?),
    };
    let expires = ttl.map_or(-1.0, |t| now_secs() + t.as_secs_f64());
    let mut out = vec![0x00, 0x11, kind];
    out.extend_from_slice(&expires.to_le_bytes());
    out.extend_from_slice(&(-1i32).to_le_bytes());
    out.extend(payload);
    Ok(out)
}

fn cookie(headers: &HeaderMap, name: &str) -> Option<String> {
    let raw = headers
        .get_all(header::COOKIE)
        .iter()
        .filter_map(|h| h.to_str().ok())
        .flat_map(|h| h.split(';'))
        .find_map(|p| p.trim().split_once('=').filter(|(k, _)| *k == name).map(|(_, v)| v))?;
    let v = percent_encoding::percent_decode_str(raw).decode_utf8().ok()?;
    (!v.is_empty()).then(|| v.into_owned())
}

fn decode_token(s: &str) -> Option<Vec<u8>> {
    if s.is_empty() {
        return None;
    }
    URL_SAFE_NO_PAD.decode(s.trim_end_matches('=').replace('+', "-").replace('/', "_")).ok()
}

fn constant_eq(a: &[u8], b: &[u8]) -> bool {
    a.len() == b.len() && a.iter().zip(b).fold(0u8, |acc, (x, y)| acc | (x ^ y)) == 0
}

/// Origin is absent or equals the `base_url` Rails would compute behind the proxy.
fn origin_ok(headers: &HeaderMap) -> bool {
    let Some(origin) = headers.get(header::ORIGIN) else { return true };
    let Ok(origin) = origin.to_str() else { return false };
    let last = |name: &str| headers.get(name).and_then(|h| h.to_str().ok()).and_then(|h| h.rsplit(',').next()).map(str::trim);
    let scheme = last("x-forwarded-proto").unwrap_or("http");
    let Some(host) = last("x-forwarded-host").or_else(|| last("host")) else { return false };
    let port = if scheme == "https" { ":443" } else { ":80" };
    origin == format!("{scheme}://{}", host.strip_suffix(port).unwrap_or(host))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn envelope_enforces_purpose_and_expiry() {
        let open = |exp: &str, pur: &str| {
            let e = format!(r#"{{"_rails":{{"message":"NDI=","exp":{exp},"pur":"{pur}"}}}}"#);
            Rails::open_envelope(e.as_bytes(), "session_id")
        };
        assert_eq!(open("null", "cookie.session_id"), Some(b"42".to_vec()));
        assert_eq!(open(r#""2999-01-01T00:00:00.000Z""#, "cookie.session_id"), Some(b"42".to_vec()));
        assert_eq!(open(r#""2001-01-01T00:00:00.000Z""#, "cookie.session_id"), None);
        assert_eq!(open("null", "cookie.other"), None);
    }
}
