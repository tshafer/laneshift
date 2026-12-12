//! Maintenance mode (`php artisan down`) and shared feature flags for the demo's Rust lane.
//! Same code the `laneshift:make:lane rust` scaffold ships; see ARCHITECTURE.md sections 11 and 12.
use axum::{
    extract::Request,
    http::{header, HeaderName, HeaderValue, StatusCode},
    middleware::Next,
    response::{IntoResponse, Response},
};
use serde_json::Value;
use std::io::{BufRead, BufReader, Read, Write};
use std::net::{TcpStream, ToSocketAddrs};
use std::time::Duration;

fn env(name: &str) -> Option<String> {
    std::env::var(name).ok().filter(|v| !v.is_empty())
}

/// axum middleware: answers with the maintenance response while `storage/framework/down` exists.
pub async fn guard(req: Request, next: Next) -> Response {
    let accept_json = req.headers().get(header::ACCEPT).and_then(|v| v.to_str().ok()).map_or(false, |v| v.contains("json"));
    match maintenance(req.uri().path(), accept_json) {
        None => next.run(req).await,
        Some((status, ctype, extra, body)) => {
            let mut r = (StatusCode::from_u16(status).unwrap_or(StatusCode::SERVICE_UNAVAILABLE), body).into_response();
            let h = r.headers_mut();
            h.insert(header::CONTENT_TYPE, HeaderValue::from_str(&ctype).unwrap());
            h.insert(HeaderName::from_static("x-served-by"), HeaderValue::from_static("rust"));
            for (k, v) in extra {
                if let (Ok(k), Ok(v)) = (HeaderName::from_bytes(k.as_bytes()), HeaderValue::from_str(&v)) {
                    h.insert(k, v);
                }
            }
            r
        }
    }
}

// ---- maintenance mode: storage/framework/down written by `php artisan down` ----

fn read_down() -> Option<Value> {
    let raw = std::fs::read_to_string(env("LANESHIFT_DOWN_FILE").unwrap_or("storage/framework/down".into())).ok()?;
    Some(serde_json::from_str(&raw).unwrap_or(Value::Null))
}

pub fn is_down() -> bool {
    read_down().is_some()
}

/// Some((status, content-type, extra headers, body)) when the request must be answered by maintenance mode.
pub fn maintenance(path: &str, accept_json: bool) -> Option<(u16, String, Vec<(String, String)>, String)> {
    let d = read_down()?;
    if path == "/__laneshift/health" {
        return None;
    }
    let trim = |s: &str| if s.trim_matches('/').is_empty() { "/".to_string() } else { s.trim_matches('/').to_string() };
    let p = trim(path);
    for e in d["except"].as_array().into_iter().flatten().filter_map(|e| e.as_str()) {
        if glob(&trim(e), &p) {
            return None;
        }
    }
    if let Some(r) = d["redirect"].as_str().filter(|r| !r.is_empty() && r.trim_matches('/') != path.trim_matches('/')) {
        return Some((302, "text/plain".into(), vec![("Location".into(), r.into())], String::new()));
    }
    let mut h = vec![];
    for (k, name) in [("retry", "Retry-After"), ("refresh", "Refresh")] {
        if let Some(n) = d[k].as_u64().filter(|n| *n > 0) {
            h.push((name.to_string(), n.to_string()));
        }
    }
    let status = d["status"].as_u64().filter(|s| *s > 0).unwrap_or(503) as u16;
    Some(match d["template"].as_str().filter(|t| !t.is_empty()) {
        Some(t) => (status, "text/html; charset=utf-8".into(), h, t.into()),
        None if accept_json => (status, "application/json".into(), h, r#"{"message":"Service Unavailable"}"#.into()),
        None => (status, "text/plain".into(), h, "Service Unavailable".into()),
    })
}

/// `*` matches any characters including `/` (Laravel's Str::is).
fn glob(pat: &str, s: &str) -> bool {
    let parts: Vec<&str> = pat.split('*').collect();
    if parts.len() == 1 {
        return pat == s;
    }
    let (first, last) = (parts[0], parts[parts.len() - 1]);
    if !s.starts_with(first) || s.len() < first.len() + last.len() || !s.ends_with(last) {
        return false;
    }
    let mut rest = &s[first.len()..s.len() - last.len()];
    for m in &parts[1..parts.len() - 1] {
        match rest.find(m) {
            Some(i) => rest = &rest[i + m.len()..],
            None => return false,
        }
    }
    true
}

// ---- feature flags: Redis HASH <prefix>laneshift:flags, field = name, value = JSON ----

/// True for any truthy JSON value; a missing flag is off.
pub fn flag_enabled(redis_url: &str, prefix: &str, name: &str) -> Result<bool, String> {
    Ok(match hget(redis_url, &format!("{prefix}laneshift:flags"), name)? {
        None => false,
        Some(raw) => match serde_json::from_str::<Value>(&raw).unwrap_or(Value::Null) {
            Value::Null => false,
            Value::Bool(b) => b,
            Value::Number(n) => n.as_f64().unwrap_or(0.0) != 0.0,
            Value::String(s) => !s.is_empty(),
            _ => true,
        },
    })
}

// A tiny RESP client (AUTH + SELECT + HGET) so the scaffold needs no redis crate.
// ponytail: no TLS (rediss://) and one connection per call; swap in the `redis` crate or `laneshift`.
fn hget(url: &str, key: &str, field: &str) -> Result<Option<String>, String> {
    let rest = url.strip_prefix("redis://").ok_or("no redis url (REDIS_URL or redis.url in the exported config)")?;
    let (auth, rest) = rest.rsplit_once('@').unwrap_or(("", rest));
    let (host, db) = rest.split_once('/').unwrap_or((rest, ""));
    let host = if host.contains(':') { host.to_string() } else { format!("{host}:6379") };
    let addr = host.to_socket_addrs().map_err(|e| e.to_string())?.next().ok_or("bad redis host")?;
    let conn = TcpStream::connect_timeout(&addr, Duration::from_secs(1)).map_err(|e| e.to_string())?;
    conn.set_read_timeout(Some(Duration::from_secs(2))).ok();
    let mut rd = BufReader::new(conn.try_clone().map_err(|e| e.to_string())?);
    let mut conn = conn;
    let mut cmd = |args: &[&str]| -> Result<Option<String>, String> {
        let mut out = format!("*{}\r\n", args.len());
        for a in args {
            out += &format!("${}\r\n{a}\r\n", a.len());
        }
        conn.write_all(out.as_bytes()).map_err(|e| e.to_string())?;
        let mut line = String::new();
        rd.read_line(&mut line).map_err(|e| e.to_string())?;
        let line = line.trim_end();
        match line.chars().next() {
            Some('-') => Err(format!("redis: {}", &line[1..])),
            Some('$') if line == "$-1" => Ok(None),
            Some('$') => {
                let mut buf = vec![0u8; line[1..].parse::<usize>().map_err(|e| e.to_string())? + 2];
                rd.read_exact(&mut buf).map_err(|e| e.to_string())?;
                buf.truncate(buf.len() - 2);
                Ok(Some(String::from_utf8_lossy(&buf).into()))
            }
            _ => Ok(Some(line.get(1..).unwrap_or("").into())),
        }
    };
    if let Some(pw) = auth.split_once(':').map(|(_, p)| p).filter(|p| !p.is_empty()) {
        cmd(&["AUTH", pw])?;
    }
    if !db.is_empty() {
        cmd(&["SELECT", db])?;
    }
    cmd(&["HGET", key, field])
}
