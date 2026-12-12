# 26. Validation (Rust)

`Validator::make(input, rules).validate()` with Laravel's English messages, rule semantics and 422 body. The rules are checked against the real `Illuminate\Validation\Validator` in the crate's tests (messages, error order, `validated()` output).

Rules: `required nullable sometimes bail string integer numeric boolean array email url uuid alpha alpha_num alpha_dash date min max between size in not_in regex confirmed same different accepted digits exists unique`, plus dot and wildcard fields (`items.*.qty`).

::: code-group
```php [PHP]
$data = $request->validate([
    'email' => 'required|email|unique:users,email',
    'items.*.qty' => 'required|integer|min:1',
]);
```
```rust [Rust]
use laneshift::Validator;

let rules = [("email", "required|email|unique:users,email"), ("items.*.qty", "required|integer|min:1")];
match Validator::make(input_json, rules).with_db(&ls).validate().await {
    Ok(validated) => { /* validated.0 is only the keys that have rules */ }
    // 422 with {"message": "The email field is required. (and 1 more error)", "errors": {"email": [...]}}
    Err(e) => return (StatusCode::UNPROCESSABLE_ENTITY, Json(e.to_json())),
}
```
```go [Go]
v := laneshift.ValidatorMake(input, map[string]string{"email": "required|email|unique:users,email"})
validated, errs := v.Validate() // errs is non-nil on failure: answer 422 with its JSON
```
:::

Things that behave like Laravel on purpose:

- Messages use `:attribute` = the field name with `_` turned into a space (camelCase is snake-cased first), and the size rules pick the numeric, string or array wording from the other rules on the field.
- Empty strings are not `null` here. Laravel's `ConvertEmptyStringsToNull` and `TrimStrings` middleware do that to a request *before* validation; if your lane should match, normalise the JSON the same way (the demo does).
- Errors are listed explicit fields first, wildcard-expanded fields after, like Laravel. A failed `required` or `accepted` stops that field's remaining rules.
- `validated()` drops array keys without rules (Laravel's `excludeUnvalidatedArrayKeys`, the default in new apps).

Known limits: `date` understands the ISO-like formats forms send, not everything `strtotime` does; `regex` uses the Rust `regex` crate (no look-around or backreferences); `email` is the RFC 5322 shape without DNS or spoof checks; `exists` counts *distinct* matching values (slightly stricter than Laravel when a column has duplicates). `exists`/`unique` take the table and column from the rule; the default column is the rule's own key, never a request-supplied key.

**Demo:** <a href="/demo/validation-rust" target="_self">/demo/validation-rust</a> runs one form through Rust and PHP and compares the two 422 bodies.
