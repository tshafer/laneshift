<?php

namespace Laneshift\Suggest;

use Laneshift\RouteMap;

/**
 * Ranks `route:list --json` rows by how safe and how valuable moving them to a lane is.
 * safe  (0-100): read-only, stateless, no auth/session, no shadow diffs.
 * value (0-100): measured PHP latency x traffic from the shadow report; name hints when there is no data.
 * score = 0.6 safe + 0.4 value. Heuristic, not a verdict: shadow the route first.
 */
class Ranker
{
    private const SKIP = '#^(_|up$|sanctum|livewire|storage|broadcasting|docs|__laneshift)#';

    private const HINTS = '#search|export|report|feed|list|index|stats|download|csv|api/#i';

    /**
     * @param  array<int, array>  $routes  decoded `route:list --json`
     * @param  list<array>  $shadow  Laneshift\Shadow\Report::entries()
     * @param  list<string>  $ignore  extra regexes (matched against the path without leading /) to skip
     * @return list<array{route:string,methods:string,score:int,safe:int,value:int,why:list<string>,action:string}>
     */
    public static function rank(array $routes, RouteMap $map, array $shadow = [], array $ignore = []): array
    {
        $out = [];
        foreach ($routes as $r) {
            $path = '/'.ltrim($r['uri'], '/');
            $methods = array_values(array_diff(explode('|', $r['method']), ['HEAD']));
            if (\Laneshift\Livewire::isLivewire($path, $r['name'] ?? null, $r['action'] ?? null)) {
                $out[] = ['route' => $path, 'methods' => implode('|', $methods), 'pinned' => 'Livewire', 'action' => (string) ($r['action'] ?? '')];

                continue;
            }
            if (preg_match(self::SKIP, ltrim($path, '/')) || array_filter($ignore, fn ($re) => preg_match($re, ltrim($path, '/'))) || $map->laneFor($path, $methods[0] ?? 'GET') !== 'php') {
                continue;
            }
            $mw = implode(' ', (array) ($r['middleware'] ?? []));
            $why = [];
            $safe = 50;
            if (! array_diff($methods, ['GET'])) {
                $safe += 25;
                $why[] = 'read-only';
            } else {
                $safe -= 40;
                $why[] = 'writes ('.implode(',', $methods).')';
            }
            if (preg_match('/auth|Authenticate|can:|verified/', $mw)) {
                $safe -= 10;
                $why[] = 'needs auth';
            }
            if (preg_match('/VerifyCsrfToken|StartSession|\bweb\b/', $mw)) {
                $safe -= 5;
                $why[] = 'session/csrf';
            } else {
                $safe += 10;
                $why[] = 'stateless';
            }
            if (($r['action'] ?? '') === 'Closure') {
                $safe -= 5;
            }
            $value = 0;
            $hits = array_values(array_filter($shadow, fn ($e) => self::covers($path, $e)));
            if ($hits) {
                $php = array_column($hits, 'php_ms');
                $php = array_filter($php, fn ($v) => $v !== null);
                $p95 = \Laneshift\Shadow\Report::pct($php, .95) ?? 0;
                $value = (int) min(100, $p95 / 4 + 10 * log(1 + count($hits), 2));
                $why[] = count($hits).' shadowed, php p95 '.$p95.'ms';
                if ($diffs = count(array_filter($hits, fn ($e) => ! $e['status_match'] || ! $e['body_match']))) {
                    $safe -= 30;
                    $why[] = "$diffs shadow diff(s)";
                }
            } elseif (preg_match(self::HINTS, $path)) {
                $value = 30;
                $why[] = 'name suggests heavy read';
            }
            $safe = max(0, min(100, $safe));
            $out[] = ['route' => $path, 'methods' => implode('|', $methods), 'score' => (int) round(.6 * $safe + .4 * $value),
                'safe' => $safe, 'value' => $value, 'why' => $why, 'action' => (string) ($r['action'] ?? '')];
        }
        usort($out, fn ($a, $b) => [isset($a['pinned']), $b['score'] ?? 0, $a['route']] <=> [isset($b['pinned']), $a['score'] ?? 0, $b['route']]);

        return $out;
    }

    /** Does a shadow entry belong to this Laravel route ({param} -> one segment)? */
    private static function covers(string $path, array $e): bool
    {
        $re = '#^'.preg_replace('/\\\\\{[^}]+\\\\\}/', '[^/]+', preg_quote($path, '#')).'$#';

        return $e['path'] !== null && preg_match($re, $e['path']) === 1;
    }
}
