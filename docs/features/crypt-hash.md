# 25. Crypt and Hash

**Crypt.** Lanes read and write Laravel's encrypted payloads: base64 JSON `{iv, value, mac}`, AES-256-CBC (or the cipher in `app.cipher`, including AES-GCM), keyed by `APP_KEY`. `encrypt` serializes the value the way PHP does, so PHP's `Crypt::decrypt` reads it. `encryptString` skips serialization. `APP_PREVIOUS_KEYS` are tried when decrypting.

<ClientOnly><CryptHash/></ClientOnly>

**Hash.** bcrypt (`$2y$`), and argon2 for hashes your app already holds. `check` accepts what `Hash::make` produced. `needs_rehash` is true when the cost differs from `HASH_COST` (default 12).

::: code-group
```php [PHP]
$p = Crypt::encryptString('secret');   // readable by Rust and Go
$h = Hash::make('password');           // verifiable by Rust and Go
```
```rust [Rust]
let crypt = laneshift::Crypt::from_config(&cfg)?;
let p = crypt.encrypt_string("secret")?;
let v = crypt.decrypt_string(&p)?;
let hash = laneshift::Hash::new();
let h = hash.make("password")?;
let ok = hash.check("password", &h);
```
```go [Go]
crypt, _ := laneshift.NewCryptFromConfig(cfg)
p, _ := crypt.EncryptString("secret")
v, err := crypt.DecryptString(p) // error on a bad MAC or payload
hash := laneshift.NewHash()
h, _ := hash.Make("password")
ok := hash.Check("password", h)
```
:::

The demo's public endpoints encrypt with a key derived from `APP_KEY` (HMAC-SHA256 with a fixed label), never with `APP_KEY` itself: an open encrypt/decrypt endpoint on the real key would let anyone read or forge your encrypted cookies. Do the same if you expose one.

Try it on the demo's <a href="/demo/crypt" target="_self">Crypt and Hash</a> page: encrypt in Go, decrypt in PHP, and the reverse.

The widget parses hashes rather than computing them: bcrypt and argon2id are intentionally expensive.
