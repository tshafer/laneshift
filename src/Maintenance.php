<?php

namespace Laneshift;

/**
 * Reference implementation of how lanes honor `php artisan down` (ARCHITECTURE.md §12).
 * Lanes re-implement `decide()` against the same file; tests pin its behaviour.
 */
class Maintenance
{
    public const HEALTH = '/__laneshift/health';

    public static function file(): string
    {
        return storage_path('framework/down');
    }

    /**
     * Payload when the app is down, null when up: the down file first, then (APP_MAINTENANCE_DRIVER=cache)
     * the cache entry `illuminate:foundation:down`. Unreadable or undecodable = down with defaults (fails closed, like the lanes).
     */
    public static function payload(?string $file = null): ?array
    {
        $file ??= self::file();
        if (is_file($file)) {
            $raw = @file_get_contents($file);

            return $raw === false ? [] : (json_decode($raw, true) ?: []);
        }
        if ($file === self::file() && config('app.maintenance.driver') === 'cache') {
            $v = cache()->store(config('app.maintenance.store'))->get('illuminate:foundation:down');

            return $v === null ? null : (is_array($v) ? $v : []);
        }

        return null;
    }

    /** @return array{status:int, headers:array<string,string>}|null null = let the request through */
    public static function decide(string $path, ?array $payload): ?array
    {
        if ($payload === null || $path === self::HEALTH) {
            return null;
        }
        $path = trim($path, '/') ?: '/';
        foreach ($payload['except'] ?? [] as $except) {
            $except = trim($except, '/') ?: '/';
            if (preg_match('#^'.str_replace('\*', '.*', preg_quote($except, '#')).'$#', $path)) {
                return null;
            }
        }
        if (! empty($payload['redirect']) && trim($payload['redirect'], '/') !== trim($path, '/')) {
            return ['status' => 302, 'headers' => ['Location' => $payload['redirect']]];
        }
        $headers = [];
        foreach (['retry' => 'Retry-After', 'refresh' => 'Refresh'] as $k => $h) {
            if (! empty($payload[$k])) {
                $headers[$h] = (string) $payload[$k];
            }
        }

        return ['status' => (int) ($payload['status'] ?? 503), 'headers' => $headers];
    }
}
