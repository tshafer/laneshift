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

    /** Decoded down-file payload, or null when the app is up. */
    public static function payload(?string $file = null): ?array
    {
        $raw = @file_get_contents($file ?? self::file());

        return $raw === false ? null : (json_decode($raw, true) ?: []);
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
