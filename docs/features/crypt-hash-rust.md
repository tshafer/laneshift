# 25. Crypt and Hash (Rust)

`Crypt` is `Illuminate\Encryption\Encrypter`: AES-256-CBC with an HMAC-SHA256 mac, or AES-256-GCM, JSON `{iv, value, mac, tag}` base64-encoded. `APP_PREVIOUS_KEYS` still decrypt. `Hash` checks bcrypt (`$2y$`, `$2a$`, `$2b$`) and argon2id hashes and makes bcrypt ones.

`encrypt` / `decrypt` PHP-serialize the value, like `Crypt::encrypt()`, so PHP gets its string, int or array back. `encrypt_string` / `decrypt_string` carry raw text (`Crypt::encryptString()`); use those when only text crosses the lane boundary.

::: code-group
```php [PHP]
$payload = Crypt::encryptString('secret');       // or Crypt::encrypt(['id' => 7])
$hash    = Hash::make($password);                 // $2y$12$...
Hash::check($password, $hash);
Hash::needsRehash($hash);
```
```rust [Rust]
let crypt = ls.crypt();
let payload = crypt.encrypt_string("secret")?;           // PHP: Crypt::decryptString($payload)
let text = crypt.decrypt_string(&payload_from_php)?;
let v = crypt.decrypt(&payload_from_php_encrypt)?;       // laneshift::Value, e.g. an array

// encrypted cookies (what EncryptCookies sends): name-bound HMAC prefix
let cookie = ls.encrypter().encrypt_cookie("lane_note", "hello")?;
let plain = ls.encrypter().decrypt_cookie("lane_note", &raw_cookie_value); // None if forged

use laneshift::Hash;
let hash = Hash::make("pw")?;                  // bcrypt, cost from HASH_COST (default 12), $2y$ prefix
Hash::check("pw", &hash_from_php);             // bcrypt or argon2id; never panics, bad input is false
Hash::needs_rehash(&hash);                     // not bcrypt at HASH_COST: true
```
```go [Go]
crypt, _ := laneshift.NewCryptFromConfig(cfg)
payload, _ := crypt.EncryptString("secret")
text, _ := crypt.DecryptString(payloadFromPHP)
hash := laneshift.NewHash()
h, _ := hash.Make("pw")
ok := hash.Check("pw", hashFromPHP)
```
:::

Cost matters: bcrypt at cost 12 takes a couple of hundred milliseconds. Run it on a blocking thread (`tokio::task::spawn_blocking`) so it does not stall your executor. Laravel's own env name for the cost is `BCRYPT_ROUNDS`; `Hash::make` reads `HASH_COST`, and `Hash::make_with_cost` takes it directly.

The demo's open encrypt/decrypt endpoints use a key *derived* from `APP_KEY` (HMAC-SHA256 with a fixed label), never `APP_KEY` itself: an open endpoint on the real key would let anyone read or forge your encrypted cookies.

If you verify a hash that came from a client rather than your database, cap the work factor first (a cost-31 bcrypt hash takes hours).

**Demo:** <a href="/demo/crypt-rust" target="_self">/demo/crypt-rust</a>: payloads, an encrypted cookie set in one lane and read in the other, and hashes checked across lanes.
