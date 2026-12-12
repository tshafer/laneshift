<?php

namespace Laneshift;

/**
 * Feature flags shared with the lanes: one Redis HASH, field = flag name, value = JSON.
 * Key format is documented in ARCHITECTURE.md §11. `$redis` is anything with hget/hset/hdel/hgetall
 * (an Illuminate Redis connection, which also applies the connection's key prefix).
 */
class Flags
{
    public const KEY = 'laneshift:flags';

    public function __construct(private object $redis, private string $key = self::KEY) {}

    public function get(string $name, mixed $default = null): mixed
    {
        $raw = $this->redis->hget($this->key, $name);

        return $raw === null || $raw === false ? $default : json_decode($raw, true);
    }

    /** Truthy JSON (true, non-zero, non-empty) counts as on; missing = off. */
    public function enabled(string $name): bool
    {
        return (bool) $this->get($name, false);
    }

    public function set(string $name, mixed $value = true): void
    {
        $this->redis->hset($this->key, $name, json_encode($value));
    }

    public function forget(string $name): void
    {
        $this->redis->hdel($this->key, $name);
    }

    /** @return array<string, mixed> */
    public function all(): array
    {
        $all = $this->redis->hgetall($this->key) ?: [];
        ksort($all);

        return array_map(fn ($v) => json_decode($v, true), $all);
    }
}
