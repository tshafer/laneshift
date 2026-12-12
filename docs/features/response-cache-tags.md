# 22. Response-cache tags (lane side)

When the proxy caches a route (`cache` route option) a lane decides what each response is tagged with, and can invalidate a tag from code.

::: code-group
```php [PHP]
Cache::forgetTag('products');          // or: php artisan laneshift:cache:forget --tag=products
```
```rust [Rust]
// ResponseCache::forget_tag(tag) (contract §22)
response_cache.forget_tag("products").await?;
```
```go [Go]
// Tag the response: the proxy strips this header before the client sees it.
laneshift.SetCacheTags(w.Header(), "products", "product:42")

// Invalidate: deletes every cached entry under the tag, and the tag's index.
rc := laneshift.NewResponseCacheFromConfig(rdb, cfg)
n, err := rc.ForgetTag(ctx, "products") // n = entries that were indexed
```
:::

Keys are `<prefix>laneshift:rcache:<sha1>` for entries and `<prefix>laneshift:rctag:<tag>` for the set of entry keys per tag; `<prefix>` is `cache.prefix` from the config. `ForgetTag` runs `SMEMBERS`, `DEL` of each entry and `DEL` of the set in one Lua script, so a concurrent request cannot slip in between.

Tested against a real Redis (entries, index, other tags, other prefixes). The proxy side of the cache is a separate piece; the demo page shows the `X-Laneshift-Cache` header when the proxy in front sends it.
