<?php

namespace Laneshift\Contracts;

use BackedEnum;
use ReflectionClass;

/** Array <-> typed DTO using the model Reader produced (so lists, enums and nested DTOs round-trip). */
final class Dto
{
    public static function hydrate(array $model, string $dto, array $data): object
    {
        $d = $model['dtos'][$dto];
        $args = [];
        foreach ($d['fields'] as $f) {
            $n = $f['name'];
            if (array_key_exists($n, $data)) {
                $args[$n] = self::in($model, $f['type'], $data[$n], $f['nullable']);
            } elseif ($f['default'] !== null) {
                $args[$n] = self::in($model, $f['type'], $f['default']['value'], $f['nullable']);
            } elseif ($f['nullable']) {
                $args[$n] = null;
            }
        }
        $rc = new ReflectionClass($d['class']);
        if ($rc->getConstructor() && $rc->getConstructor()->getNumberOfParameters()) {
            return $rc->newInstanceArgs(array_intersect_key($args, array_flip(array_map(fn ($p) => $p->getName(), $rc->getConstructor()->getParameters()))));
        }
        $o = $rc->newInstanceWithoutConstructor();
        foreach ($args as $n => $v) {
            $rc->getProperty($n)->setValue($o, $v);
        }

        return $o;
    }

    private static function in(array $model, array $t, mixed $v, bool $nullable): mixed
    {
        if ($v === null) {
            return null;
        }

        return match ($t['k']) {
            'int' => (int) $v,
            'float' => (float) $v,
            'string' => (string) $v,
            'bool' => is_bool($v) ? $v : in_array($v, [1, '1', 'true', 'on', 'yes'], true),
            'enum' => ($model['enums'][$t['ref']]['class'])::from($model['enums'][$t['ref']]['backing'] === 'int' ? (int) $v : (string) $v),
            'dto' => self::hydrate($model, $t['ref'], (array) $v),
            'list' => array_map(fn ($i) => self::in($model, $t['items'], $i, false), array_values((array) $v)),
        };
    }

    /** Response DTO -> JSON-able array in declaration order. */
    public static function toArray(array $model, string $dto, object $o): array
    {
        $out = [];
        foreach ($model['dtos'][$dto]['fields'] as $f) {
            $out[$f['name']] = self::out($model, $f['type'], isset($o->{$f['name']}) || (new \ReflectionProperty($o, $f['name']))->isInitialized($o) ? $o->{$f['name']} : null);
        }

        return $out;
    }

    private static function out(array $model, array $t, mixed $v): mixed
    {
        if ($v === null) {
            return null;
        }

        return match ($t['k']) {
            'enum' => $v instanceof BackedEnum ? $v->value : $v,
            'dto' => self::toArray($model, $t['ref'], is_array($v) ? self::hydrate($model, $t['ref'], $v) : $v),
            'list' => array_map(fn ($i) => self::out($model, $t['items'], $i), array_values($v)),
            default => $v,
        };
    }
}
