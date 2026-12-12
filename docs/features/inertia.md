# 29. Inertia protocol

<ClientOnly><InertiaProtocol/></ClientOnly>

A Rust or Go lane can serve [Inertia](https://inertiajs.com) pages next to Laravel. It implements the server side of the protocol the way `inertiajs/inertia-laravel` **3.8** (the version in `demo/composer.lock`) does: `Middleware::handle`, `PropsResolver`, `Response::toResponse`. Where 3.8 differs from v1/v2, the installed source wins and the old behaviour is a switch. The lane reads the same Laravel session as PHP, so `errors`, `flash` and `clear history` set by PHP show up in a lane page and the reverse.

## Protocol

| Header or status | Rule |
|---|---|
| `X-Inertia` | Any non-empty value makes it an Inertia request. The response is `200`, `application/json`, `X-Inertia: true`, body = page JSON. Without it you get the HTML shell. |
| `Vary: X-Inertia` | On every response that goes through `finish`, appended to an existing `Vary`. |
| `X-Inertia-Version` | Compared on **GET** only. A mismatch gives `409` + `X-Inertia-Location: <full url>` + `X-Inertia-Version: <current>`, empty body, and the flash data is kept. POST/PUT/PATCH/DELETE with a stale version go through. |
| `409` + `X-Inertia-Location` | Also what `Inertia::location(url)` returns for an Inertia request (external redirect). Without `X-Inertia` it is a plain `302`. |
| `302` | For `PUT`, `PATCH`, `DELETE` (and `QUERY`) an Inertia request gets `303`, so the browser follows with GET. |
| Redirect with `#fragment` | `409` + `X-Inertia-Redirect: <url>`, unless `Purpose: prefetch`. |
| Empty `200` | Becomes a `302` back to `Referer` (or `/`). |
| `X-Inertia-Partial-Component`, `-Data`, `-Except` | Partial reload, only when the component equals the one being rendered. Lists are split on `,`; empty and `0` entries are dropped. |
| `X-Inertia-Reset` | Merge props listed here lose their merge metadata. |
| `X-Inertia-Except-Once-Props` | Keys of once props the client already has. |
| `X-Inertia-Error-Bag` | Wraps the `default` error bag as `{<name>: {...}}`. |

The page object has this key order: `component, props, url, version`, then the non-empty ones of `sharedProps, mergeProps, prependProps, deepMergeProps, matchPropsOn, deferredProps, rescuedProps, scrollProps, onceProps, liveProps`, then `clearHistory, encryptHistory, flash, preserveFragment`. `url` is path plus query as sent, with the query sorted by key, and a trailing slash before the `?` is kept.

## Props

| Kind | Rust | Go | First load | Partial reload |
|---|---|---|---|---|
| value | `Prop::value(json)` | `InertiaValue(v)` | sent | sent when matched by `only`/`except` |
| lazy | `Prop::lazy(f)` | `InertiaLazy(f)` | closure runs, sent | same |
| optional | `Prop::optional(f)` | `InertiaOptional(f)` | never sent | only when asked for |
| defer | `Prop::defer(f, group)` | `InertiaDefer(f, group)` | not sent, listed in `deferredProps[group]` (group `default`) | only when asked for |
| always | `Prop::always(v)` | `InertiaAlways(v)` | sent | survives filtering |
| once | `Prop::once(f)` | `InertiaOnce(f)` | sent, listed in `onceProps` | skipped when its key is in `X-Inertia-Except-Once-Props` |
| merge | `Prop::merge(v)` | `InertiaMerge(v)` | sent, listed in `mergeProps`, `prependProps`, `deepMergeProps` and `matchPropsOn` | metadata only for props kept by the filter and not in `X-Inertia-Reset` |
| object | `Prop::object([(k, Prop)])` | `InertiaObject(...)` | nested | nested paths (`stats.b`) |

Merge props take `.deep_merge()`, `.prepend()`, `.append(path, match_on)`, `.match_on(k)` in Rust, and `.DeepMerge() .Prepend() .Append() .MatchOn() .Merge()` in Go. `defer`, `optional` and `lazy` can be combined with `.merge()`, and a once prop can be given its own key (`.As(key)` in Go). Dotted keys (`a.b`) are unpacked into nested objects before resolution.

Partial filtering: a path is kept when it equals or descends from an `only` path, or is an ancestor of one (`a` leads to `a.b`), and dropped when it equals or descends from an `except` path. `always` props and children of an already resolved closure bypass the filter. Page props win over shared props with the same key; shared props always include the `errors` always-prop.

## Version

The page `version` and the `X-Inertia-Version` comparison use one string:

- Default: `xxh128` of `public/build/manifest.json` (32 hex characters), else of `public/mix-manifest.json`, else none (an empty string, compared against the header as `""`). If `app.asset_url` is set it is `xxh128(asset_url)`. This is inertia-laravel 3.8.
- `VersionAlgo::Md5` gives the v1/v2 default. An explicit `version` string or hook in `InertiaConfig` overrides both.
- Both lanes read the manifest from `InertiaConfig.public_dir`.

## HTML shell

3.8 renders `<script data-page="app" type="application/json">PAGE</script><div id="app"></div>`, with `JSON_HEX_TAG` so `<` and `>` become `<` and `>`. `PageMode::Attribute` switches to the v1/v2 `<div id="app" data-page="HTML-ESCAPED PAGE"></div>`. The root id (`root_id`, default `app`) is configurable, and `root_view(page_json_html_safe, &Page)` replaces the whole document. All JSON follows PHP's `json_encode`: `/` becomes `\/` and non-ASCII becomes `\uXXXX` with surrogate pairs.

## Session, flash and errors

`SessionState::read` loads the Laravel session through the lane's existing session API, takes `errors`, `_old_input`, `inertia.flash_data`, `inertia.clear_history` and `inertia.preserve_fragment`, ages Laravel's flash data, and writes the payload back when something changed.

- `errors` is a PHP `ViewErrorBag`. The shared prop is `{}` when absent. The `default` bag becomes `field: first message` (arrays with `with_all_errors`). With `X-Inertia-Error-Bag: createUser` and a `default` bag it is `{createUser: {...}}`. With only named bags it is a `{bag: {...}}` map of all of them.
- `flash` and `clearHistory` are pulled from the session when a page is rendered. Redirects, location responses and a version-mismatch `409` put them back, so the next page still shows them.
- `SessionState::flash` writes `errors`, `_old_input` and `inertia.flash_data` and lists them in `_flash.new`. **Writes need the Redis session driver.** With the database driver reads work and writes return an error.
- The payload is rewritten with the same single or double serialization it was read with. Objects other than `errors` are not round-tripped (visibility prefixes are stripped on read).

## Examples

::: code-group
```rust [Rust]
use laneshift::inertia::{Inertia, InertiaConfig, InertiaRequest, Prop, Props};
use serde_json::json;

let inertia = Inertia::new(InertiaConfig::default()); // version = xxh128 of public/build/manifest.json

async fn users(inertia: &Inertia, req: &InertiaRequest) -> laneshift::inertia::InertiaResponse {
    let props = Props::new()
        .set("users", Prop::lazy(|| json!([{ "id": 1, "name": "Ann" }])))
        .set("stats", Prop::optional(|| json!({ "total": 1 })))
        .set("revenue", Prop::defer(|| json!(1200), "slow"))
        .set("feed", Prop::merge(json!([1, 2, 3])))
        .set("notice", Prop::always(json!("hi")));

    inertia.render(req, "Users/Index", props)
}

// middleware tail (Middleware::handle): Vary, 409 on a stale GET, 302 -> 303, fragment redirects
let resp = inertia.finish(&req, resp);
let away = inertia.location("https://example.com/away", &req); // 409 + X-Inertia-Location for Inertia requests
```
```go [Go]
in := laneshift.NewInertia(laneshift.InertiaConfig{
	// Version: "" means xxh128 of public/build/manifest.json; set VersionAlgo to Md5 for the v1/v2 default.
})

func users(req *laneshift.InertiaRequest) *laneshift.InertiaResponse {
	props := laneshift.NewInertiaProps().
		Set("users", laneshift.InertiaLazy(func() any { return []map[string]any{{"id": 1, "name": "Ann"}} })).
		Set("stats", laneshift.InertiaOptional(func() any { return map[string]any{"total": 1} })).
		Set("revenue", laneshift.InertiaDefer(func() any { return 1200 }, "slow")).
		Set("feed", laneshift.InertiaMerge([]int{1, 2, 3})).
		Set("notice", laneshift.InertiaAlways("hi"))

	return in.Finish(req, in.Render(req, "Users/Index", props))
}
```
:::

These are the names from ARCHITECTURE.md section 29 and may differ in small signature details until the lanes land; the behaviour does not.

## Not implemented

Scroll props, live props, `rescue`, `preserveBigIntegers`, SSR, devtools, and the previous-url store (`store_previous_url`). Session writes work only with the Redis driver.

## Tests

`scripts/inertia-fixtures.php` boots the real `inertiajs/inertia-laravel` from `demo/vendor`, runs the cases in `scripts/inertia-fixtures/cases.json`, and writes request plus real response (status, headers, body) to `tests/Fixtures/inertia/*.json`. Rust and Go load the same files and compare JSON (key-order-insensitive), headers, and for HTML the shell with the page JSON parsed back out. The widget above runs a JS port of the same rules, checked against all of those fixtures with `node docs/.vitepress/theme/widgets/kit/inertiaEngine.check.mjs`.

::: tip
The generator runs all cases in one app, and `Inertia::share()` accumulates, so the `once-*` fixtures also contain the `auth` and `app` shared props of an earlier case without recording them in their `shared` field. Re-generate with `php scripts/inertia-fixtures.php`.
:::

## Demo

The same Vue page is served three ways, and a banner names the lane:

- `/demo/inertia/php`: Laravel with inertia-laravel
- `/demo/inertia/rust`: the Rust lane (`/lane/inertia/rust/*`)
- `/demo/inertia/go`: the Go lane (`/lane/inertia/go/*`)

Related: [Sessions, auth, CSRF](/features/sessions), [Sanctum token auth](/features/sanctum), [Rust API](/reference/rust), [Go API](/reference/go).
