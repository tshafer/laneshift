# 18. Feature flags and maintenance mode

<ClientOnly><FlagsMaintenance/></ClientOnly>

Two pieces of state that Laravel owns and every lane honours.

## Maintenance mode

`php artisan down` already decides when the app is down. Lanes read the same state, so a Rust or Go route is down exactly when PHP is.

| Source | Where |
|---|---|
| File driver | `storage/framework/down` (JSON written by `php artisan down`). |
| Cache driver | key `<cache_prefix>illuminate:foundation:down`, PHP-serialized (`APP_MAINTENANCE_DRIVER=cache`). |

Lanes answer the way `PreventRequestsDuringMaintenance` does:

1. `except` paths (and any you configure) pass. They are matched against the canonical path only, `*` matches anything.
2. `/<secret>` sets the `laravel_maintenance` cookie (12 hours) and redirects to `/`; a valid cookie passes.
3. Otherwise: `redirect`, the pre-rendered `template`, or `503` with `Retry-After` and `Refresh` from `--retry` and `--refresh`.
4. An unreadable payload **fails closed** (503). The Rust `decide` and the scaffolded lanes always let `/__laneshift/health` through, with `"maintenance": true|false`; the Go middleware does not, so add `/__laneshift/*` to `Except` or mount `MountHealth` outside it, or the proxy and `laneshift:doctor` will see a down lane.

::: code-group
```php [PHP]
// Unchanged. The reference implementation of the rules is Laneshift\Maintenance::decide().
//   php artisan down --retry=60 --refresh=15 --secret=letmein
//   php artisan up
```
```rust [Rust]
use axum::{middleware, routing::get, Router};
use laneshift::Laneshift;

// Down only for the routes it wraps; leave health, status pages and your lab outside.
fn guarded(ls: Laneshift) -> Router {
    Router::new()
        .route("/search", get(|| async { "results" }))
        .layer(middleware::from_fn_with_state(ls, laneshift::axum_support::maintenance_layer))
}
```
```go [Go]
import (
	"net/http"

	laneshift "github.com/dply-io/laneshift/go"
)

func guarded(cache *laneshift.Cache, mux *http.ServeMux) http.Handler {
	m := &laneshift.Maintenance{
		File:   "/var/www/app/storage/framework/down", // empty disables the file driver
		Cache:  cache,                                  // nil disables the cache driver
		Except: []string{"/status*", "/__laneshift/*"}, // plus whatever the payload's `except` lists
	}
	return m.Middleware(mux)
}
```
:::

Rust config (`config.json`): `"maintenance": {"driver": "file", "file": "/abs/storage/framework/down"}` or `"driver": "cache"`; `LANESHIFT_DOWN_FILE` overrides the file path. The `secret` bypass is **off by default in the Rust crate** (`"bypass": true` turns it on); the Go middleware has it always on. The Rust 503 body is JSON `{"message":"Service Unavailable"}` for `Accept: ...json`. Scaffolded lanes read the down file (`LANESHIFT_DOWN_FILE`) and, with `APP_MAINTENANCE_DRIVER=cache`, the cache key; they have no secret bypass.

## Feature flags

One flag, one cache entry that PHP and the lanes all read and write:

```
<cache_prefix>laneshift:feature:<name>   stored forever, PHP-serialized
['enabled' => bool, 'percentage' => 0..100, 'users' => string[], 'lanes' => string[]]
```

A bare boolean is shorthand for `enabled` at 100%. A missing flag is off. Evaluation, in order:

| Rule | Result |
|---|---|
| not `enabled` | off |
| user id is in `users` | on |
| `lanes` is not empty and the current lane is not in it | off |
| `percentage >= 100` | on |
| `percentage <= 0`, or a guest | off |
| otherwise | on when `crc32("<name>:<user id>") % 100 < percentage` |

The bucket is the same expression in PHP, Go and Rust, so a user lands on the same side in every lane.

```bash
php artisan laneshift:flags set new-checkout 25 --users=1,2 --lanes=rust,go
php artisan laneshift:flags list
php artisan laneshift:flags forget new-checkout
```

`value` is `on`, `off` or a percentage. Flags live in the Laravel cache store named by `laneshift.flags.store` (default store when unset); it **must be Redis** for lanes to see them.

::: code-group
```php [PHP]
use Laneshift\Flags;

$flags = app(Flags::class);
$flags->set('new-checkout', ['percentage' => 25, 'users' => ['1', '2'], 'lanes' => ['rust', 'go']]);

if ($flags->enabled('new-checkout', user: $request->user()?->id)) { /* ... */ }   // lane defaults to 'php'
```
```rust [Rust]
// The scaffolded lane (src/laneshift.rs) reads the cache entry directly: ("" = guest)
let on = laneshift::flag_enabled(&cfg, "new-checkout", "42").unwrap_or(false);
```
```go [Go]
import (
	"net/http"

	laneshift "github.com/dply-io/laneshift/go"
)

func checkout(cache *laneshift.Cache) http.Handler {
	features := laneshift.NewFeatures(cache, "go")
	who := func(r *http.Request) laneshift.Who {
		if s := laneshift.FromContext(r.Context()); s != nil && s.Authenticated() {
			return laneshift.Who{UserID: s.UserID}
		}
		return laneshift.Who{}
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		on := features.Enabled(r.Context(), "new-checkout", who(r)) // errors read as off
		w.Write([]byte(map[bool]string{true: "new", false: "old"}[on]))
	})
	return features.Require("new-checkout", who)(next) // 404 while the flag is off for this caller
}
```
:::

::: warning The `laneshift` Rust crate reads a different store today
`Laneshift::flags()` in the crate reads a Redis **hash** (`<redis.prefix>laneshift:flags`, one JSON value per field). That is not what `laneshift:flags`, `Laneshift\Flags` or the Go package write, so it will not see flags you set from PHP. Until the crate follows the contract above, use the scaffolded `flag_enabled` (copy `src/laneshift.rs` from a [`make:lane`](/features/make-lane) project), or read the entry yourself with `ls.cache()?.get("laneshift:feature:<name>")`.
:::

::: warning Other gotchas
- The cache prefix must match. Lanes read `<redis connection prefix><cache.prefix>laneshift:feature:<name>`; see the prefix note in [rate limiting](/features/rate-limit#at-the-edge-in-the-proxy).
- Guests are only ever on at 100%. Percentage rollouts need a user id.
- `laneshift:flags` keeps an index of names in the cache so it can list them (`laneshift:feature-index`); lanes never read it. Flags written by hand are valid but do not show in `list`.
- Go's `Require` answers `404`, not `403`, so an unreleased route looks like it does not exist.
:::
