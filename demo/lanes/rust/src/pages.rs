//! Fallback lane pages (ARCHITECTURE §29). Serves what `php artisan demo:export-pages` rendered (same Blade, same bytes, four
//! sentinels filled in per request) plus static pass-through of public/demo, site/dist and the docs build, so with
//! "Serve everything with: rust" the pages that can leave PHP do. Everything else is pinned to PHP in config/laneshift.php.
use crate::AppState;
use axum::{
    extract::State,
    http::{header, HeaderMap, HeaderValue, Method, StatusCode, Uri},
    response::{IntoResponse, Response},
};
use laneshift::Session;
use serde::Deserialize;
use std::{collections::HashMap, path::{Path, PathBuf}, sync::{Arc, Mutex}, time::SystemTime};

const LANE: &str = "rust";

#[derive(Deserialize)]
struct PageSet {
    guest: String,
    user: String,
}

#[derive(Deserialize, Default)]
struct Rule {
    exact: Option<String>,
    file: Option<String>,
    prefix: Option<String>,
    dir: Option<String>,
    index: Option<String>,
    #[serde(default)]
    docs: bool,
}

#[derive(Deserialize)]
struct Manifest {
    pages: HashMap<String, PageSet>,
    #[serde(rename = "static")]
    statics: Vec<Rule>,
}

fn dir() -> PathBuf {
    PathBuf::from(std::env::var("LANESHIFT_PAGES").unwrap_or_default())
}

/// Re-read when the file changes, so `demo:export-pages` needs no lane restart.
fn manifest() -> Option<Arc<Manifest>> {
    static CACHE: Mutex<Option<(SystemTime, Arc<Manifest>)>> = Mutex::new(None);
    let path = dir().join("manifest.json");
    let mt = std::fs::metadata(&path).ok()?.modified().ok()?;
    let mut c = CACHE.lock().unwrap();
    if let Some((t, m)) = c.as_ref() {
        if *t == mt {
            return Some(m.clone());
        }
    }
    let m: Arc<Manifest> = Arc::new(serde_json::from_slice(&std::fs::read(&path).ok()?).ok()?);
    *c = Some((mt, m.clone()));
    Some(m)
}

/// htmlspecialchars(ENT_QUOTES) the way Blade's {{ }} writes it.
fn blade(s: &str) -> String {
    s.replace('&', "&amp;").replace('<', "&lt;").replace('>', "&gt;").replace('"', "&quot;").replace('\'', "&#039;")
}

fn fill(html: &str, csrf: &str, uid: &str, email: &str) -> String {
    html.replace("__LS_CSRF__", &blade(csrf)).replace("__LS_EMAIL__", &blade(email)).replace("__LS_UID__", &blade(uid)).replace("__LS_LANE__", LANE)
}

fn content_type(p: &Path) -> &'static str {
    match p.extension().and_then(|e| e.to_str()).map(str::to_ascii_lowercase).as_deref() {
        Some("css") => "text/css",
        Some("js") | Some("mjs") => "text/javascript",
        Some("svg") => "image/svg+xml",
        Some("html") => "text/html; charset=UTF-8",
        Some("json") | Some("map") => "application/json",
        Some("woff2") => "font/woff2",
        Some("png") => "image/png",
        Some("jpg") => "image/jpeg",
        Some("webp") => "image/webp",
        Some("ico") => "image/x-icon",
        Some("txt") => "text/plain",
        Some("xml") => "application/xml",
        _ => "application/octet-stream",
    }
}

fn percent_decode(s: &str) -> String {
    let b = s.as_bytes();
    let (mut out, mut i) = (Vec::with_capacity(b.len()), 0);
    while i < b.len() {
        if b[i] == b'%' && i + 2 < b.len() {
            if let Ok(v) = u8::from_str_radix(&s[i + 1..i + 3], 16) {
                out.push(v);
                i += 3;
                continue;
            }
        }
        out.push(b[i]);
        i += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// File under `rule.dir` for the rest of the URL path; never outside it.
fn resolve(r: &Rule, rel: &str) -> Option<PathBuf> {
    let rel = percent_decode(rel);
    if rel.split('/').any(|seg| seg == ".." || seg.contains('\\')) {
        return None;
    }
    let rel = rel.trim_matches('/');
    let root = PathBuf::from(r.dir.as_deref()?);
    let cands: Vec<String> = if r.docs {
        if rel.is_empty() { vec!["index.html".into()] } else { vec![rel.to_string(), format!("{rel}.html"), format!("{rel}/index.html")] }
    } else if rel.is_empty() {
        r.index.iter().cloned().collect()
    } else {
        vec![rel.to_string()]
    };
    cands.into_iter().map(|c| root.join(c)).find(|f| f.is_file())
}

/// The policy all three lanes use: hashed Vite/VitePress output is immutable, everything else revalidates.
fn cache_control(path: &str) -> &'static str {
    if ["/assets/", "/docs/assets/", "/build/assets/"].iter().any(|p| path.starts_with(p)) { "public, max-age=31536000, immutable" } else { "no-cache, public" }
}

fn file_response(f: &Path, path: &str, req: &HeaderMap) -> Response {
    match std::fs::read(f) {
        Ok(b) => {
            let modified = std::fs::metadata(f).and_then(|m| m.modified()).ok().map(|t| chrono::DateTime::<chrono::Utc>::from(t).format("%a, %d %b %Y %H:%M:%S GMT").to_string());
            // exact-date match is enough: browsers echo Last-Modified back verbatim
            let fresh = modified.is_some() && req.get(header::IF_MODIFIED_SINCE).and_then(|v| v.to_str().ok()) == modified.as_deref();
            let mut r = if fresh { StatusCode::NOT_MODIFIED.into_response() } else { b.into_response() };
            if let Some(v) = modified.and_then(|m| HeaderValue::from_str(&m).ok()) {
                r.headers_mut().insert(header::LAST_MODIFIED, v);
            }
            r.headers_mut().insert(header::CACHE_CONTROL, HeaderValue::from_static(cache_control(path)));
            r.headers_mut().insert(header::CONTENT_TYPE, HeaderValue::from_static(content_type(f)));
            r.headers_mut().insert("x-served-by", HeaderValue::from_static(LANE));
            r
        }
        Err(_) => StatusCode::NOT_FOUND.into_response(),
    }
}

/// The JSON PHP produced for this op at export time (demo:export-pages). Whitelisted op names only.
fn contracts_data(uri: &Uri, req: &HeaderMap) -> Response {
    let op = uri.query().unwrap_or("").split('&').find_map(|p| p.strip_prefix("op=")).map(percent_decode);
    match op.as_deref().filter(|o| !o.is_empty()).unwrap_or("billing.invoice.find") {
        op @ ("billing.invoice.find" | "billing.invoice.list" | "billing.invoice.create") => file_response(&dir().join(format!("contracts.{op}.json")), uri.path(), req),
        _ => StatusCode::NOT_FOUND.into_response(),
    }
}

/// Router fallback: every GET/HEAD no other route claims.
/// One exported page filled for this visitor: guest or user variant, CSRF token, email, lane.
async fn render(s: &AppState, set: &PageSet, sess: Option<&Session>) -> std::io::Result<String> {
    let (mut file, mut csrf, mut uid, mut email) = (&set.guest, String::new(), String::new(), String::new());
    if let Some(x) = sess {
        csrf = x.csrf_token.clone().unwrap_or_default();
        if let Some(id) = x.user_id {
            if let Ok(Some(e)) = sqlx::query_scalar::<_, String>("SELECT email FROM users WHERE id = ?1").bind(id).fetch_optional(&s.pool).await {
                (file, uid, email) = (&set.user, id.to_string(), e);
            }
        }
    }
    Ok(fill(&std::fs::read_to_string(dir().join(file))?, &csrf, &uid, &email))
}

/// The exported page at `path`, for handlers that put their own content into it.
pub async fn shell(s: &AppState, headers: &HeaderMap, path: &str) -> Option<String> {
    let m = manifest()?;
    let sess = Session::load(&s.ls, headers).await.ok().filter(|x| x.exists);
    render(s, m.pages.get(path)?, sess.as_ref()).await.ok()
}

pub async fn serve(State(s): State<AppState>, method: Method, uri: Uri, headers: HeaderMap) -> Response {
    if method != Method::GET && method != Method::HEAD {
        return StatusCode::METHOD_NOT_ALLOWED.into_response();
    }
    let Some(m) = manifest() else {
        return (StatusCode::SERVICE_UNAVAILABLE, "fallback lane has no exported pages: run php artisan demo:export-pages").into_response();
    };
    let path = uri.path();
    if path == "/demo/contracts/data" {
        return contracts_data(&uri, &headers);
    }
    if let Some(set) = m.pages.get(path) {
        let sess = Session::load(&s.ls, &headers).await.ok().filter(|x| x.exists);
        let booted = uri.query().map_or(false, |q| q.split('&').any(|p| p == "booted=1"));
        if sess.is_none() && !booted {
            // no Laravel session yet, so no CSRF token: PHP mints one, then sends the visitor back (?booted=1 stops loops)
            let next = uri.path_and_query().map(|p| p.as_str()).unwrap_or("/");
            let enc: String = next.bytes().map(|c| if c.is_ascii_alphanumeric() || b"-_.~".contains(&c) { (c as char).to_string() } else { format!("%{c:02X}") }).collect();
            return (StatusCode::FOUND, [(header::LOCATION, format!("/lane/boot?next={enc}")), (header::HeaderName::from_static("x-served-by"), LANE.to_string())]).into_response();
        }
        return match render(&s, set, sess.as_ref()).await {
            Ok(html) => {
                let mut r = html.into_response();
                let h = r.headers_mut();
                h.insert(header::CONTENT_TYPE, HeaderValue::from_static("text/html; charset=UTF-8"));
                h.insert(header::CACHE_CONTROL, HeaderValue::from_static("no-cache, private"));
                h.insert("x-served-by", HeaderValue::from_static(LANE));
                r
            }
            Err(e) => (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()).into_response(),
        };
    }
    for r in &m.statics {
        if r.exact.as_deref() == Some(path) {
            return file_response(Path::new(r.file.as_deref().unwrap_or("")), path, &headers);
        }
        if let Some(rest) = r.prefix.as_deref().and_then(|p| path.strip_prefix(p)) {
            if let Some(f) = resolve(r, rest) {
                return file_response(&f, path, &headers);
            }
        }
    }
    StatusCode::NOT_FOUND.into_response()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn fills_like_blade() {
        assert_eq!(fill(r#"<b>__LS_EMAIL__</b> __LS_UID__ __LS_LANE__ __LS_CSRF__"#, "tok", "7", r#"a'b"<c>&"#), "<b>a&#039;b&quot;&lt;c&gt;&amp;</b> 7 rust tok");
    }

    #[test]
    fn resolve_stays_inside_dir() {
        let d = std::env::temp_dir().join(format!("ls-pages-{}", std::process::id()));
        std::fs::create_dir_all(d.join("g")).unwrap();
        std::fs::write(d.join("index.html"), "x").unwrap();
        std::fs::write(d.join("g/x.html"), "x").unwrap();
        let r = Rule { dir: Some(d.to_string_lossy().into()), docs: true, ..Default::default() };
        assert!(resolve(&r, "").is_some() && resolve(&r, "g/x").is_some());
        assert!(resolve(&r, "../etc/passwd").is_none() && resolve(&r, "%2e%2e/x").is_none() && resolve(&r, "nope").is_none());
    }
}
