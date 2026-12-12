<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\RouteMap;

class RoutesCommand extends Command
{
    protected $signature = 'laneshift:routes {--json : Machine-readable output}';

    protected $description = 'Show the merged route map (config + #[Lane] attributes + contracts) and where each rule comes from';

    public function handle(RouteMap $map): int
    {
        $rows = [];
        foreach ($map->routes() as $r) {
            $rows[] = self::row($r, false);
        }
        foreach ($map->overridden as $r) {
            $rows[] = self::row($r, true);
        }
        if ($this->option('json')) {
            $this->line(json_encode($rows, JSON_UNESCAPED_SLASHES));
        } else {
            $this->table(['#', 'path', 'methods', 'lane', 'options', 'source'], array_map(fn ($r, $i) => [$r['overridden'] ? '-' : $i + 1, $r['path'], $r['methods'] ?: '*', $r['lane'], $r['options'], $r['source'].($r['overridden'] ? ' (overridden by '.$r['overridden_by'].')' : '')], $rows, array_keys($rows)));
        }
        foreach ($map->warnings as $w) {
            $this->warn($w);
        }

        return self::SUCCESS;
    }

    private static function row(array $r, bool $over): array
    {
        $s = $r['source'] ?? ['kind' => 'config'];
        $opts = array_diff_key($r, array_flip(['path', 'lane', 'methods', 'source', 'overridden_by']));

        return [
            'path' => $r['path'], 'methods' => implode(',', $r['methods'] ?? []), 'lane' => $r['lane'],
            'options' => implode(' ', array_map(fn ($k, $v) => $k.(is_bool($v) ? '' : '='.json_encode($v, JSON_UNESCAPED_SLASHES)), array_keys($opts), $opts)),
            'source' => isset($s['file']) ? $s['kind'].' '.$s['file'].':'.$s['line'] : $s['kind'],
            'overridden' => $over, 'overridden_by' => $r['overridden_by'] ?? null,
        ];
    }
}
