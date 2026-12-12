<?php

namespace Laneshift\Contracts;

/** Fixture files (`<out>/fixtures/<id>.json`) or, when absent, cases generated from the contract (§31B). */
final class Fixtures
{
    /** @return list<array{name:string,request:array,expect?:array,ignore?:list<string>}> */
    public static function for(array $model, array $op, ?string $dir): array
    {
        $file = $dir ? rtrim($dir, '/')."/{$op['id']}.json" : null;
        if ($file && is_file($file)) {
            return json_decode(file_get_contents($file), true)['cases'] ?? [];
        }

        return self::generate($model, $op);
    }

    public static function save(string $dir, string $id, array $cases): void
    {
        @mkdir($dir, 0775, true);
        file_put_contents(rtrim($dir, '/')."/$id.json", json_encode(['cases' => $cases], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION)."\n");
    }

    public static function generate(array $model, array $op): array
    {
        $fields = $model['dtos'][$op['request']]['fields'];
        $valid = self::sample($model, $fields, $op['rules']);
        $cases = [['name' => 'valid sample', 'request' => self::split($fields, $valid)]];
        foreach ($fields as $f) {
            if ($f['required'] && $f['in'] !== 'path') {
                $v = $valid;
                unset($v[$f['name']]);
                $cases[] = ['name' => "missing {$f['name']}", 'request' => self::split($fields, $v)];
            }
            if (in_array($f['type']['k'], ['int', 'float'], true) && $f['in'] !== 'path') {
                $cases[] = ['name' => "{$f['name']} is not a number", 'request' => self::split($fields, [$f['name'] => 'abc'] + $valid)];
                break;
            }
        }
        if (array_filter($op['errors'], fn ($e) => $e['status'] === 404)) {
            foreach ($fields as $f) {
                if ($f['in'] === 'path' && $f['type']['k'] === 'int') {
                    $cases[] = ['name' => 'unknown '.$f['name'], 'request' => self::split($fields, [$f['name'] => 99999] + $valid)];
                }
            }
        }

        return $cases;
    }

    private static function sample(array $model, array $fields, array $rules, string $prefix = ''): array
    {
        $out = [];
        foreach ($fields as $f) {
            if (! $f['required'] && $f['example'] === null) {
                continue;
            }
            $out[$f['name']] = $f['example'] ?? self::value($model, $f['type'], $rules[$prefix.$f['name']] ?? '');
        }

        return $out;
    }

    private static function value(array $model, array $t, string $rule): mixed
    {
        $min = preg_match('/min:(\d+)/', $rule, $m) ? (int) $m[1] : null;
        $max = preg_match('/max:(\d+)/', $rule, $mx) ? (int) $mx[1] : null;

        return self::cap(match ($t['k']) {
            'int' => max(1, $min ?? 1),
            'float' => 1.5,
            'bool' => true,
            'string' => str_pad('sample', max(6, $min ?? 0), 'x'),
            'enum' => $model['enums'][$t['ref']]['cases'][0]['value'],
            'dto' => self::sample($model, $model['dtos'][$t['ref']]['fields'], []),
            'list' => [self::value($model, $t['items'], '')],
        }, $max);
    }

    private static function cap(mixed $v, ?int $max): mixed
    {
        if ($max === null) {
            return $v;
        }

        return is_string($v) ? substr($v, 0, $max) : (is_int($v) ? min($v, $max) : $v);
    }

    /** @return array{path?:array,query?:array,body?:array} */
    public static function split(array $fields, array $values): array
    {
        $r = ['path' => [], 'query' => [], 'body' => []];
        foreach ($values as $k => $v) {
            $in = null;
            foreach ($fields as $f) {
                $f['name'] === $k && $in = $f['in'];
            }
            $r[$in ?? 'body'][$k] = $v;
        }

        return array_filter($r);
    }
}
