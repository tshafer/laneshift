# 25. Crypt and Hash

**Crypt.** Lanes read and write Laravel's encrypted payloads: base64 JSON `{iv, value, mac}`, AES-256-CBC (or the cipher in `app.cipher`, including AES-GCM), keyed by `APP_KEY`. `encrypt` serializes the value the way PHP does, so PHP's `Crypt::decrypt` reads it. `encryptString` skips serialization. `APP_PREVIOUS_KEYS` are tried when decrypting.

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

Try it on the demo's [Crypt and Hash](/demo/crypt) page: encrypt in Go, decrypt in PHP, and the reverse.
Rust and Go lanes implement `Illuminate\Encryption\Encrypter` byte for byte (AES-256-CBC with an HMAC-SHA256 mac, or AES-256-GCM; payload is base64 of `{iv,value,mac,tag}`) and `Hash::check` for bcrypt (`$2y$`, `$2a$`, `$2b$`) and argon2id.

<ClientOnly><CryptHash/></ClientOnly>

```rust
let token = Crypt::encrypt("secret")?;      // serialize() then encrypt, like Crypt::encrypt
let plain = Crypt::decrypt(&token)?;        // tries APP_KEY then APP_PREVIOUS_KEYS
let ok = Hash::check("password", &hashed)?; // bcrypt or argon2id
let stale = Hash::needs_rehash(&hashed);    // cost differs from HASH_COST (default 12)
```

`Hash::make` produces a `$2y$` bcrypt hash at `HASH_COST`. Bcrypt and argon2id are intentionally expensive, so the widget parses hashes rather than computing them.
