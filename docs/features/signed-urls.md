# 24. Signed URLs

A lane can sign and verify the same links Laravel does. The signature is the lowercase hex HMAC-SHA256 of the full URL (with `expires` when the link is temporary, and without the `signature` parameter), keyed by `APP_KEY`. Laravel signs with the key string exactly as configured, so a `base64:` prefix is **not** decoded here (unlike Crypt). A link made in one lane verifies in the other. `APP_PREVIOUS_KEYS` are accepted when verifying, so a key rotation does not break links already handed out.

<ClientOnly><SignedUrls/></ClientOnly>

::: code-group
```php [PHP]
$url = URL::temporarySignedRoute('download', now()->addMinutes(10), ['id' => 7]);
// route middleware: ->middleware('signed')
```
```rust [Rust]
let signed = laneshift::Signed::from_config(&cfg)?;
let url = signed.make("https://shop.test/lane/go/signed/dl/7", Some(expires_at));
signed.verify(&request_url, &[])?; // Err(Invalid) or Err(Expired)
```
```go [Go]
signed, _ := laneshift.NewSignedFromConfig(cfg)
u := signed.Make("https://shop.test/lane/go/signed/dl/7", time.Now().Add(10*time.Minute))
err := signed.VerifyRequest(r, nil) // laneshift.ErrInvalidSignature or ErrExpired
mux.Handle("GET /dl/{id}", signed.Middleware()(handler)) // 403 {"message":"Invalid signature."}
```
:::

Use `MakeRelative` / `make_relative` for links signed without the host (Laravel's `absolute: false`). Pass query keys to `ignore` when a client may add its own (Laravel's `hasValidSignatureWhileIgnoring`).

Try it on the demo's <a href="/demo/signed" target="_self">Signed URLs</a> page.

The relative variant signs only path and query. Verification fails as `Invalid` (no key matches) or `Expired` (`expires` is in the past).
