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

## What the proxy caches and what it never does

- Never cached: requests with `Authorization` (unless in `vary`), with a session cookie (`*_session`, `remember_*`; unless `Cookie` is in `vary`) or `Cache-Control: no-cache`; answers with `Set-Cookie`, `Content-Encoding`, `Cache-Control: private|no-store`, a `Vary` the route does not list (or `Vary: *`), a stream, or a body over 1 MiB.
- The proxy removes `Accept-Encoding` on cacheable requests so entries are never compressed. `X-Forwarded-Host` and `-Proto` from a trusted peer are part of the key.
- **`stale`** (optional, seconds): `cache: {ttl: 60, stale: 300}` keeps an expired entry for 300 s more and serves it, marked `STALE`, when the lane answers 5xx or is down. Entries then also carry `fresh_until`.
- A HIT does not touch the lane. Redis down: the request goes to the lane as if the route had no cache.
- The proxy's own `ForgetTag` runs the same Lua as above.
<ClientOnly><ResponseCache/></ClientOnly>

The proxy can cache a route's responses and any lane (or PHP) can drop them by tag. Entry key `<prefix>laneshift:rcache:<sha1(method|host|path|sorted query|vary values)>`.
