<?php

namespace Laneshift\Contracts;

/** Model -> OpenAPI 3.1 document (JSON Schema 2020-12 inside). What `contracts:diff` reads (§31B). */
final class OpenApi
{
    public static function build(array $model, string $title = 'laneshift contracts'): array
    {
        $paths = [];
        foreach ($model['operations'] as $op) {
            $req = $model['dtos'][$op['request']];
            $params = [];
            $body = ['type' => 'object', 'properties' => [], 'required' => []];
            foreach ($req['fields'] as $f) {
                if ($f['in'] === 'body') {
                    $body['properties'][$f['name']] = self::field($f, false);
                    $f['required'] && $body['required'][] = $f['name'];
                } else {
                    $params[] = ['name' => $f['name'], 'in' => $f['in'], 'required' => $f['in'] === 'path' || $f['required'], 'schema' => self::type($f['type'], $f['nullable'])]
                        + ($f['doc'] ? ['description' => $f['doc']] : []);
                }
            }
            $o = ['operationId' => $op['id'], 'summary' => $op['doc'] ?? $op['name']];
            $o['x-laneshift'] = array_filter([
                'name' => $op['name'], 'sideEffects' => $op['sideEffects'], 'shadowSafe' => $op['shadowSafe'],
                'timeoutMs' => $op['timeoutMs'], 'status' => $op['status'],
            ], fn ($v) => $v !== null);
            $params && $o['parameters'] = $params;
            if ($body['properties']) {
                $body['required'] || $body['required'] = null;
                $o['requestBody'] = ['required' => (bool) $body['required'], 'content' => ['application/json' => ['schema' => array_filter($body, fn ($v) => $v !== null)]]];
            }
            $o['responses'] = [(string) $op['status'] => ['description' => 'OK', 'content' => ['application/json' => ['schema' => self::ref($op['response'])]]]];
            if ($req['fields']) {
                $o['responses']['422'] = ['description' => 'Validation failed', 'content' => ['application/json' => ['schema' => self::ref('ValidationError')]]];
            }
            $byStatus = [];
            foreach ($op['errors'] as $e) {
                $byStatus[$e['status']][] = array_filter(['code' => $e['code'], 'message' => $e['message']], fn ($v) => $v !== null);
            }
            ksort($byStatus);
            foreach ($byStatus as $status => $codes) {
                $o['responses'][(string) $status] = [
                    'description' => implode('; ', array_column($codes, 'code')),
                    'content' => ['application/json' => ['schema' => self::ref('ErrorResponse')]],
                    'x-laneshift-errors' => $codes,
                ];
            }
            $paths[self::oaPath($op['path'])][strtolower($op['method'])] = $o;
        }
        ksort($paths);
        $schemas = [
            'ErrorResponse' => ['type' => 'object', 'required' => ['message', 'code'], 'properties' => ['message' => ['type' => 'string'], 'code' => ['type' => 'string']]],
            'ValidationError' => ['type' => 'object', 'required' => ['message', 'errors'], 'properties' => ['message' => ['type' => 'string'], 'errors' => ['type' => 'object', 'additionalProperties' => ['type' => 'array', 'items' => ['type' => 'string']]]]],
        ];
        foreach ($model['dtos'] as $name => $d) {
            $props = [];
            $required = [];
            foreach ($d['fields'] as $f) {
                $props[$f['name']] = self::field($f, true);
                $f['required'] && $required[] = $f['name'];
            }
            $schemas[$name] = array_filter(['type' => 'object', 'description' => $d['doc'], 'properties' => $props ?: new \stdClass, 'required' => $required ?: null], fn ($v) => $v !== null);
        }
        foreach ($model['enums'] as $name => $e) {
            $schemas[$name] = array_filter([
                'type' => $e['backing'] === 'int' ? 'integer' : 'string', 'description' => $e['doc'],
                'enum' => array_column($e['cases'], 'value'), 'x-enum-varnames' => array_column($e['cases'], 'name'),
            ], fn ($v) => $v !== null);
        }
        ksort($schemas);

        return ['openapi' => '3.1.0', 'info' => ['title' => $title, 'version' => '1'], 'paths' => $paths ?: new \stdClass, 'components' => ['schemas' => $schemas]];
    }

    public static function json(array $model): string
    {
        return json_encode(self::build($model), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION)."\n";
    }

    private static function field(array $f, bool $withIn): array
    {
        $s = self::type($f['type'], $f['nullable']);
        $extra = array_filter([
            'description' => $f['doc'], 'x-laneshift-rules' => $f['rules'], 'x-laneshift-in' => $withIn ? $f['in'] : null,
            'example' => $f['example'], 'default' => $f['default']['value'] ?? null,
        ], fn ($v) => $v !== null);
        if (isset($s['$ref']) && $extra) { // 2020-12 allows siblings of $ref
            return $s + $extra;
        }

        return $s + $extra;
    }

    private static function type(array $t, bool $nullable): array
    {
        $scalar = ['int' => 'integer', 'float' => 'number', 'string' => 'string', 'bool' => 'boolean'];
        if (isset($scalar[$t['k']])) {
            return ['type' => $nullable ? [$scalar[$t['k']], 'null'] : $scalar[$t['k']]];
        }
        if ($t['k'] === 'list') {
            return ['type' => $nullable ? ['array', 'null'] : 'array', 'items' => self::type($t['items'], false)];
        }

        return $nullable ? ['oneOf' => [self::ref($t['ref']), ['type' => 'null']]] : self::ref($t['ref']);
    }

    private static function ref(string $n): array
    {
        return ['$ref' => '#/components/schemas/'.$n];
    }

    private static function oaPath(string $p): string
    {
        return $p;
    }
}
