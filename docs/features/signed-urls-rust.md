# 24. Signed URLs (Rust)

Link signing exactly as Laravel does it: `signature = hex(hmac_sha256(url, APP_KEY))`, computed over the full URL with the query sorted by key (that is what `signedRoute` does with `ksort`) and `expires` included for temporary links. A URL signed in PHP verifies in Rust, and the reverse, byte for byte.

Two details worth knowing:

- The key is the **raw `APP_KEY` string**, `base64:` prefix included. Laravel hands that string to `hash_hmac` without decoding it, so the lanes do the same.
- Verifying tries `APP_KEY` first, then every key in `APP_PREVIOUS_KEYS`. Signing always uses the current key.

::: code-group
```php [PHP]
$url = URL::temporarySignedRoute('files.download', now()->addMinutes(10), ['id' => 42]);

Route::get('/files/{id}', fn ($id) => /* ... */)->name('files.download')->middleware('signed');
```
```rust [Rust]
let signed = ls.signed(); // Signed::new(APP_KEY, APP_PREVIOUS_KEYS)

// sign: absolute URL (query is sorted for you); expires = unix seconds
let url = signed.make("https://app.test/files/42?name=a%20b", Some(now + 600));

// verify the URL the request arrived on; `ignore` = query keys left out of the check (like hasValidSignature)
match signed.verify(&request_url, &["utm_source"]) {
    Ok(()) => { /* serve it */ }
    Err(SignedError::Expired) => { /* 403 */ }
    Err(SignedError::Invalid) => { /* 403 */ }
}
// relative links (route(..., absolute: false)): make_relative("/files/42", ..) and verify_relative(..)
```
```go [Go]
signed, _ := laneshift.NewSignedFromConfig(cfg)
url := signed.Make("https://app.test/files/42?name=a%20b", expiresAt) // time.Time, zero = no expiry
err := signed.Verify(laneshift.RequestURL(r), []string{"utm_source"}) // a SignedError (invalid or expired), nil if fine
```
:::

Build `request_url` from what the visitor used: `X-Forwarded-Proto` and `X-Forwarded-Host` (the proxy sets them) plus the path and raw query string. A signature over `http://` does not verify against `https://`, same as in Laravel.

Both failures should answer `403`, which is what Laravel's `signed` middleware does. Distinguish them only if you want to tell the user their link expired.

**Demo:** <a href="/demo/signed-rust" target="_self">/demo/signed-rust</a> signs in one lane, verifies in the other, and tampers with the link.
