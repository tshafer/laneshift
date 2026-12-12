# 24. Signed URLs

Rust and Go lanes validate (and mint) the same signed links as `URL::signedRoute` / `temporarySignedRoute` and the `signed` middleware, using `APP_KEY` and `APP_PREVIOUS_KEYS`.

<ClientOnly><SignedUrls/></ClientOnly>

The signature is the lowercase hex `hmac_sha256(url, APP_KEY)` over the full URL with `expires` included (temporary links) and `signature` removed, query keys in their original order. The `relative` variant signs only path and query. Verification fails as `Invalid` (no key matches) or `Expired` (`expires` is in the past).

::: code-group
```php [PHP]
$url = URL::temporarySignedRoute('unsubscribe', now()->addHour(), ['user' => 42]);
```
```rust [Rust]
let signed = Signed::make("https://app.example.com/unsubscribe/42", Some(expires_at))?;
Signed::verify(&request_url, &[])?; // Err(SignedError::Invalid | Expired)
```
```go [Go]
signed, _ := laneshift.Signed.Make(u, &expiresAt)
err := laneshift.Signed.Verify(requestURL, nil)
```
:::
