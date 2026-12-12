# 22. Response cache with tag invalidation

The proxy can cache a route's responses and any lane (or PHP) can drop them by tag.

```php
['path' => '/catalog', 'lane' => 'php', 'cache' => ['ttl' => 60, 'vary' => ['Accept-Language'], 'tags' => ['products']]],
```

Only `GET`/`HEAD` with status 200 and no `Set-Cookie` are cached, and requests with an `Authorization` header only when it is listed in `vary`. Entries are `<cache_prefix>laneshift:rcache:<sha1(...)>`; tags are sets `<cache_prefix>laneshift:rctag:<tag>` holding the entry keys. A response can add tags itself with `X-Laneshift-Cache-Tags: a,b` (the proxy strips it). The client sees `X-Laneshift-Cache: HIT|MISS|BYPASS|STALE`.

A cacheable PHP route must not start a session, or Laravel sets a cookie and nothing is cached: keep it out of the `web` session middleware (the demo does this with `withoutMiddleware`).

## Invalidate

```bash
php artisan laneshift:cache:forget --tag=products
php artisan laneshift:cache:forget --all
```

::: code-group
```php [PHP]
$product->update($data);
Laneshift\Cache::forgetTag('products');   // returns how many cached responses were removed
```
```rust [Rust]
response_cache.forget_tag("products").await?;
```
```go [Go]
err := responseCache.ForgetTag(ctx, "products")
```
:::

The delete is one Lua script (`SMEMBERS`, `DEL` each entry, `DEL` the set), so readers never see half an invalidation. The cache store must be Redis. `--all` uses `KEYS` and is meant for operators, not request paths. If you set `database.redis.options.prefix`, the tag-set members must be stored with it, as Laravel does for every key it writes. Demo: `/demo/rcache`.
