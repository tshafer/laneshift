<?php

namespace Laneshift\Attributes;

use Illuminate\Routing\Router;
use ReflectionClass;
use ReflectionMethod;

/** Doctor helper: finds what a controller moved to a lane uses that a lane cannot serve (§31A). */
final class Inspector
{
    private const NEEDS = [
        'Blade/view rendering' => '/\bview\s*\(|View::make|->render\s*\(\s*\)|Inertia::|inertia\s*\(/',
        'Livewire' => '/Livewire/',
        'artisan' => '/Artisan::(call|queue)\b/',
        'session write' => '/\bsession\s*\(\s*\[|->session\(\)\s*->\s*(put|flash|forget|push|regenerate|invalidate|flush)|Session::(put|flash|forget|push|regenerate|invalidate|flush)|->with\s*\(|Auth::(login|logout|attempt)|auth\(\)\s*->\s*(login|logout|attempt)/',
    ];

    /** @return list<string> warnings for rules whose lane is not php */
    public static function warnings(Router $router, array $rules): array
    {
        $by = [];
        foreach ($rules as $r) {
            if (($r['lane'] ?? 'php') !== 'php' && ($r['source']['kind'] ?? '') === 'attribute') {
                $by[$r['source']['target']] = $r;
            }
        }
        $out = [];
        foreach ($router->getRoutes()->getRoutes() as $route) {
            [$class, $method] = Routes::action($route);
            if (! $class || ! class_exists($class)) {
                continue;
            }
            $label = $class.'::'.$method;
            $r = $by[$label] ?? $by[$class] ?? null;
            if (! $r || ! method_exists($class, $method)) {
                continue;
            }
            foreach (self::uses($class, $method) as $why) {
                $out[$label.$why] = "$label is on lane '{$r['lane']}' ({$r['source']['file']}:{$r['source']['line']}) but its code uses $why, which a lane cannot serve";
            }
        }

        return array_values($out);
    }

    /** @return list<string> */
    public static function uses(string $class, string $method): array
    {
        $rm = new ReflectionMethod($class, $method);
        $src = $rm->getFileName() ? implode('', array_slice(file($rm->getFileName()), $rm->getStartLine() - 1, $rm->getEndLine() - $rm->getStartLine() + 1)) : '';
        $src = preg_replace('#//.*$|/\*.*?\*/|\#(?!\[).*$#ms', '', $src);
        $found = [];
        foreach (self::NEEDS as $why => $re) {
            if (preg_match($re, $src)) {
                $found[] = $why;
            }
        }
        if (is_subclass_of($class, 'Livewire\\Component') && ! in_array('Livewire', $found, true)) {
            $found[] = 'Livewire';
        }

        return $found;
    }
}
