<?php

namespace Laneshift\Shadow;

/** Reads the proxy's JSON-lines shadow log; accepts both the proxy's nested shape and flat lane_ms/php_ms keys. */
class Report
{
    /** @return list<array{route:string,path:?string,status_match:bool,body_match:bool,lane_ms:?float,php_ms:?float}> */
    public static function entries(string $file): array
    {
        $out = [];
        foreach (is_file($file) ? file($file, FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES) : [] as $line) {
            if (! is_array($e = json_decode($line, true))) {
                continue;
            }
            $sides = array_filter([$e['primary'] ?? null, $e['shadow'] ?? null], 'is_array');
            $ms = fn (bool $php) => collect($sides)->first(fn ($s) => (($s['lane'] ?? '') === 'php') === $php)['ms'] ?? null;
            $out[] = [
                'route' => $e['route'] ?? $e['path'] ?? '?',
                'path' => $e['path'] ?? null,
                'status_match' => (bool) ($e['status_match'] ?? (($e['lane_status'] ?? 0) === ($e['php_status'] ?? 0))),
                'body_match' => (bool) ($e['body_match'] ?? true),
                'lane_ms' => isset($e['lane_ms']) ? (float) $e['lane_ms'] : (($v = $ms(false)) === null ? null : (float) $v),
                'php_ms' => isset($e['php_ms']) ? (float) $e['php_ms'] : (($v = $ms(true)) === null ? null : (float) $v),
            ];
        }

        return $out;
    }

    public static function pct(array $v, float $p): ?float
    {
        if (! $v) {
            return null;
        }
        sort($v);

        return round($v[(int) max(0, ceil($p * count($v)) - 1)], 2);
    }
}
