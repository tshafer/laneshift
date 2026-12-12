//! Signed URLs exactly like `UrlGenerator::signedRoute/temporarySignedRoute` + `hasValidSignature`:
//! `signature` = hex `hmac_sha256(url, key)` over the URL with query keys sorted (as `ksort` does when Laravel
//! builds it) and `expires` included. The key is the raw `APP_KEY` string (including any `base64:` prefix),
//! because that is what Laravel's key resolver hands to `hash_hmac`.
use hmac::{Hmac, Mac};
use subtle::ConstantTimeEq;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SignedError {
    /// No signature, or it does not match the URL under any key.
    Invalid,
    /// Signature fine, `expires` is in the past.
    Expired,
}
impl std::fmt::Display for SignedError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(match self { Self::Invalid => "Invalid signature.", Self::Expired => "Signature expired." })
    }
}
impl std::error::Error for SignedError {}

#[derive(Clone)]
pub struct Signed {
    /// Current `APP_KEY` first, then `APP_PREVIOUS_KEYS` (verification tries all, signing uses the first).
    keys: Vec<String>,
}

fn hmac_hex(key: &str, data: &str) -> String {
    let mut m = <Hmac<sha2::Sha256> as Mac>::new_from_slice(key.as_bytes()).unwrap();
    m.update(data.as_bytes());
    hex::encode(m.finalize().into_bytes())
}

fn now() -> i64 {
    std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).map_or(0, |d| d.as_secs() as i64)
}

fn name(pair: &str) -> &str {
    pair.split('=').next().unwrap_or("")
}

fn decode(s: &str) -> String {
    percent_encoding::percent_decode_str(&s.replace('+', " ")).decode_utf8_lossy().into_owned()
}

impl Signed {
    pub fn new(app_key: &str, previous: &[String]) -> Self {
        Self { keys: std::iter::once(app_key.to_string()).chain(previous.iter().cloned()).collect() }
    }

    /// `signedRoute` / `temporarySignedRoute` for an absolute URL (`expires_at` = unix seconds).
    pub fn make(&self, url: &str, expires_at: Option<i64>) -> String {
        let url = url.split('#').next().unwrap_or("");
        let (path, query) = url.split_once('?').unwrap_or((url, ""));
        let mut pairs: Vec<String> = query.split('&').filter(|p| !p.is_empty()).map(String::from).collect();
        if let Some(e) = expires_at.filter(|e| *e != 0) {
            pairs.push(format!("expires={e}"));
        }
        pairs.sort_by(|a, b| name(a).cmp(name(b))); // PHP ksort($parameters)
        let base = if pairs.is_empty() { path.to_string() } else { format!("{path}?{}", pairs.join("&")) };
        let sep = if pairs.is_empty() { '?' } else { '&' };
        format!("{base}{sep}signature={}", hmac_hex(&self.keys[0], &base))
    }

    /// Same as [`make`](Self::make) for `route(..., absolute: false)`: pass the path (+ query) only.
    pub fn make_relative(&self, path_and_query: &str, expires_at: Option<i64>) -> String {
        self.make(path_and_query, expires_at)
    }

    /// `hasValidSignature($request, absolute: true, $ignore)` on the full request URL.
    pub fn verify(&self, request_url: &str, ignore: &[&str]) -> Result<(), SignedError> {
        self.check(request_url, ignore, true, now())
    }

    /// `hasValidRelativeSignature`: only the request path + query are signed.
    pub fn verify_relative(&self, request_url: &str, ignore: &[&str]) -> Result<(), SignedError> {
        self.check(request_url, ignore, false, now())
    }

    /// [`verify`](Self::verify) / [`verify_relative`](Self::verify_relative) with an explicit clock (tests).
    pub fn check(&self, request_url: &str, ignore: &[&str], absolute: bool, now: i64) -> Result<(), SignedError> {
        let url = request_url.split('#').next().unwrap_or("");
        let (path, query) = url.split_once('?').unwrap_or((url, ""));
        let url = if absolute {
            path.trim_end_matches('/').to_string()
        } else {
            // '/'.$request->path(): the root path is "/", so Laravel ends up with "//" there.
            let rest = match path.find("://") {
                Some(i) => path[i + 3..].find('/').map_or("", |j| &path[i + 3 + j..]),
                None => path,
            };
            format!("/{}", match rest.trim_matches('/') { "" => "/", p => p })
        };
        let kept = query.split('&').filter(|p| name(p) != "signature" && !ignore.contains(&name(p))).collect::<Vec<_>>().join("&");
        let original = format!("{url}?{kept}");
        let original = original.trim_end_matches('?');
        let q = |k: &str| query.split('&').rev().find(|p| name(p) == k).map(|p| decode(p.split_once('=').map_or("", |x| x.1)));
        let sig = q("signature").ok_or(SignedError::Invalid)?;
        if !self.keys.iter().any(|k| bool::from(hmac_hex(k, original).as_bytes().ct_eq(sig.as_bytes()))) {
            return Err(SignedError::Invalid);
        }
        match q("expires").and_then(|e| e.trim().parse::<i64>().ok()) {
            Some(e) if e != 0 && now > e => Err(SignedError::Expired),
            _ => Ok(()),
        }
    }
}
