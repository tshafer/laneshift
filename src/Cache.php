<?php

namespace Laneshift;

/** Response-cache invalidation (ARCHITECTURE §22): tag -> set of entry keys, deleted atomically by Lua. */
class Cache
{
    // Same script as the Rust/Go lanes: delete every entry in the tag set, then the set.
    private const FORGET_TAG = "local m = redis.call('SMEMBERS', KEYS[1]); for _, k in ipairs(m) do redis.call('DEL', k) end; redis.call('DEL', KEYS[1]); return #m";

    // ponytail: KEYS is O(N) and blocks Redis; fine for an operator command, use SCAN if the keyspace is huge.
    private const FORGET_ALL = "local n = 0; for _, p in ipairs(ARGV) do for _, k in ipairs(redis.call('KEYS', p)) do redis.call('DEL', k); n = n + 1 end end; return n";

    public static function tagKey(string $tag): string
    {
        return Redis::prefix().'laneshift:rctag:'.$tag;
    }

    /** @return int number of cached responses removed */
    public static function forgetTag(string $tag): int
    {
        return (int) Redis::connection()->eval(self::FORGET_TAG, 1, self::tagKey($tag));
    }

    /** @return int keys removed (entries and tag sets) */
    public static function forgetAll(): int
    {
        $p = Redis::clientPrefix().Redis::prefix().'laneshift:';

        return (int) Redis::connection()->eval(self::FORGET_ALL, 0, $p.'rcache:*', $p.'rctag:*');
    }
}
