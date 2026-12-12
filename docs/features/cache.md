# 6. Cache and locks

<ClientOnly><CacheLockRace/></ClientOnly>

Lanes use the same Redis keys as Laravel: `<cache_prefix><key>`. Values are PHP-serialized (or raw integers), so PHP can read what a lane wrote and the reverse.

Locks follow Laravel's `RedisLock`: key `<prefix><name>` holding an owner token, acquired with `SET NX PX`, released by a compare-and-delete Lua script so one holder can never release another's lock.

::: code-group
```php [PHP]
Cache::put('report:42', $data, 600);
Cache::lock('export:42', 30)->get(function () { /* ... */ });
```
```rust [Rust]
let cache = laneshift::Cache::connect(&redis_url, "laravel_cache:").await?;
cache.put("report:42", &data, Duration::from_secs(600)).await?;
let v = cache.remember("report:42", ttl, || async { compute() }).await?;

if let Some(guard) = laneshift::Lock::acquire(&cache, "export:42", Duration::from_secs(30)).await? {
    // work; lock is released when `guard` is dropped/released
}
```
```go [Go]
cache := laneshift.NewCache(rdb, "laravel_cache:")
cache.Put(ctx, "report:42", data, 10*time.Minute)
v, err := cache.Remember(ctx, "report:42", ttl, compute)

if guard, ok := laneshift.AcquireLock(ctx, cache, "export:42", 30*time.Second); ok {
    defer guard.Release(ctx)
}
```
:::

Set the prefix to your Laravel `cache.prefix` value (default is `<app-name>-cache-`).
