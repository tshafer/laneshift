<?php

namespace Laneshift;

use Illuminate\Contracts\Cache\Repository;

/**
 * Feature flags shared with the lanes (ARCHITECTURE.md §18): flag <name> is the cache entry
 * `<cache_prefix>laneshift:feature:<name>`, stored forever, a PHP-serialized array
 * ['enabled' => bool, 'percentage' => 0..100, 'users' => string[], 'lanes' => string[]].
 */
class Flags
{
    public const PREFIX = 'laneshift:feature:';

    /** Cache can't enumerate keys, so PHP keeps the names it wrote here (lanes never read it). */
    public const INDEX = 'laneshift:feature-index';

    public function __construct(private Repository $cache) {}

    /** @return array{enabled:bool,percentage:int,users:string[],lanes:string[]}|null */
    public function get(string $name): ?array
    {
        $v = $this->cache->get(self::PREFIX.$name);
        if (is_bool($v)) {
            return self::normalize(['enabled' => $v]);
        }

        return is_array($v) ? self::normalize($v) : null;
    }

    /** @param  bool|array  $flag  bool = on/off at 100%, or ['enabled','percentage','users','lanes'] */
    public function set(string $name, bool|array $flag = true): void
    {
        $this->cache->forever(self::PREFIX.$name, self::normalize(is_bool($flag) ? ['enabled' => $flag] : $flag + ['enabled' => true]));
        $this->cache->forever(self::INDEX, array_values(array_unique([...$this->names(), $name])));
    }

    public function forget(string $name): void
    {
        $this->cache->forget(self::PREFIX.$name);
        $this->cache->forever(self::INDEX, array_values(array_diff($this->names(), [$name])));
    }

    /** Same evaluation as the lanes: users list, lane filter, then crc32 percentage bucket (guests only at 100%). */
    public function enabled(string $name, string|int|null $user = null, string $lane = 'php'): bool
    {
        $f = $this->get($name);
        $user = $user === null ? '' : (string) $user;
        if (! $f || ! $f['enabled']) {
            return false;
        }
        if ($user !== '' && in_array($user, $f['users'], true)) {
            return true;
        }
        if ($f['lanes'] && ! in_array($lane, $f['lanes'], true)) {
            return false;
        }
        if ($f['percentage'] >= 100) {
            return true;
        }
        if ($f['percentage'] <= 0 || $user === '') {
            return false;
        }

        return self::bucket($name, $user) < $f['percentage'];
    }

    public static function bucket(string $name, string $user): int
    {
        return crc32("$name:$user") % 100;
    }

    /** @return array<string, array> */
    public function all(): array
    {
        $out = [];
        foreach ($this->names() as $n) {
            if ($f = $this->get($n)) {
                $out[$n] = $f;
            }
        }
        ksort($out);

        return $out;
    }

    private function names(): array
    {
        return (array) $this->cache->get(self::INDEX, []);
    }

    private static function normalize(array $f): array
    {
        return [
            'enabled' => (bool) ($f['enabled'] ?? false),
            'percentage' => max(0, min(100, (int) ($f['percentage'] ?? 100))),
            'users' => array_map('strval', array_values((array) ($f['users'] ?? []))),
            'lanes' => array_map('strval', array_values((array) ($f['lanes'] ?? []))),
        ];
    }
}
