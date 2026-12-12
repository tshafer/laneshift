<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Redis;
use Laneshift\RouteMap;

/** GET /lane/php/info?path=/search&method=GET : the php lane's own view of the stack (same shape as the rust and go lanes). */
class LaneInfoController extends Controller
{
    public function __invoke(Request $r)
    {
        $path = '/'.ltrim((string) $r->query('path', '/search'), '/');
        $method = strtoupper((string) $r->query('method', 'GET'));
        $ok = fn (callable $f) => (function () use ($f) { try { $f(); return true; } catch (\Throwable) { return false; } })();
        $map = RouteMap::fromConfig();
        // macOS has no `etimes`; `etime` is [[dd-]hh:]mm:ss on both
        $etime = trim((string) @shell_exec('ps -o etime= -p '.(posix_getppid() ?: getmypid())));
        preg_match('/^(?:(?:(\d+)-)?(\d+):)?(\d+):(\d+)$/', $etime, $t);
        $started = $t ? (int) $t[1] * 86400 + (int) $t[2] * 3600 + (int) $t[3] * 60 + (int) $t[4] : null;

        return response()->json([
            'lane' => 'php',
            'runtime' => 'PHP '.PHP_VERSION.' / Laravel '.app()->version(),
            'pid' => getmypid(),
            'uptime_s' => $started,
            'checks' => ['redis' => $ok(fn () => Redis::connection()->ping()), 'database' => $ok(fn () => DB::select('select 1'))],
            'maintenance' => app()->isDownForMaintenance(),
            // parity fields (demo/lanes/PARITY.md)
            'php' => PHP_VERSION, 'laravel' => app()->version(), 'health' => 'ok', 'version' => app()->version(),
            'server' => $_SERVER['LANESHIFT_PHP_SERVER'] ?? getenv('LANESHIFT_PHP_SERVER') ?: PHP_SAPI,
            'flags' => array_keys(app(\Laneshift\Flags::class)->all()), 'livewire_pinned' => true,
            'request_id' => $r->header('X-Laneshift-Request-Id'),
            'routes' => count($map->routes()),
            'route_for' => ['method' => $method, 'path' => $path, 'lane' => $map->laneFor($path, $method)],
        ]);
    }
}
