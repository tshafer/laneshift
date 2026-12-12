# 12. Rate limiting

Lanes use the same Redis keys as `Illuminate\Cache\RateLimiter`, so PHP, Rust and Go share one counter per client.

<ClientOnly><RateLimitLab/></ClientOnly>

Counter `<cache_prefix><clean(key)>` (raw integer, TTL = decay) and timer `<cache_prefix><clean(key)>:timer` (unix reset time). Named limiters key on `md5(name . limitKey)`, guests on `sha1(domain|ip)`, users on `sha1(id)`. Over the limit: `429` with `Retry-After`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.
