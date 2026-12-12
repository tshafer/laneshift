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
use laneshift::{Session, verify_csrf};

let session = Session::load(&request).await?;   // id, user_id: Option, csrf_token, get(key)
if !verify_csrf(&request, &session) {
    return StatusCode::from_u16(419).unwrap().into_response();
}
let uid = session.user_id;                       // Option<i64>
```
```go [Go]
session, err := laneshift.LoadSession(r)         // ID, UserID, CSRFToken, Get(key)
if err != nil { /* no or invalid session */ }
if !laneshift.VerifyCSRF(r, session) {
    http.Error(w, "CSRF token mismatch", 419)
    return
}
```
:::

See [Compatibility](/compatibility) for formats that are not supported.
