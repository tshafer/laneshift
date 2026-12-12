<?php

namespace Laneshift;

use Illuminate\Cache\RedisStore;

/** The Redis connection and key prefix of the Laravel cache store the proxy and lanes share (ARCHITECTURE §21-22). */
class Redis
{
    public static function connection(): object
    {
        $store = app('cache')->store(config('laneshift.flags.store'))->getStore();
        if (! $store instanceof RedisStore) {
            throw new \RuntimeException('laneshift canary/response cache need the Redis cache store (set laneshift.flags.store or CACHE_STORE=redis).');
        }

        return $store->connection();
    }

    public static function prefix(): string
    {
        return app('cache')->store(config('laneshift.flags.store'))->getStore()->getPrefix();
    }

    /** Prefix the Redis client adds to every key argument (database.redis.options.prefix); names built inside Lua don't get it. */
    public static function clientPrefix(): string
    {
        return (string) config('database.redis.options.prefix', '');
    }
}
