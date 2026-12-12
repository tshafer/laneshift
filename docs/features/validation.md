# 26. Validation

<ClientOnly><ValidationPlayground/></ClientOnly>

Lanes validate request bodies with the same rules and English messages as Laravel 11, and answer failures with the same `422` body: `{"message": "...", "errors": {"field": ["..."]}}`.

```rust
let v = Validator::make(&input, [("email", "required|email"), ("plan", "required|in:free,pro")]);
```

```go
v := laneshift.ValidatorMake(input, map[string]string{"email": "required|email"})
```

```php
$request->validate(['email' => 'required|email']);
```
