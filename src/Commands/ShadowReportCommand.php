<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Shadow\Report;

/**
 * Reads the proxy's JSON-lines shadow log. Per line (extra keys ignored):
 *   route|path, lane_status, php_status, status_match?, body_match?, lane_ms, php_ms
 * or the proxy's nested primary{lane,status,ms} / shadow{...}
 */
class ShadowReportCommand extends Command
{
    protected $signature = 'laneshift:shadow:report {--file= : Report file (default shadow.report)} {--json : Machine-readable output} {--fail-on-diff : Exit 1 if any diff}';

    protected $description = 'Summarize shadow-request diffs between lanes and PHP';

    public function handle(): int
    {
        $file = $this->option('file') ?: config('laneshift.shadow.report');
        if (! is_file($file)) {
            $this->error("No shadow report at $file");

            return self::FAILURE;
        }
        $routes = [];
        foreach (Report::entries($file) as $e) {
            $r = &$routes[$e['route']];
            $r ??= ['route' => $e['route'], 'count' => 0, 'status_diffs' => 0, 'body_diffs' => 0, 'lane_ms' => [], 'php_ms' => []];
            $r['count']++;
            $r['status_diffs'] += $e['status_match'] ? 0 : 1;
            $r['body_diffs'] += $e['body_match'] ? 0 : 1;
            foreach (['lane_ms', 'php_ms'] as $k) {
                $e[$k] !== null && $r[$k][] = $e[$k];
            }
            unset($r);
        }
        $rows = array_map(fn ($r) => [
            'route' => $r['route'], 'count' => $r['count'], 'status_diffs' => $r['status_diffs'], 'body_diffs' => $r['body_diffs'],
            'lane_p50_ms' => Report::pct($r['lane_ms'], .5), 'lane_p95_ms' => Report::pct($r['lane_ms'], .95),
            'php_p50_ms' => Report::pct($r['php_ms'], .5), 'php_p95_ms' => Report::pct($r['php_ms'], .95),
        ], array_values($routes));
        usort($rows, fn ($a, $b) => strcmp($a['route'], $b['route']));
        $diffs = array_sum(array_column($rows, 'status_diffs')) + array_sum(array_column($rows, 'body_diffs'));

        if ($this->option('json')) {
            $this->line(json_encode(['routes' => $rows, 'diffs' => $diffs], JSON_UNESCAPED_SLASHES));
        } else {
            $this->table(['route', 'n', 'status≠', 'body≠', 'lane p50', 'lane p95', 'php p50', 'php p95'], array_map('array_values', $rows));
            $this->line("$diffs diff(s)");
        }

        return $diffs && $this->option('fail-on-diff') ? self::FAILURE : self::SUCCESS;
    }
}
