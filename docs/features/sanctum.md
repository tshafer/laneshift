# 11. Sanctum

Lanes authenticate `Authorization: Bearer <id>|<secret>` against Laravel's `personal_access_tokens` table, exactly like `PersonalAccessToken::findToken()`.

<ClientOnly><SanctumTokenLab/></ClientOnly>

The row is found by `id`, then `hash_equals(row.token, sha256(secret))`. A bare token (no `|`) is looked up by its hash. Tokens are rejected when `expires_at` is past, when `created_at` is older than `sanctum.expiration` minutes, or when `tokenable_type` is not the configured user model. Missing ability: `403 {"message":"Invalid ability provided."}`; anything else: `401 {"message":"Unauthenticated."}`.
