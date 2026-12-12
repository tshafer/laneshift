use std::borrow::Cow;

use aes_gcm::{
    aead::{rand_core::RngCore, Aead, KeyInit, OsRng, Payload},
    Aes256Gcm,
};
use base64::{engine::general_purpose::URL_SAFE_NO_PAD as B64, Engine};
use hmac::{Hmac, Mac};
use http::{header::COOKIE, HeaderMap, Method};
use percent_encoding::percent_decode_str;
use redis::{aio::ConnectionManager, AsyncCommands};
use serde_json::Value;
use sha1::Sha1;
use sha2::{Digest, Sha256};
use subtle::ConstantTimeEq;

#[derive(Debug, thiserror::Error)]
pub enum Error {
    /// A guest: no cookie, a forged or expired one, or nothing stored for it.
    #[error("no session")]
    NoSession,
    /// The cookie is genuine but what is stored for it cannot be read (wrong `encrypted`
    /// flag, encryptor or format). A server error, never a guest (ANY-TO-ANY §3).
    #[error("stored session cannot be decoded")]
    Undecodable,
    #[error("configuration: {0}")]
    Config(&'static str),
    #[error(transparent)]
    Redis(#[from] redis::RedisError),
}

/// `SESSION_DRIVER`, with what each needs.
#[allow(clippy::large_enum_variant)] // built once per process
#[derive(Clone)]
pub enum Driver {
    Cookie,
    Redis {
        conn: ConnectionManager,
        /// The redis connection's `keyPrefix`.
        key_prefix: String,
    },
    /// Fetch `data` yourself (`WHERE id = session_id AND` not expired), then `decode`.
    Database,
}

/// Mirrors the app's `config/session.ts`, `encryption.ts` and `auth.ts`.
#[derive(Clone)]
pub struct Config {
    /// `APP_KEY` first, then any older keys.
    pub app_keys: Vec<String>,
    pub driver: Driver,
    pub cookie_name: String,
    pub encryptor_id: String,
    pub guard: String,
    /// `stores.redis/database({ encrypt: true })`
    pub encrypted: bool,
}

impl Config {
    pub fn new(app_key: impl Into<String>, driver: Driver) -> Self {
        Self {
            app_keys: vec![app_key.into()],
            driver,
            cookie_name: "adonis-session".into(),
            encryptor_id: "gcm".into(),
            guard: "web".into(),
            encrypted: false,
        }
    }
}

#[derive(Debug, Clone)]
pub struct Session {
    pub id: String,
    pub data: Value,
    guard: String,
}

impl Session {
    /// Reads a dotted path, like `session.get('a.b')`.
    pub fn get(&self, path: &str) -> Option<&Value> {
        path.split('.').try_fold(&self.data, |v, key| v.get(key))
    }

    /// Mints a token Shield accepts, for forms in pages the lane renders. `None` until
    /// AdonisJS has given the session a `csrf-secret`.
    pub fn csrf_token(&self) -> Option<String> {
        let secret = self.data.get("csrf-secret")?.as_str()?;
        let salt = format!("{:08x}", OsRng.next_u32());
        Some(token(&salt, secret))
    }

    /// The logged-in user of the configured guard.
    pub fn user_id(&self) -> Option<String> {
        match self.data.get(format!("auth_{}", self.guard))? {
            Value::Number(n) if n.as_i64() != Some(0) => Some(n.to_string()),
            Value::String(s) if !s.is_empty() => Some(s.clone()),
            _ => None,
        }
    }
}

#[derive(Clone)]
pub struct Adonis {
    cfg: Config,
}

impl Adonis {
    pub fn new(cfg: Config) -> Result<Self, Error> {
        if cfg.app_keys.is_empty() || cfg.app_keys.iter().any(|k| k.len() < 16) {
            return Err(Error::Config("APP_KEY must be at least 16 characters"));
        }
        Ok(Self { cfg })
    }

    /// Verifies the signed session id cookie.
    pub fn session_id(&self, headers: &HeaderMap) -> Result<String, Error> {
        self.verified_id(headers).ok_or(Error::NoSession)
    }

    fn verified_id(&self, headers: &HeaderMap) -> Option<String> {
        let raw = cookie(headers, &self.cfg.cookie_name)?;
        let (encoded, mac) = raw.strip_prefix("s:")?.split_once('.')?;
        let mac = B64.decode(mac).ok()?;
        let valid = self.cfg.app_keys.iter().any(|k| {
            let mut h =
                <Hmac<Sha256> as Mac>::new_from_slice(&Sha256::digest(k)).expect("any length");
            h.update(encoded.as_bytes());
            h.verify_slice(&mac).is_ok()
        });
        if !valid {
            return None;
        }
        match open(&B64.decode(encoded).ok()?, Some(&self.cfg.cookie_name)).ok()? {
            Value::String(id) if !id.is_empty() => Some(id),
            _ => None,
        }
    }

    /// Loads the request's session with the cookie or redis driver.
    pub async fn session(&self, headers: &HeaderMap) -> Result<Session, Error> {
        let id = self.session_id(headers)?;
        match &self.cfg.driver {
            Driver::Cookie => {
                // The encrypted envelope carries no purpose: the name is bound as AAD.
                let stored = cookie(headers, &id).ok_or(Error::NoSession)?;
                let plain = stored
                    .strip_prefix("e:")
                    .and_then(|c| self.decrypt(c, &id))
                    .ok_or(Error::Undecodable)?;
                let data = open(&plain, None)?;
                self.build(id, data)
            }
            Driver::Redis { conn, key_prefix } => {
                let contents: Option<String> =
                    conn.clone().get(format!("{key_prefix}{id}")).await?;
                self.decode(&id, &contents.ok_or(Error::NoSession)?)
            }
            Driver::Database => Err(Error::Config("use session_id and decode with a database")),
        }
    }

    /// Turns a stored value (redis string or `sessions.data`) into a session.
    pub fn decode(&self, id: &str, contents: &str) -> Result<Session, Error> {
        let data = if self.cfg.encrypted {
            open(&self.decrypt(contents, id).ok_or(Error::Undecodable)?, None)?
        } else {
            open(contents.as_bytes(), Some(id))?
        };
        self.build(id.to_owned(), data)
    }

    fn build(&self, id: String, data: Value) -> Result<Session, Error> {
        if !data.is_object() {
            return Err(Error::Undecodable);
        }
        Ok(Session {
            id,
            data,
            guard: self.cfg.guard.clone(),
        })
    }

    /// Shield's check: true for safe methods, otherwise the request needs a token made from
    /// the session's `csrf-secret`. Pass the `_csrf` form field if the request has one.
    pub fn verify_csrf(
        &self,
        method: &Method,
        headers: &HeaderMap,
        field: Option<&str>,
        session: Option<&Session>,
    ) -> bool {
        if matches!(*method, Method::GET | Method::HEAD | Method::OPTIONS) {
            return true;
        }
        let Some(secret) = session.and_then(|s| s.data.get("csrf-secret")?.as_str()) else {
            return false;
        };
        let header = |name: &str| headers.get(name).and_then(|v| v.to_str().ok());
        let token = field
            .or_else(|| header("x-csrf-token"))
            .filter(|t| !t.is_empty())
            .map(str::to_owned)
            .or_else(|| {
                let value = percent_decode_str(header("x-xsrf-token")?)
                    .decode_utf8()
                    .ok()?;
                let plain = self.decrypt(value.strip_prefix("e:")?, "XSRF-TOKEN")?;
                open(&plain, None).ok()?.as_str().map(str::to_owned)
            });
        token.is_some_and(|t| valid_token(secret, &t))
    }

    /// Opens `<id>.[v1:]<ciphertext>.<iv>.<tag>` with any of the keys.
    fn decrypt(&self, value: &str, purpose: &str) -> Option<Vec<u8>> {
        let [id, body, iv, tag]: [&str; 4] =
            value.split('.').collect::<Vec<_>>().try_into().ok()?;
        if id != self.cfg.encryptor_id {
            return None;
        }
        let (body, current) = match body.strip_prefix("v1:") {
            Some(rest) => (rest, true),
            None => (body, false),
        };
        let iv: [u8; 12] = B64.decode(iv).ok()?.try_into().ok()?;
        let tag: [u8; 16] = B64.decode(tag).ok()?.try_into().ok()?;
        let mut sealed = B64.decode(body).ok()?;
        sealed.extend_from_slice(&tag);
        self.cfg.app_keys.iter().find_map(|k| {
            let mut key: [u8; 32] = Sha256::digest(k).into();
            if current {
                key = hkdf32(&key, format!("aes-256-gcm:v1:{id}").as_bytes());
            }
            Aes256Gcm::new(&key.into())
                .decrypt(
                    &iv.into(),
                    Payload {
                        msg: &sealed,
                        aad: purpose.as_bytes(),
                    },
                )
                .ok()
        })
    }
}

/// HKDF-SHA256 with an empty salt, one output block.
fn hkdf32(ikm: &[u8], info: &[u8]) -> [u8; 32] {
    let hmac = |key: &[u8], parts: &[&[u8]]| -> [u8; 32] {
        let mut h = <Hmac<Sha256> as Mac>::new_from_slice(key).expect("any length");
        parts.iter().for_each(|p| h.update(p));
        h.finalize().into_bytes().into()
    };
    hmac(&hmac(&[0; 32], &[ikm]), &[info, &[1]])
}

fn token(salt: &str, secret: &str) -> String {
    let hash = Sha1::digest(format!("{salt}-{secret}"));
    format!("{salt}-{}", B64.encode(hash))
}

fn valid_token(secret: &str, got: &str) -> bool {
    got.split_once('-')
        .is_some_and(|(salt, _)| token(salt, secret).as_bytes().ct_eq(got.as_bytes()).into())
}

/// Unwraps a MessageBuilder envelope, checking purpose and expiry.
fn open(envelope: &[u8], purpose: Option<&str>) -> Result<Value, Error> {
    let mut e: Value = serde_json::from_slice(envelope).map_err(|_| Error::Undecodable)?;
    if e.get("purpose").and_then(Value::as_str) != purpose {
        return Err(Error::Undecodable);
    }
    if let Some(date) = e.get("expiryDate").filter(|d| !d.is_null()) {
        let date = date
            .as_str()
            .and_then(|d| chrono::DateTime::parse_from_rfc3339(d).ok())
            .ok_or(Error::Undecodable)?;
        if date < chrono::Utc::now() {
            return Err(Error::NoSession);
        }
    }
    e.get_mut("message")
        .map(Value::take)
        .filter(|m| !m.is_null())
        .ok_or(Error::Undecodable)
}

/// The first cookie of that name, percent-decoded.
fn cookie<'a>(headers: &'a HeaderMap, name: &str) -> Option<Cow<'a, str>> {
    let raw = headers
        .get_all(COOKIE)
        .iter()
        .filter_map(|h| h.to_str().ok())
        .flat_map(|h| h.split(';'))
        .find_map(|pair| {
            let (k, v) = pair.split_once('=')?;
            (k.trim() == name).then(|| v.trim().trim_matches('"'))
        })?;
    percent_decode_str(raw).decode_utf8().ok()
}
