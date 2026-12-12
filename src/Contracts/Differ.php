<?php

namespace Laneshift\Contracts;

/**
 * Breaking-change report between two openapi.json documents (§31B). Request side: what clients send;
 * response side: what clients read. Each finding: ['level' => 'breaking'|'warning'|'info', 'op' => id, 'message' => text].
 */
final class Differ
{
    /** @return list<array{level:string,op:string,message:string}> */
    public static function diff(array $old, array $new): array
    {
        $out = [];
        $o = self::ops($old);
        $n = self::ops($new);
        foreach ($o as $id => $a) {
            if (! isset($n[$id])) {
                $out[] = self::f('breaking', $id, "operation removed ({$a['method']} {$a['path']})");

                continue;
            }
            $b = $n[$id];
            if ($a['method'] !== $b['method'] || $a['path'] !== $b['path']) {
                $out[] = self::f('breaking', $id, "route changed {$a['method']} {$a['path']} -> {$b['method']} {$b['path']}");
            }
            if ($a['status'] !== $b['status']) {
                $out[] = self::f('breaking', $id, "success status changed {$a['status']} -> {$b['status']}");
            }
            array_push($out, ...self::errors($id, $a['errors'], $b['errors']));
            array_push($out, ...self::params($id, $a['params'], $b['params']));
            array_push($out, ...self::schemas($id, $old, $new, $a['request'], $b['request'], true));
            array_push($out, ...self::schemas($id, $old, $new, $a['response'], $b['response'], false));
        }
        foreach (array_diff_key($n, $o) as $id => $b) {
            $out[] = self::f('info', $id, "operation added ({$b['method']} {$b['path']})");
        }

        return array_values(array_unique($out, SORT_REGULAR));
    }

    public static function breaking(array $findings): bool
    {
        return (bool) array_filter($findings, fn ($f) => $f['level'] === 'breaking');
    }

    private static function f(string $level, string $op, string $message): array
    {
        return compact('level', 'op', 'message');
    }

    private static function ops(array $doc): array
    {
        $out = [];
        foreach ((array) ($doc['paths'] ?? []) as $path => $methods) {
            foreach ($methods as $method => $o) {
                $status = null;
                $errors = [];
                $response = null;
                foreach ($o['responses'] ?? [] as $code => $r) {
                    if ((int) $code >= 200 && (int) $code < 300) {
                        $status = (int) $code;
                        $response = basename($r['content']['application/json']['schema']['$ref'] ?? '');
                    } elseif ((int) $code !== 422) {
                        $errors[(int) $code] = array_column($r['x-laneshift-errors'] ?? [], 'code');
                    }
                }
                $out[$o['operationId']] = [
                    'method' => strtoupper($method), 'path' => $path, 'status' => $status, 'errors' => $errors, 'response' => $response,
                    'request' => ($o['x-laneshift']['name'] ?? '').'Request',
                    'params' => array_column($o['parameters'] ?? [], null, 'name'),
                ];
            }
        }

        return $out;
    }

    private static function errors(string $id, array $a, array $b): array
    {
        $out = [];
        foreach ($a as $status => $codes) {
            if (! isset($b[$status])) {
                $out[] = self::f('breaking', $id, "error status $status removed (".implode(', ', $codes).')');

                continue;
            }
            foreach (array_diff($codes, $b[$status]) as $c) {
                $out[] = self::f('breaking', $id, "error code $c no longer returned with status $status");
            }
        }
        foreach ($b as $status => $codes) {
            foreach (array_diff($codes, $a[$status] ?? []) as $c) {
                $out[] = self::f('info', $id, "error $status $c added");
            }
        }
        // a code that kept its name but moved status
        foreach ($a as $s1 => $c1) {
            foreach ($b as $s2 => $c2) {
                foreach (array_intersect($c1, $c2) as $c) {
                    $s1 !== $s2 && $out[] = self::f('breaking', $id, "error code $c status changed $s1 -> $s2");
                }
            }
        }

        return $out;
    }

    /** path/query parameters: same rules as request fields */
    private static function params(string $id, array $a, array $b): array
    {
        $out = [];
        foreach ($a as $name => $p) {
            if (! isset($b[$name])) {
                $out[] = self::f('breaking', $id, "request {$p['in']} parameter $name removed".self::renamed($name, $p['schema'], array_diff_key($b, $a)));

                continue;
            }
            $q = $b[$name];
            if ($p['in'] !== $q['in']) {
                $out[] = self::f('breaking', $id, "parameter $name moved from {$p['in']} to {$q['in']}");
            }
            if (self::desc($p['schema'])[0] !== self::desc($q['schema'])[0]) {
                $out[] = self::f('breaking', $id, "parameter $name type changed ".self::desc($p['schema'])[0].' -> '.self::desc($q['schema'])[0]);
            }
            if (! ($p['required'] ?? false) && ($q['required'] ?? false)) {
                $out[] = self::f('breaking', $id, "parameter $name became required");
            }
        }
        foreach (array_diff_key($b, $a) as $name => $q) {
            if ($q['required'] ?? false) {
                $out[] = self::f('breaking', $id, "new required request parameter $name");
            }
        }

        return $out;
    }

    private static function schemas(string $id, array $old, array $new, ?string $a, ?string $b, bool $request): array
    {
        $out = [];
        $side = $request ? 'request' : 'response';
        $oldS = $old['components']['schemas'] ?? [];
        $newS = $new['components']['schemas'] ?? [];
        $seen = [];
        $walk = function (?string $x, ?string $y, string $where) use (&$walk, &$out, &$seen, $oldS, $newS, $id, $request, $side) {
            if ($x === null || $y === null || isset($seen["$x>$y"])) {
                return;
            }
            $seen["$x>$y"] = true;
            $s = $oldS[$x] ?? null;
            $t = $newS[$y] ?? null;
            if (! $s || ! $t) {
                return;
            }
            if (isset($s['enum']) || isset($t['enum'])) {
                foreach (array_diff($s['enum'] ?? [], $t['enum'] ?? []) as $v) {
                    $out[] = self::f($request ? 'breaking' : 'info', $id, "$side enum $y lost value ".json_encode($v));
                }
                foreach (array_diff($t['enum'] ?? [], $s['enum'] ?? []) as $v) {
                    $out[] = self::f($request ? 'info' : 'warning', $id, "$side enum $y gained value ".json_encode($v).($request ? '' : ': clients may not handle it'));
                }

                return;
            }
            $sp = $s['properties'] ?? [];
            $tp = (array) ($t['properties'] ?? []);
            $sr = $s['required'] ?? [];
            $tr = $t['required'] ?? [];
            foreach ($sp as $name => $p) {
                $label = "$where$name";
                if (! isset($tp[$name])) {
                    $out[] = self::f('breaking', $id, "$side field $label removed".self::renamed($name, $p, array_diff_key($tp, $sp)));

                    continue;
                }
                $q = $tp[$name];
                [$pt, $pn] = self::desc($p);
                [$qt, $qn] = self::desc($q);
                if ($pt !== $qt) {
                    $out[] = self::f('breaking', $id, "$side field $label type changed $pt -> $qt");
                } else {
                    if (! $pn && $qn) {
                        $out[] = self::f($request ? 'info' : 'breaking', $id, "$side field $label became nullable");
                    } elseif ($pn && ! $qn) {
                        $out[] = self::f($request ? 'warning' : 'info', $id, "$side field $label no longer nullable");
                    }
                    $walk(self::refOf($p), self::refOf($q), "$label.");
                }
                if ($request && ! in_array($name, $sr, true) && in_array($name, $tr, true)) {
                    $out[] = self::f('breaking', $id, "request field $label became required");
                }
                if ($request && ($p['x-laneshift-rules'] ?? null) !== ($q['x-laneshift-rules'] ?? null)) {
                    $out[] = self::f('warning', $id, "request field $label rules changed: ".($p['x-laneshift-rules'] ?? '-').' -> '.($q['x-laneshift-rules'] ?? '-'));
                }
            }
            foreach (array_diff_key($tp, $sp) as $name => $q) {
                if ($request && in_array($name, $tr, true)) {
                    $out[] = self::f('breaking', $id, "new required request field $where$name");
                } else {
                    $out[] = self::f('info', $id, "$side field $where$name added");
                }
            }
        };
        $walk($a, $b, '');

        return $out;
    }

    /** `a->b` hint when a removed field's twin (same type) appeared. */
    private static function renamed(string $name, array $schema, array $added): string
    {
        $t = self::desc($schema)[0];
        foreach ($added as $n => $s) {
            $s = $s['schema'] ?? $s;
            if (self::desc($s)[0] === $t) {
                return " (renamed to $n?)";
            }
        }

        return '';
    }

    /** @return array{0:string,1:bool} canonical type, nullable */
    private static function desc(array $s): array
    {
        if (isset($s['oneOf'])) {
            foreach ($s['oneOf'] as $m) {
                if (isset($m['$ref'])) {
                    return [basename($m['$ref']), true];
                }
            }
        }
        if (isset($s['$ref'])) {
            return [basename($s['$ref']), false];
        }
        $t = (array) ($s['type'] ?? 'any');
        $null = in_array('null', $t, true);
        $base = array_values(array_diff($t, ['null']))[0] ?? 'any';
        if ($base === 'array') {
            $base = 'list<'.self::desc($s['items'] ?? [])[0].'>';
        }

        return [$base, $null];
    }

    private static function refOf(array $s): ?string
    {
        if (isset($s['$ref'])) {
            return basename($s['$ref']);
        }
        foreach ($s['oneOf'] ?? [] as $m) {
            if (isset($m['$ref'])) {
                return basename($m['$ref']);
            }
        }
        if (($s['items']['$ref'] ?? null) !== null) {
            return basename($s['items']['$ref']);
        }

        return null;
    }
}
