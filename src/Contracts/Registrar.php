<?php

namespace Laneshift\Contracts;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\ValidationException;
use Throwable;

/** PHP serves #[Handles] contracts like any other lane: same input rules, same error shapes (§31B). */
final class Registrar
{
    public static function register(array $config): void
    {
        $model = Reader::read($config);
        foreach ($model['operations'] as $op) {
            if (! $op['handler']) {
                continue;
            }
            Route::match([$op['method']], $op['path'], fn (Request $r) => self::handle($model, $op, $r))
                ->middleware($config['contracts']['middleware'] ?? [])->name('laneshift.contract.'.$op['id']);
        }
    }

    public static function handle(array $model, array $op, Request $request): JsonResponse
    {
        $input = self::input($model, $op, $request);
        $v = Validator::make($input, $op['rules']);
        if ($v->fails()) {
            return response()->json(['message' => (new ValidationException($v))->getMessage(), 'errors' => $v->errors()->messages()], 422);
        }
        $dto = Dto::hydrate($model, $op['request'], $v->validated() + array_diff_key($input, $op['rules']));
        try {
            $res = app($op['handler'])($dto);
        } catch (Throwable $e) {
            foreach ($op['errors'] as $m) {
                if (is_a($e, $m['exception'])) {
                    return response()->json(['message' => self::fill($m['message'], $input), 'code' => $m['code']], $m['status']);
                }
            }
            report($e);

            return response()->json(['message' => 'Server Error'], 500);
        }

        return response()->json(Dto::toArray($model, $op['response'], $res), $op['status']);
    }

    /** Path + query + JSON body merged, scalars of path/query coerced by their declared type, defaults filled. */
    public static function input(array $model, array $op, Request $request): array
    {
        $in = [];
        foreach ($model['dtos'][$op['request']]['fields'] as $f) {
            $n = $f['name'];
            $raw = match ($f['in']) {
                'path' => $request->route($n),
                'query' => $request->query($n),
                default => $request->json($n),
            };
            if ($raw === null || $raw === '') {
                $raw = $f['in'] === 'body' ? $raw : null;
            }
            if ($raw === null && $f['default'] !== null) {
                $raw = $f['default']['value'];
            }
            if ($raw !== null) {
                $in[$n] = $f['in'] === 'body' ? $raw : self::coerce($f['type'], $raw);
            } elseif ($f['in'] === 'body' && $request->json()->has($n)) {
                $in[$n] = null;
            }
        }

        return $in;
    }

    public static function coerce(array $t, mixed $v): mixed
    {
        if (! is_string($v)) {
            return $v;
        }

        return match ($t['k']) {
            'int' => preg_match('/^-?\d+$/', $v) ? (int) $v : $v,
            'float' => is_numeric($v) ? (float) $v : $v,
            'bool' => ['true' => true, '1' => true, 'false' => false, '0' => false][$v] ?? $v,
            default => $v,
        };
    }

    public static function fill(string $template, array $input): string
    {
        return preg_replace_callback('/:(\w+)/', fn ($m) => array_key_exists($m[1], $input) && is_scalar($input[$m[1]]) ? (string) $input[$m[1]] : $m[0], $template);
    }
}
