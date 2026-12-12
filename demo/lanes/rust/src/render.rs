//! Server-rendered shop pages for the render-lane switcher: the same HTML as the Blade views (demo/render-pages.md).
use crate::models::Product;
use axum::{
    extract::{Path, Query, State},
    http::{header, HeaderMap, HeaderValue, StatusCode, Uri},
    response::{Html, IntoResponse, Response},
};
use laneshift::{Session, Value};
use maud::{html, Markup, PreEscaped};
use std::{collections::HashMap, time::Instant};

const PER_PAGE: i64 = 12;
const COLS: &str = "id, name, slug, description, printf('%.2f', price) AS price, stock, featured, tags, released_at, created_at, updated_at";
const LANE: &str = "rust";
const P: &str = "/lane/rust";

/// Blade `{{ }}` escaping (`'` becomes `&#039;`), unlike maud's own which leaves `'` alone.
fn e(s: &str) -> PreEscaped<String> {
    let mut o = String::with_capacity(s.len() + 8);
    for c in s.chars() {
        match c {
            '&' => o.push_str("&amp;"),
            '<' => o.push_str("&lt;"),
            '>' => o.push_str("&gt;"),
            '"' => o.push_str("&quot;"),
            '\'' => o.push_str("&#039;"),
            c => o.push(c),
        }
    }
    PreEscaped(o)
}

/// `?tag=..&q=..&page=..` in that order, empty values and page 1 dropped, urlencoded (space = +).
fn query(tag: &str, q: &str, page: i64) -> String {
    let enc = |s: &str| url::form_urlencoded::byte_serialize(s.as_bytes()).collect::<String>();
    let mut v = vec![];
    if !tag.is_empty() {
        v.push(format!("tag={}", enc(tag)));
    }
    if !q.is_empty() {
        v.push(format!("q={}", enc(q)));
    }
    if page > 1 {
        v.push(format!("page={page}"));
    }
    if v.is_empty() { String::new() } else { format!("?{}", v.join("&")) }
}

struct Ctx {
    token: String,
    email: Option<String>,
    cart: Vec<(i64, i64)>,
    path: String, // request path, with prefix
    sw: String,   // switchable path + canonical query, no prefix
}

fn csrf(c: &Ctx) -> Markup {
    html! { input type="hidden" name="_token" value=(c.token) autocomplete="off"; }
}

/// The shared site header, identical to demo/resources/views/layout.blade.php (Demo is current on every lane page).
const SHARED_HEADER: &str = r##"<header id="lsh" class="lsh"><div class="lsh-in"><a class="lsh-brand" href="/" title="laneshift home" aria-label="laneshift home"><svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 3h6l4 6h4M2 9h6M2 15h6l4-6"/></svg><span>laneshift</span></a><nav class="lsh-nav" aria-label="laneshift"><a data-s="home" href="/">Home</a><a data-s="features" href="/#features">Features</a><a data-s="docs" href="/docs/">Docs</a><a data-s="demo" href="/demo/home" aria-current="page">Demo</a><a data-s="shop" href="/shop">Shop</a><a class="lsh-gh-m" href="https://github.com/dply-io/laneshift">GitHub ↗</a></nav><span class="lsh-sp"></span><span class="lsh-tools">"##;
const SHARED_HEADER_END: &str = r##"<button class="lsh-btn" id="theme" type="button" aria-label="Toggle light or dark theme" title="Toggle theme (t)"><span aria-hidden="true">◐</span></button></span><a class="lsh-gh" href="https://github.com/dply-io/laneshift">GitHub ↗</a></div></header>"##;

/// The "Serve everything with" switch, same markup as demo/resources/views/demo/serve-all.blade.php.
const SERVE_ALL: &str = r##"<link rel="stylesheet" href="/demo/serve-all.css"><div class="serve-all" id="serve-all" role="group" aria-label="Serve everything with"><span class="sa-label">Serve everything with:</span> <button type="button" class="pill php" data-lane="php">php</button><button type="button" class="pill rust" data-lane="rust">rust</button><button type="button" class="pill go" data-lane="go">go</button> <span class="sa-note mut" id="sa-note" aria-live="polite"></span> <span class="mut" id="sa-php" title="The PHP server that answered; benchmarks and the Compare panel measure this one"></span></div><script src="/demo/serve-all.js" defer></script>"##;

fn layout(c: &Ctx, title: &str, content: Markup) -> Markup {
    let n: i64 = c.cart.iter().map(|(_, q)| q).sum();
    let cart_label = if n > 0 { format!("Cart ({n})") } else { "Cart".to_string() };
    html! {
        (PreEscaped("<!doctype html>"))
        html lang="en" {
            head {
                meta charset="utf-8"; meta name="viewport" content="width=device-width,initial-scale=1";
                meta name="csrf-token" content=(c.token);
                meta name="color-scheme" content="dark light";
                title { (e(title)) " · laneshift" }
                (PreEscaped("<script>document.documentElement.classList.add('js');try{var t=localStorage.getItem('ls-theme');if(t)document.documentElement.dataset.theme=t}catch(e){}</script>"))
                link rel="stylesheet" href="/demo/demo.css";
                link rel="stylesheet" href="/shared/header.css";
                link rel="stylesheet" href="/shared/highlight.css";
            }
            body {
                a class="skip" href="#main" { "Skip to content" }
                (PreEscaped(SHARED_HEADER))
                @if let Some(email) = &c.email {
                    span class="who-am-i" { (e(email)) }
                    form method="post" action="/logout" { (csrf(c)) button class="logout" type="submit" { "log out" } }
                } @else { a class="logout" href="/login" { "log in" } }
                a class="logout" href={ (P) "/cart" } { (e(&cart_label)) }
                (PreEscaped(SHARED_HEADER_END))
                main id="main" { (content) }
                (footer(c))
                script src="/demo/demo.js" {}
                script src="/shared/header.js" defer {}
                script src="/shared/highlight.js" defer {}
            }
        }
    }
}

fn footer(c: &Ctx) -> Markup {
    html! {
        footer class="statusbar" role="status" aria-label="Lane and timing" {
            div class="statusbar-in" {
                span title="Lane that rendered this page" { span class="badge rust" id="sb-lane" { "rust" } " " span class="hide-s" { "built this page" } }
                span class="pills" role="group" aria-label="Render this page with" {
                    span class="hide-s mut" { "switch to" }
                    @for l in ["php", "rust", "go"] {
                        a class={"pill " (l)} data-lane=(l) href={"/lane/" (l) (e(&c.sw))} aria-current=[(l == LANE).then_some("true")] { (l) }
                    }
                }
                span title="Time until the first byte of this page arrived: proxy hop plus the lane building the page" { "first byte " b class="ms" id="sb-ttfb" { "…" } }
                span class="hide-s" title="Time until the page and all its files finished loading" { "fully loaded " b class="ms" id="sb-load" { "…" } }
                span class="hide-s" id="sb-hist" title="Your last 5 loads of this page per lane: first byte (server render)" {}
                button type="button" class="alt cmp-btn" id="sb-help" aria-expanded="false" aria-controls="sb-explain" title="What do these numbers mean?" { "?" }
                button type="button" class="alt cmp-btn" id="cmp-btn" aria-expanded="false" aria-controls="cmp" { "Compare" }
                span id="sb-last" class="push" aria-live="polite" { span class="mut" { "no lane calls yet" } }
                (PreEscaped(SERVE_ALL))
                span class="hide-s" { kbd { "t" } " theme" }
            }
            div class="cmp" id="cmp" hidden data-path=(e(&c.sw)) {
                div class="cmp-head" { b { "Same page, three lanes" } " " span class="mut" { "fetched 3 warm-up + 20 timed times per lane from this browser; dev machine, includes proxy hop; no caching" } }
                div class="cmp-body" id="cmp-body" { span class="mut" { "press Compare" } }
            }
            (PreEscaped(EXPLAIN))
        }
    }
}

const EXPLAIN: &str = r#"<div class="sb-explain" id="sb-explain" hidden>
    <b>Reading the bar</b>
    <dl>
      <dt><span class="badge php">lane</span> built this page</dt><dd>Which lane rendered the HTML you are looking at. Use <i>switch to</i> to render the same page with another lane.</dd>
      <dt>first byte</dt><dd>Milliseconds from your browser asking for this page until the first byte came back (proxy hop + the lane building the page).</dd>
      <dt>fully loaded</dt><dd>Milliseconds until the page and its CSS, JS and images had all finished.</dd>
      <dt>php 17 <i>(14)</i> 33 <i>(22)</i> …</dt><dd>Your last 5 loads of this page with that lane, oldest first. The big number is the first byte; the small one in brackets is how long the lane itself spent rendering (the <code>Server-Timing: render</code> header). The gap between them is the network and the proxy. A dash means that lane has not been tried yet: click its pill.</dd>
      <dt>last call</dt><dd>The most recent API request this page made: which lane answered it and how long it took.</dd>
    </dl>
  </div>"#;

struct Req {
    started: Instant,
    ctx: Ctx,
}

/// Session, user and cart; `Err` is the redirect to /lane/boot for a visitor with no session yet.
async fn begin(s: &crate::AppState, headers: &HeaderMap, uri: &Uri, booted: bool, sw: String) -> Result<Req, Response> {
    let started = Instant::now();
    let sess = Session::load(&s.ls, headers).await.map_err(crate::fail)?;
    if !sess.exists && !booted {
        let next = uri.path_and_query().map(|p| p.as_str()).unwrap_or("/");
        let enc: String = url::form_urlencoded::byte_serialize(next.as_bytes()).collect();
        return Err((StatusCode::FOUND, [(header::LOCATION, format!("/lane/boot?next={enc}"))]).into_response());
    }
    let email = match sess.user_id {
        Some(id) => sqlx::query_scalar::<_, String>("SELECT email FROM users WHERE id = ?1").bind(id).fetch_optional(&s.pool).await.ok().flatten(),
        None => None,
    };
    let cart = match sess.get("cart") {
        Some(Value::Array(kv)) => kv.iter().filter_map(|(k, v)| Some((k.as_i64()?, v.as_i64()?))).collect(),
        _ => vec![],
    };
    let ctx = Ctx { token: sess.csrf_token.unwrap_or_default(), email, cart, path: uri.path().to_string(), sw };
    Ok(Req { started, ctx })
}

fn finish(r: Req, title: &str, content: Markup) -> Response {
    let body = layout(&r.ctx, title, content).into_string();
    page(body, r.started)
}

fn page(body: String, started: Instant) -> Response {
    let mut res = Html(body).into_response();
    let h = res.headers_mut();
    h.insert(header::CONTENT_TYPE, HeaderValue::from_static("text/html; charset=UTF-8"));
    h.insert(header::CACHE_CONTROL, HeaderValue::from_static("no-store"));
    h.insert("x-served-by", HeaderValue::from_static("rust"));
    h.insert("server-timing", HeaderValue::from_str(&format!("render;dur={:.2}", started.elapsed().as_secs_f64() * 1000.0)).unwrap());
    res
}

pub async fn shop(State(s): State<crate::AppState>, headers: HeaderMap, uri: Uri, Query(qs): Query<HashMap<String, String>>) -> Response {
    let tag = qs.get("tag").cloned().unwrap_or_default();
    let q = qs.get("q").cloned().unwrap_or_default();
    let want = qs.get("page").and_then(|p| p.parse::<i64>().ok()).filter(|p| *p >= 1).unwrap_or(1);
    let r = match begin(&s, &headers, &uri, qs.contains_key("booted"), format!("/shop{}", query(&tag, &q, want))).await {
        Ok(r) => r,
        Err(res) => return res,
    };
    let mut wh = vec![];
    let mut binds: Vec<String> = vec![];
    if !tag.is_empty() {
        binds.push(format!("%\"{tag}\"%"));
        wh.push(format!("tags LIKE ?{}", binds.len()));
    }
    if !q.is_empty() {
        binds.push(format!("%{}%", q.replace('\\', "\\\\").replace('%', "\\%").replace('_', "\\_")));
        let n = binds.len();
        wh.push(format!("(name LIKE ?{n} ESCAPE '\\' OR description LIKE ?{n} ESCAPE '\\')"));
    }
    let wh = if wh.is_empty() { String::new() } else { format!(" WHERE {}", wh.join(" AND ")) };
    let csql = format!("SELECT COUNT(*) FROM products{wh}");
    let mut cq = sqlx::query_scalar::<_, i64>(&csql);
    for b in &binds {
        cq = cq.bind(b);
    }
    let total = match cq.fetch_one(&s.pool).await { Ok(n) => n, Err(e) => return crate::fail(e) };
    let last = ((total + PER_PAGE - 1) / PER_PAGE).max(1);
    let n = binds.len();
    let psql = format!("SELECT {COLS} FROM products{wh} ORDER BY name LIMIT ?{} OFFSET ?{}", n + 1, n + 2);
    let mut pq = sqlx::query_as::<_, Product>(&psql);
    for b in &binds {
        pq = pq.bind(b);
    }
    let products = match pq.bind(PER_PAGE).bind((want - 1) * PER_PAGE).fetch_all(&s.pool).await { Ok(p) => p, Err(e) => return crate::fail(e) };
    let content = html! {
        h1 { "Shop " span class="badge rust" { "rust" } }
        p class="lead" { "Rendered by Rust. Add things to the cart, then see the same cart from the Rust and Go lanes on the " a href="/demo/session" { "session page" } "." }
        @if !tag.is_empty() || !q.is_empty() {
            p class="mut" { "Showing " @if !q.is_empty() { "“" (e(&q)) "”" } " " @if !tag.is_empty() { "tagged " (e(&tag)) } " · " a href={(P) "/shop"} { "clear" } }
        }
        form method="get" action={(P) "/shop"} class="row" role="search" {
            @if !tag.is_empty() { input type="hidden" name="tag" value=(e(&tag)); }
            input name="q" value=(e(&q)) placeholder="Search products" aria-label="Search products"; button class="alt" { "Search" }
        }
        div class="grid" {
            @for p in &products {
                div class="card" { a href={(P) "/shop/" (e(&p.slug))} { strong { (e(&p.name)) } } br;
                    span class="mut" { "$" (p.price) " · " (p.stock) " in stock" } br;
                    @for t in p.tags.as_array().into_iter().flatten().filter_map(|t| t.as_str()) {
                        a class="badge" href={(P) "/shop" (e(&query(t, "", 1)))} { (e(t)) } " "
                    }
                    form method="post" action="/cart/add" class="row" { (csrf(&r.ctx)) input type="hidden" name="product_id" value=(p.id); button { "Add to cart" } }
                }
            }
        }
        @if last > 1 {
            nav class="pager row" aria-label="Pages" {
                @if want > 1 { a class="btn alt" href={(P) "/shop" (e(&query(&tag, &q, want - 1)))} { "‹ prev" } }
                span class="mut" { "page " (want) " of " (last) }
                @if want < last { a class="btn alt" href={(P) "/shop" (e(&query(&tag, &q, want + 1)))} { "next ›" } }
            }
        }
    };
    finish(r, "Shop", content)
}

pub async fn show(State(s): State<crate::AppState>, headers: HeaderMap, uri: Uri, Path(slug): Path<String>, Query(qs): Query<HashMap<String, String>>) -> Response {
    let r = match begin(&s, &headers, &uri, qs.contains_key("booted"), format!("/shop/{}", uri.path().rsplit('/').next().unwrap_or(&slug))).await {
        Ok(r) => r,
        Err(res) => return res,
    };
    let p = match sqlx::query_as::<_, Product>(&format!("SELECT {COLS} FROM products WHERE slug = ?1 LIMIT 1")).bind(&slug).fetch_optional(&s.pool).await {
        Ok(Some(p)) => p,
        Ok(None) => return (StatusCode::NOT_FOUND, "Not found").into_response(),
        Err(e) => return crate::fail(e),
    };
    let content = html! {
        h1 { (e(&p.name)) } p class="lead" { (e(&p.description)) }
        p { "$" (p.price) " · released " (p.released_at.format("%b %-d, %Y").to_string()) }
        form method="post" action="/cart/add" { (csrf(&r.ctx)) input type="hidden" name="product_id" value=(p.id); button { "Add to cart" } }
        p { a href={(P) "/shop"} { "‹ back to the shop" } }
    };
    finish(r, &p.name, content)
}

/// The session cart's products with quantities, ordered by id.
async fn cart_lines(s: &crate::AppState, ctx: &Ctx) -> Result<Vec<(Product, i64)>, Response> {
    if ctx.cart.is_empty() {
        return Ok(vec![]);
    }
    let ids = ctx.cart.iter().map(|(i, _)| i.to_string()).collect::<Vec<_>>().join(",");
    let ps = sqlx::query_as::<_, Product>(&format!("SELECT {COLS} FROM products WHERE id IN ({ids}) ORDER BY id")).fetch_all(&s.pool).await.map_err(crate::fail)?;
    Ok(ps.into_iter().map(|p| { let q = ctx.cart.iter().find(|(i, _)| *i == p.id).map_or(0, |x| x.1); (p, q) }).collect())
}

pub async fn cart(State(s): State<crate::AppState>, headers: HeaderMap, uri: Uri, Query(qs): Query<HashMap<String, String>>) -> Response {
    let r = match begin(&s, &headers, &uri, qs.contains_key("booted"), "/cart".into()).await {
        Ok(r) => r,
        Err(res) => return res,
    };
    let lines = match cart_lines(&s, &r.ctx).await {
        Ok(l) => l,
        Err(res) => return res,
    };
    let content = html! {
        h1 { "Cart " span class="badge rust" { "rust" } }
        @for (p, qty) in &lines { div class="card" { (qty) " × " (e(&p.name)) " — $" (p.price) } }
        @if lines.is_empty() { p class="mut" { "Empty. " a href={(P) "/shop"} { "Go shopping." } } }
        @else {
            div class="row" {
                a class="btn" href={(P) "/checkout"} { "Check out" }
                form method="post" action="/cart/clear" { (csrf(&r.ctx)) button class="alt" { "Clear" } }
            }
        }
    };
    finish(r, "Cart", content)
}

fn money(cents: i64) -> String {
    format!("{}.{:02}", cents / 100, cents % 100)
}

pub async fn checkout(State(s): State<crate::AppState>, headers: HeaderMap, uri: Uri, Query(qs): Query<HashMap<String, String>>) -> Response {
    let r = match begin(&s, &headers, &uri, qs.contains_key("booted"), "/checkout".into()).await {
        Ok(r) => r,
        Err(res) => return res,
    };
    let lines = match cart_lines(&s, &r.ctx).await {
        Ok(l) => l,
        Err(res) => return res,
    };
    let cents = |p: &Product, q: i64| q * (p.price.to_string().parse::<f64>().unwrap_or(0.0) * 100.0).round() as i64;
    let total: i64 = lines.iter().map(|(p, q)| cents(p, *q)).sum();
    let content = html! {
        h1 { "Checkout " span class="badge rust" { "rust" } }
        p class="lead" { "Rendered by Rust. Check the order, then place it. The next page shows what happened, step by step." }
        @if lines.is_empty() { p class="mut" { "Empty. " a href={(P) "/shop"} { "Go shopping." } } }
        @else {
            table {
                thead { tr { th { "Item" } th { "Qty" } th { "Price" } th { "Line total" } } }
                tbody { @for (p, qty) in &lines { tr { td { (e(&p.name)) } td { (qty) } td { "$" (p.price) } td { "$" (money(cents(p, *qty))) } } } }
                tfoot { tr { th colspan="3" { "Total" } th { "$" (money(total)) } } }
            }
            div class="row" {
                form method="post" action="/checkout" { (csrf(&r.ctx)) button { "Place order" } } " "
                a href={(P) "/cart"} { "Back to cart" }
            }
        }
    };
    finish(r, "Checkout", content)
}

/// Only the shell; /demo/checkout.js fills it from PHP, which checks the order is this session's.
pub async fn order(State(s): State<crate::AppState>, headers: HeaderMap, uri: Uri, Path(id): Path<u64>, Query(qs): Query<HashMap<String, String>>) -> Response {
    let r = match begin(&s, &headers, &uri, qs.contains_key("booted"), format!("/order/{id}")).await {
        Ok(r) => r,
        Err(res) => return res,
    };
    let content = html! {
        h1 { "Order #" (id) " " span class="badge rust" { "rust" } }
        p class="lead" { "Rendered by Rust." }
        div id="order" data-id=(id) { p class="mut" { "Loading what happened…" } }
        script src="/demo/checkout.js" {}
    };
    finish(r, "Order", content)
}
