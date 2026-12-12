<?php

namespace Laneshift;

use InvalidArgumentException;

/** Fallback lane (ARCHITECTURE §29): the lane that serves every request no route matches. Live override: Redis string <prefix>laneshift:fallback. */
class Fallback
{
    public const LANES = ['php', 'rust', 'go'];

    public static function redisKey(): string
    {
        return Redis::prefix().'laneshift:fallback';
    }

    /** The live override, or null when unset or not a known lane (the proxy ignores those too). */
    public function live(): ?string
    {
        $v = Redis::connection()->get(self::redisKey());

        return is_string($v) && in_array($v, self::LANES, true) ? $v : null;
    }

    /** Override wins over config; an override naming a lane that is not configured is ignored, like the proxy does. */
    public function effective(RouteMap $map): string
    {
        $live = null;
        try {
            $live = $this->live();
        } catch (\Throwable) {
            // no Redis cache store: config applies
        }

        return $live !== null && ($live === 'php' || isset($map->lanes()[$live])) ? $live : $map->fallbackLane();
    }

    public function set(RouteMap $map, string $lane): void
    {
        if ($lane !== 'php' && ! isset($map->lanes()[$lane])) {
            throw new InvalidArgumentException("'$lane' is not php or a configured lane (".implode(', ', array_keys($map->lanes())).').');
        }
        $this->write($lane);
    }

    protected function write(string $lane): void
    {
        Redis::connection()->set(self::redisKey(), $lane);
    }

    public function clear(): void
    {
        Redis::connection()->del(self::redisKey());
    }
}
