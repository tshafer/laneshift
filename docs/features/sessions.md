# 3. Shared sessions, auth, CSRF

<ClientOnly><SessionCookieLab/></ClientOnly>

Lanes read the Laravel session directly, so there is no second login.

- **Cookie**: Laravel's encrypted cookie (AES-256-CBC or GCM, per `APP_KEY`). The `base64:` prefix is handled and `APP_PREVIOUS_KEYS` are tried. The decrypted value is the `session_id`, including the HMAC cookie-value prefix used by Laravel 11/12 `EncryptCookies`.
- **Stores**: `redis` and `database` (the `sessions` table).
- **Payload**: PHP `serialize` (the default). `login_web_<hash>` holds the user id, `_token` the CSRF token.
- **CSRF**: `X-CSRF-TOKEN` or `X-XSRF-TOKEN` header, or a `_token` form field, compared to the session's `_token`.

Lanes need the same `APP_KEY` (and `APP_PREVIOUS_KEYS`) and the same session connection settings as Laravel.

::: code-group
```php [PHP]
// Nothing to do in PHP: this is the reference implementation.
$request->session()->get('_token');
```
```rust [Rust]
use axum::{extract::State, http::{HeaderMap, StatusCode}, response::{IntoResponse, Response}, Json};
use laneshift::{verify_csrf, Laneshift, Session};
use serde_json::json;

async fn update(State(ls): State<Laneshift>, headers: HeaderMap) -> Response {
    let session = match Session::load(&ls, &headers).await {   // id, user_id: Option<i64>, csrf_token, get(key)
        Ok(s) => s,
        Err(e) => return (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()).into_response(),
    };
    // second argument: the `_token` form field, when the body carries one
    if !verify_csrf(&ls, &headers, None, &session) {
        return StatusCode::from_u16(419).unwrap().into_response();
    }
    Json(json!({ "user_id": session.user_id })).into_response()   // None for a guest
}
```
```go [Go]
import (
	"net/http"

	laneshift "github.com/tshafer/laneshift/go"
)

// sessions, _ := laneshift.NewSessionManager(cfg, rdb, nil)   // once, in main
// http.ListenAndServe(addr, sessions.Middleware(mux))          // loads the session into the context
func update(sessions *laneshift.SessionManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := laneshift.FromContext(r.Context()) // nil for a guest; ID, UserID, CSRFToken, Get(key)
		if s == nil || !sessions.VerifyCSRF(r, s) {
			http.Error(w, "CSRF token mismatch", 419)
			return
		}
		w.Write([]byte("user " + s.UserID))
	}
}
```
:::

See [Compatibility](/compatibility) for formats that are not supported.
