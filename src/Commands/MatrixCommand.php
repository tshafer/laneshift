<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Illuminate\Routing\Router;
use Laneshift\Attributes\Inspector;
use Laneshift\Attributes\Routes;
use Laneshift\Livewire;
use Laneshift\RouteMap;

/**
 * Which route can run where, and why not. Cells:
 *   live / canary N% / shadow  the route map sends it (or compares it) there now
 *   yes                        the app itself (PHP) has the route
 *   port                       nothing known blocks it; the lane needs its own handler
 *   rewrite: Blade             movable, but the page has to be rewritten in the lane's templates
 *   no: <reason>               cannot move (pinned, session write, artisan, Livewire)
 *
 * ponytail: the reasons come from reading the controller method's source (Inspector), so a helper it calls is not
 * seen and closures are not read. Replace with declared per-route `requires` (docs/ANY-TO-ANY.md §4).
 */
class MatrixCommand extends Command
{
    protected $signature = 'laneshift:matrix {--json : Machine-readable output}';

    protected $description = 'Show which route can run on which lane, and why not';

    public function handle(RouteMap $map, Router $router): int
    {
        if ($errors = $map->validate()) {
            array_map($this->error(...), $errors);

            return self::FAILURE;
        }
        $lanes = array_values(array_unique(['php', ...array_keys($map->lanes())]));
        $rows = [];
        $covered = [];
        $pins = Livewire::pins();
        foreach ($router->getRoutes()->getRoutes() as $route) {
            $path = '/'.ltrim(preg_replace('/\{[^}]+\}/', 'x', $route->uri()), '/');
            foreach (array_diff($route->methods(), ['HEAD', 'OPTIONS']) as $method) {
                $rule = $map->match($path, $method);
                $rule && $covered[$rule['path']] = true;
                $rows[] = self::row($map, $lanes, '/'.ltrim($route->uri(), '/'), $method, $rule, true, self::blockers($route, $path, $method, $pins));
            }
        }
        // rules that match no route of this app: only a lane implements them
        foreach ($map->routes() as $rule) {
            if (! isset($covered[$rule['path']])) {
                $rows[] = self::row($map, $lanes, $rule['path'], implode(',', $rule['methods'] ?? []) ?: '*', $rule, false, []);
            }
        }

        if ($this->option('json')) {
            $this->line(json_encode($rows, JSON_UNESCAPED_SLASHES));
        } else {
            $this->table(['method', 'path', ...$lanes], array_map(fn ($r) => [$r['method'], $r['path'], ...array_values($r['lanes'])], $rows));
            $this->line('port = no known blocker, the lane still needs its own handler. BROKEN = already routed there despite a blocker. Reasons are read from controller source (closures are not read).');
        }

        return self::SUCCESS;
    }

    /** @return list<string> reasons only the PHP app can serve this route */
    private static function blockers($route, string $path, string $method, array $pins): array
    {
        foreach ($pins as $pin) {
            if ((empty($pin['methods']) || in_array($method, $pin['methods'], true)) && preg_match(RouteMap::regex($pin['path']), $path)) {
                return ['pinned: '.$pin['reason']];
            }
        }
        [$class, $action] = Routes::action($route);

        return $class && class_exists($class) && method_exists($class, $action) ? Inspector::uses($class, $action) : [];
    }

    private static function row(RouteMap $map, array $lanes, string $path, string $method, ?array $rule, bool $inApp, array $blockers): array
    {
        $pinned = str_starts_with($blockers[0] ?? '', 'pinned:'); // the proxy overrides the route map for pins (§30)
        $live = $pinned ? 'php' : ($rule['lane'] ?? $map->fallbackLane());
        $canary = $pinned ? null : ($rule['canary'] ?? null);
        $baseline = ! $pinned && ! empty($rule['shadow']) ? ($rule['shadow_lane'] ?? 'php') : null;
        $cells = [];
        $why = ($blockers === ['Blade/view rendering'] ? 'rewrite: ' : 'no: ').implode(', ', $blockers);
        foreach ($lanes as $lane) {
            $now = array_filter([
                $lane === $live ? 'live' : null,
                $lane === ($canary['lane'] ?? null) ? 'canary '.$canary['percent'].'%' : null,
                $lane === $baseline && $lane !== $live ? 'shadow' : null,
            ]);
            $cells[$lane] = match (true) {
                $lane === 'php' && ! $inApp => 'no: app has no such route',
                $lane !== 'php' && $blockers !== [] => ($now ? 'BROKEN ' : '').$why,
                $now !== [] => implode(', ', $now),
                $lane === 'php' => 'yes',
                default => 'port',
            };
        }

        return ['method' => $method, 'path' => $path, 'lanes' => $cells];
    }
}
