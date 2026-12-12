# 26. Validation

`Validator::make(input, rules)` evaluates Laravel's rule strings against JSON input and answers with Laravel's English messages and its 422 body. The rule order, `bail`, `sometimes`, `nullable`, implicit rules, and wildcard fields (`items.*.qty`) behave as in Illuminate.

Rules: required, present, filled, nullable, sometimes, bail, accepted, declined, string, integer, numeric, boolean, array, email, url, uuid, alpha, alpha_num, alpha_dash, date, min, max, size, between, in, not_in, regex, not_regex, confirmed, same, different, digits, digits_between, exists, unique.

`exists` and `unique` run through the lane's own database connection. The table and column come from the rule string you wrote, never from request input, and values are bound as parameters.

::: code-group
```php [PHP]
$data = $request->validate([
    'slug' => 'required|alpha_dash|unique:products,slug',
    'items.*.qty' => 'integer|min:1',
]);
```
```rust [Rust]
let v = laneshift::Validator::make(input, rules).with_db(&presence);
match v.validate() {
    Ok(data) => { /* validated fields only */ }
    Err(errors) => return errors.into_response(), // 422 {"message", "errors"}
}
```
```go [Go]
v := laneshift.ValidatorMake(input, map[string]string{
    "slug":        "required|alpha_dash|unique:products,slug",
    "items.*.qty": "integer|min:1",
})
v.DB = &laneshift.SQLPresence{DB: db}
data, errs := v.Validate()
if errs != nil { errs.Write(w); return } // 422 {"message","errors"}
// or in one step: data, ok := laneshift.ValidateRequest(w, r, rules, presence)
```
:::

Rules in a Go `map` have no order, so use `ValidatorMakeOrdered` with `[]FieldRule` when the order of the error keys matters. Literal dotted keys are not special: `a.b` always means the nested path, as in Laravel.

Try it on the demo's [Validation](/demo/validation) page: the same data goes to Go and to Laravel, and the page tells you whether the answers match.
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
