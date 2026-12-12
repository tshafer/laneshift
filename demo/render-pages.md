# Render-lane switcher: page inventory and markup contract

Same page, three renderers. `/lane/php/<path>` (Laravel), `/lane/rust/<path>` (Rust), `/lane/go/<path>` (Go) answer the
same GET pages; the proxy already routes `/lane/rust/*` and `/lane/go/*`. **The Blade views are the reference**
(`resources/views/layout.blade.php`, `shop/index|show|cart.blade.php`, `app/Support/Lane.php`); the Rust and Go
renderers must emit the same HTML. `tests/Feature/LaneParityTest.php` fetches every page from all three lanes and
compares them after normalization (below), so a drift fails the test.

## Switchable pages (GET only)

| Path (under the prefix) | Data | Notes |
|---|---|---|
| `/shop` | `products`, 12 per page, `ORDER BY name` | query `tag`, `q`, `page` (see Query) |
| `/shop/{slug}` | one product by `slug`; unknown slug = 404 | |
| `/cart` | session `cart` (map product id -> qty), products `ORDER BY id` | |

The Rust and Go lanes also answer the unprefixed `/shop`, `/shop/{slug}` and `/cart` when they are the visitor's fallback lane
(`P` is then empty, and Shop is the current header link). The footer pills exist only on these pages.
POSTs (`/cart/add`, `/cart/clear`, `/checkout`, `/logout`) are **never** prefixed: forms post to the plain PHP routes and PHP
`back()`-redirects to the Referer, which is the lane-prefixed page, so the visitor stays in the lane. PHP does not flash a
status message when the Referer contains `/lane/` (lanes cannot consume a flash), the nav shows `Cart (n)` instead.

## Data (read through `laneshift:models`)
`Product {id, name, slug, description, price: "12.50" (always 2 decimals), stock, featured, tags: JSON array of strings,
released_at}`. Rust uses `printf('%.2f', price)` in SQL (see `COLS` in `main.rs`). `User {id, email}` for the header.
Session (shared, cookie/Redis/DB per ARCHITECTURE §3): `user_id` -> `users.email`; `cart` = PHP array `{product_id: qty}`
(may decode as a list when ids are sequential: handle both); `_token` = CSRF token.

### Query (shop index)
- `tag`: `tags LIKE '%"<tag>"%'` (no LIKE-escaping, exactly as PHP).
- `q`: `(name LIKE ?1 ESCAPE '\' OR description LIKE ?1 ESCAPE '\')`, `?1 = '%' + q with \ % _ backslash-escaped + '%'`.
- both are applied with AND. `page` (1-based, invalid/<1 = 1), `per_page = 12`, `last_page = max(1, ceil(total/12))`.
- A requested page past `last_page` renders the empty grid (Laravel does the same), no redirect.
- Canonical query string for any generated link: parameters in the fixed order `tag`, `q`, `page`; empty values dropped;
  `page=1` dropped; values `urlencode`d (space = `+`, `application/x-www-form-urlencoded`); `?` only if non-empty.
  `lane_url(path) = prefix + path`, `prefix = "/lane/<lane>"` (this lane's name).

### No session yet
A visitor with no session cannot get a valid CSRF token from a lane that only reads sessions. If `Session::load` says
`!exists` (and the query has no `booted=1`), answer `302 Location: /lane/boot?next=<urlencoded request path+query>`.
PHP creates the session and redirects back with `booted=1` appended. With `booted=1` and still no session (cookies off)
render with an empty token. (`/lane/boot` is a plain PHP route.)

## Response headers (every lane, all three pages)
- `Server-Timing: render;dur=<ms, 2 decimals>`: from request entry to the body being ready (DB + render), not network.
- `Cache-Control: no-store`. No ETag, no response caching of any kind (timings must be honest).
- `X-Served-By: <lane>`, `Content-Type: text/html; charset=UTF-8`.

## Escaping
Every dynamic text/attribute value is escaped like Blade `{{ }}`: `& -> &amp;`, `< -> &lt;`, `> -> &gt;`, `" -> &quot;`,
`' -> &#039;`. (The test also folds `&#39;`/`&#x27;`, but emit `&#039;`.)

## Document (layout.blade.php)
Whitespace between tags is not significant (the test collapses it); everything else is. `L` = this lane's name,
`P` = `/lane/L`, `T` = CSRF token (session `_token`, `""` if none), `N` = sum of cart quantities.

```html
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="csrf-token" content="T">
<meta name="color-scheme" content="dark light">
<title>{title} · laneshift</title>
<script>document.documentElement.classList.add('js');try{var t=localStorage.getItem('vitepress-theme-appearance');if(t==='light'||t==='dark')document.documentElement.dataset.theme=t}catch(e){}</script>
<link rel="stylesheet" href="/demo/demo.css">
</head>
<body>
<a class="skip" href="#main">Skip to content</a>
<header class="topbar"><div class="topbar-in">
  <a class="brand" href="/demo/home" aria-label="laneshift demo home"><svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 3h6l4 6h4M2 9h6M2 15h6l4-6"/></svg>laneshift<b>/demo</b></a>
  <nav class="navbar" aria-label="Main"> LINKS </nav>
  <span class="spacer"></span>
  AUTH
  <button class="iconbtn" id="theme" type="button" aria-label="Toggle light or dark theme" title="Toggle theme (t)"><span aria-hidden="true">◐</span></button>
</div>
<nav class="mnav" aria-label="Main (compact)"> LINKS </nav></header>
<main id="main">
CONTENT
</main>
FOOTER
<script src="/demo/demo.js"></script>
</body></html>
```

Copy the exact bytes from the Blade file for the parts above. Pieces:

- **LINKS** (rendered twice, identical): for each `[href, label]` an `<a href="{href}">{label}</a>`, with ` aria-current="page"`
  added when the current request path (this is the full path incl. prefix, no leading slash, no query) *starts with*
  `trim(href, '/')` and `trim(href,'/') != ''`. List, in order:
  `P/shop` "Shop", `P/cart` "Cart" (label `Cart (N)` when N > 0), `/demo/routes` Route map, `/demo/search` Search,
  `/demo/export` Export, `/demo/session` Session, `/demo/cache` Cache, `/demo/queue` Queues, `/demo/models` Models,
  `/demo/shadow` Shadow, `/demo/ops` Ops, `/demo/edge` Edge, `/demo/bench` Bench, `/demo/doctor` Doctor, `/site/` Site,
  `/docs/` Docs. Only Shop and Cart carry the prefix. (Blade emits them as `<a href="..." aria-current="page" >`; spacing
  inside the tag is normalized.)
- **AUTH**: logged in: `<span class="who-am-i">{email}</span><form method="post" action="/logout"><input type="hidden" name="_token" value="T"> <button class="logout" type="submit">log out</button></form>`;
  guest: `<a class="logout" href="/login">log in</a>`. (`@csrf` = `<input type="hidden" name="_token" value="T" autocomplete="off">`; copy that.)
- **Flash**: lanes render none. (PHP prints `<div class="flash" role="status">…</div>` at the top of main when the session has `status`; never present in the test.)
- **FOOTER** (the same markup on all three pages in all lanes; the timing numbers are filled in by `demo.js`):
  see `layout.blade.php`, the `<footer class="statusbar">` block with `$sw` = canonical path+query of this page
  without prefix: pills `<a class="pill {l}" data-lane="{l}" href="/lane/{l}{sw}">{l}</a>` for php, rust, go, the current
  one with `aria-current="true"`; `#sb-lane` badge `<span class="badge L" id="sb-lane">L</span>`; the compare panel
  `<div class="cmp" id="cmp" hidden data-path="{sw}">…`.

## Page bodies (`CONTENT`)

### `/shop` (title `Shop`)
```html
<h1>Shop <span class="badge L">L</span></h1>
<p class="lead">Rendered by {Laravel|Rust|Go}. Add things to the cart, then see the same cart from the Rust and Go lanes on the <a href="/demo/session">session page</a>.</p>
IF tag or q:  <p class="mut">Showing IF q: “{q}” ; IF tag: tagged {tag} · <a href="P/shop">clear</a></p>
<form method="get" action="P/shop" class="row" role="search">IF tag: <input type="hidden" name="tag" value="{tag}"><input name="q" value="{q}" placeholder="Search products" aria-label="Search products"><button class="alt">Search</button></form>
<div class="grid">
 per product:
 <div class="card"><a href="P/shop/{slug}"><strong>{name}</strong></a><br>
 <span class="mut">${price} · {stock} in stock</span><br>
 per tag: <a class="badge" href="P/shop{?tag=<urlencode tag>}">{tag}</a>(space after)
 <form method="post" action="/cart/add" class="row"><input type="hidden" name="_token" value="T" autocomplete="off"><input type="hidden" name="product_id" value="{id}"><button>Add to cart</button></form></div>
</div>
IF last_page > 1:
<nav class="pager row" aria-label="Pages">IF page>1: <a class="btn alt" href="P/shop{canonical(tag,q,page-1)}">‹ prev</a><span class="mut">page {page} of {last_page}</span>IF page<last_page: <a class="btn alt" href="P/shop{canonical(tag,q,page+1)}">next ›</a></nav>
```
(The `Showing` line: exact text is in `shop/index.blade.php`; the spaces around `@if` are collapsed by normalization.)

### `/shop/{slug}` (title = product name)
```html
<h1>{name}</h1><p class="lead">{description}</p>
<p>${price} · released {released_at as "Jan 5, 2026"}</p>
<form method="post" action="/cart/add"><input type="hidden" name="_token" value="T" autocomplete="off"><input type="hidden" name="product_id" value="{id}"><button>Add to cart</button></form>
<p><a href="P/shop">‹ back to the shop</a></p>
```
Date format = Carbon `toFormattedDateString()` = `%b %-d, %Y` (English short month, no zero pad), UTC.
404 for an unknown slug: any 404 body (not compared).

### `/cart` (title `Cart`)
```html
<h1>Cart <span class="badge L">L</span></h1>
per line: <div class="card">{qty} × {name} — ${price}</div>
empty:    <p class="mut">Empty. <a href="P/shop">Go shopping.</a></p>
non-empty, after the lines:
<div class="row"><a class="btn" href="P/checkout">Check out</a>
<form method="post" action="/cart/clear"><input type="hidden" name="_token" value="T" autocomplete="off"><button class="alt">Clear</button></form></div>
```
Products in the cart that no longer exist are skipped (same as `whereIn`).

### `/checkout` (title `Checkout`) and `/order/{id}` (title `Order`)

Markup: `shop/checkout.blade.php` and `shop/order.blade.php`. Money is added in integer cents. The order page is only a
shell: `public/demo/checkout.js` polls `/lane/php/orders/{id}/timeline`. `POST /checkout` is always PHP; it reads the
lane from the Referer, pushes `fulfil_order` to that lane's queue and redirects to that lane's order page.

## What the parity test normalizes
Whitespace runs -> one space, no space between `>` and `<` or before `>`; CSRF values (`name="csrf-token" content`,
`name="_token" value`) -> `X`; `/lane/(php|rust|go)/` -> `/lane/L/`; `class="badge (php|rust|go)"`, `class="pill (php|rust|go)"`
current-state (`aria-current="true"`), `Rendered by (Laravel|Rust|Go)` and the `>(php|rust|go)</span>` lane badges -> `L`.
Nothing else is normalized: same data, same markup.

## Footer JS (PHP owner, `public/demo/demo.js`)
Static file served by PHP. Reads the `Server-Timing` of the navigation, stores `{ttfb, render}` per lane in
`localStorage['ls-timings']` (last 5 each), prints them; **Compare** fetches this page `cache:'no-store'` 3 warm-up + 20
timed times per lane (sequential, round-robin), reports p50/p95 ttfb and server `render`, labeled "dev machine, includes proxy hop".
