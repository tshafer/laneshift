# 25. Crypt and Hash

Rust and Go lanes implement `Illuminate\Encryption\Encrypter` byte for byte (AES-256-CBC with an HMAC-SHA256 mac, or AES-256-GCM; payload is base64 of `{iv,value,mac,tag}`) and `Hash::check` for bcrypt (`$2y$`, `$2a$`, `$2b$`) and argon2id.

<ClientOnly><CryptHash/></ClientOnly>

```rust
let token = Crypt::encrypt("secret")?;      // serialize() then encrypt, like Crypt::encrypt
let plain = Crypt::decrypt(&token)?;        // tries APP_KEY then APP_PREVIOUS_KEYS
let ok = Hash::check("password", &hashed)?; // bcrypt or argon2id
let stale = Hash::needs_rehash(&hashed);    // cost differs from HASH_COST (default 12)
```

`Hash::make` produces a `$2y$` bcrypt hash at `HASH_COST`. Bcrypt and argon2id are intentionally expensive, so the widget parses hashes rather than computing them.
