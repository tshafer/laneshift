<?php

namespace Laneshift\Contracts;

/** Canonical JSON for comparing lanes: keys sorted, 1.0 == 1, `ignore` paths removed (`$.a.b`, `$.data[*].x`, `$.a[0]`). */
final class Normalize
{
    public static function body(mixed $data, array $ignore = []): mixed
    {
        foreach ($ignore as $path) {
            $data = self::drop($data, self::tokens($path));
        }

        return self::canon($data);
    }

    private static function tokens(string $path): array
    {
        $path = preg_replace('/^\$\.?/', '', $path);
        preg_match_all('/([^.\[\]]+)|\[(\*|\d+)\]/', $path, $m, PREG_SET_ORDER);

        return array_map(fn ($t) => isset($t[2]) && $t[2] !== '' ? ['i', $t[2]] : ['k', $t[1]], $m);
    }

    private static function drop(mixed $d, array $tokens): mixed
    {
        if (! $tokens || ! is_array($d)) {
            return $d;
        }
        [$kind, $v] = array_shift($tokens);
        if ($kind === 'k') {
            if (array_is_list($d) && $d !== []) {
                return $d;
            }
            if (! array_key_exists($v, $d)) {
                return $d;
            }
            if (! $tokens) {
                unset($d[$v]);
            } else {
                $d[$v] = self::drop($d[$v], $tokens);
            }

            return $d;
        }
        foreach ($d as $i => $item) {
            if ($v === '*' || (string) $i === $v) {
                $d[$i] = self::drop($item, $tokens);
            }
        }

        return $d;
    }

    private static function canon(mixed $d): mixed
    {
        if (is_float($d) && floor($d) === $d && abs($d) < 1e15) {
            return (int) $d;
        }
        if (! is_array($d)) {
            return $d;
        }
        $d = array_map(fn ($x) => self::canon($x), $d);
        if (! array_is_list($d)) {
            ksort($d);
        }

        return $d;
    }
}
