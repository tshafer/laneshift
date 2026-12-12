<?php

namespace Laneshift\Contracts;

use Laneshift\Contracts\Emit\Go;
use Laneshift\Contracts\Emit\PhpRequests;
use Laneshift\Contracts\Emit\Rust;

/** Model -> every committed artifact: path => contents (§31B). */
final class Generator
{
    /** @return array<string,string> */
    public static function files(array $model, array $config): array
    {
        $c = $config['contracts'];
        $files = [rtrim($c['out'], '/').'/openapi.json' => OpenApi::json($model)];
        if (! empty($c['rust'])) {
            $files[$c['rust']] = Rust::render($model);
        }
        if (! empty($c['go'])) {
            $files[$c['go']] = Go::render($model, $c['go_package'] ?? 'contracts');
        }
        if (! empty($c['php'])) {
            foreach (PhpRequests::render($model, $c['php_namespace'] ?? 'App\\Http\\Requests\\Contracts') as $name => $src) {
                $files[rtrim($c['php'], '/')."/$name.php"] = $src;
            }
        }

        return $files;
    }

    /** @return array{written:list<string>,stale:list<string>} */
    public static function sync(array $files, bool $write): array
    {
        $r = ['written' => [], 'stale' => []];
        foreach ($files as $path => $src) {
            if (is_file($path) && file_get_contents($path) === $src) {
                continue;
            }
            $r['stale'][] = $path;
            if ($write) {
                @mkdir(dirname($path), 0775, true);
                file_put_contents($path, $src);
                $r['written'][] = $path;
            }
        }

        return $r;
    }
}
