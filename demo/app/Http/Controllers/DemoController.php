<?php

namespace App\Http\Controllers;

use App\Models\LaneEvent;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\RateLimiter;

class DemoController extends Controller
{
    /** The built marketing site (site/dist), same origin, at /site/. */
    public function site(?string $path = '')
    {
        $root = realpath(base_path('../site/dist'));
        if (! $root) {
            return response('The site is not built yet. Run demo/run.sh (it builds it), or: cd site && npm ci && npm run build', 404);
        }
        $path = trim((string) $path, '/') ?: 'index.html';
        $full = realpath($root.'/'.$path);
        if (! $full || ! is_file($full) || ! str_starts_with($full, $root.DIRECTORY_SEPARATOR)) {
            abort(404);
        }
        $types = ['css' => 'text/css', 'js' => 'text/javascript', 'svg' => 'image/svg+xml', 'html' => 'text/html', 'json' => 'application/json', 'woff2' => 'font/woff2'];

        return response()->file($full, ['Content-Type' => $types[pathinfo($full, PATHINFO_EXTENSION)] ?? 'application/octet-stream']);
    }

    public function docs(?string $path = '')
    {
        $root = realpath(base_path('../docs/.vitepress/dist'));
        if (! $root) {
            return response('Docs are not built yet. Run demo/run.sh (it builds them), or: cd docs && npm ci && npm run build', 404);
        }
        $path = trim((string) $path, '/');
        foreach ([$path, $path.'.html', $path.'/index.html'] as $c) {
            $full = realpath($root.'/'.$c);
            if ($full && is_file($full) && str_starts_with($full, $root.DIRECTORY_SEPARATOR)) {
                $types = ['css' => 'text/css', 'js' => 'text/javascript', 'mjs' => 'text/javascript', 'json' => 'application/json', 'svg' => 'image/svg+xml', 'html' => 'text/html', 'woff2' => 'font/woff2', 'png' => 'image/png', 'ico' => 'image/x-icon', 'txt' => 'text/plain', 'xml' => 'application/xml'];
                $type = $types[pathinfo($full, PATHINFO_EXTENSION)] ?? 'application/octet-stream';

                return response()->file($full, ['Content-Type' => $type]);
            }
        }

        return response('Not found in docs', 404);
    }

    public function home()
    {
        return view('demo.home');
    }

    public function routes()
    {
        $health = [];
        foreach (config('laneshift.lanes') as $name => $lane) {
            try {
                $r = Http::timeout(2)->get($lane['url'].'/__laneshift/health');
                $health[$name] = ['ok' => $r->ok(), 'body' => $r->json(), 'url' => $lane['url']];
            } catch (\Throwable $e) {
                $health[$name] = ['ok' => false, 'body' => ['error' => $e->getMessage()], 'url' => $lane['url']];
            }
        }
        $proxyConfig = storage_path('laneshift/config.json');

        return view('demo.routes', [
            'routes' => config('laneshift.routes'),
            'health' => $health,
            'exported' => File::exists($proxyConfig) ? File::get($proxyConfig) : null,
            'snippets' => $this->artisan('laneshift:proxy'),
        ]);
    }

    public function search()
    {
        return view('demo.search');
    }

    public function storage()
    {
        return view('demo.storage');
    }

    public function export()
    {
        return view('demo.export');
    }

    public function session()
    {
        return view('demo.session');
    }

    public function cache()
    {
        return view('demo.cache');
    }

    public function signed()
    {
        return view('demo.signed');
    }

    public function crypt()
    {
        return view('demo.crypt');
    }

    public function validation()
    {
        return view('demo.validation');
    }

    public function resources()
    {
        return view('demo.resources');
    }

    public function queue()
    {
        return view('demo.queue');
    }

    public function models()
    {
        $files = [
            'Rust (lanes/rust/src/models.rs)' => base_path('lanes/rust/src/models.rs'),
            'Go (lanes/go/models/models.go)' => base_path('lanes/go/models/models.go'),
        ];
        $generated = collect($files)->map(fn ($p) => File::exists($p) ? File::get($p) : null);

        return view('demo.models', ['generated' => $generated]);
    }

    /** The page is a static shell any lane can serve; the report and the CLI output come from shadowData (pinned to PHP). */
    public function shadow()
    {
        return view('demo.shadow', ['path' => config('laneshift.shadow.report')]);
    }

    public function shadowData()
    {
        $path = config('laneshift.shadow.report');
        $lines = File::exists($path) ? array_slice(file($path, FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES), -200) : [];
        $rows = array_values(array_filter(array_map(fn ($l) => json_decode($l, true), $lines)));
        $rows = array_reverse($rows);

        return view('demo.shadow-data', [
            'rows' => array_slice($rows, 0, 40),
            'total' => count($rows),
            'status_ok' => count(array_filter($rows, fn ($r) => $r['status_match'] ?? false)),
            'body_ok' => count(array_filter($rows, fn ($r) => ($r['body_match'] ?? null) === true)),
            'cli' => $this->artisan('laneshift:shadow:report'),
            'path' => $path,
        ]);
    }

    public function ops(\Laneshift\Flags $flags)
    {
        $suggest = $this->artisan('laneshift:suggest --json');

        return view('demo.ops', [
            'down' => \Laneshift\Maintenance::payload(),
            'flags' => $flags->all(),
            'suggest' => $suggest['available'] ? (json_decode($suggest['output'], true) ?? []) : [],
            'suggest_raw' => $suggest,
            'compose' => $this->artisan('laneshift:compose --stdout'),
        ]);
    }

    public function maintenance(Request $request)
    {
        $up = ! $request->boolean('down');
        $up ? Artisan::call('up') : Artisan::call('down', ['--retry' => 30]);

        return response()->json(['down' => ! $up, 'payload' => \Laneshift\Maintenance::payload()]);
    }

    public function flags(Request $request, \Laneshift\Flags $flags)
    {
        $name = $request->validate(['name' => 'required|regex:/^[a-z0-9._-]{1,40}$/'])['name'];
        $v = $request->input('value');
        if (! $request->has('value')) {
            $flags->forget($name);
        } else {
            $flags->set($name, is_numeric($v) ? ['percentage' => (int) $v] : filter_var($v, FILTER_VALIDATE_BOOL));
        }

        return response()->json($flags->all());
    }

    public function doctor()
    {
        return view('demo.doctor', ['cli' => $this->artisan('laneshift:doctor')]);
    }

    public function events(Request $request)
    {
        return response()->json(
            LaneEvent::orderByDesc('id')->limit(15)->get()->map(fn ($e) => [
                'id' => $e->id, 'origin' => $e->origin, 'ran_in' => $e->ran_in, 'kind' => $e->kind,
                'payload' => $e->payload, 'at' => $e->created_at->toDateTimeString(),
            ])
        );
    }

    /** Runs a real artisan command; reports honestly when it is missing or fails. */
    /** Runs a real `php artisan` subprocess: the package registers its commands for the console only. */
    private function artisan(string $command): array
    {
        $result = \Illuminate\Support\Facades\Process::path(base_path())->timeout(30)
            ->run([PHP_BINARY, 'artisan', ...explode(' ', $command), '--no-ansi']);
        $output = trim($result->output()."\n".$result->errorOutput());
        $missing = str_contains($output, 'Command "'.explode(' ', $command)[0].'" is not defined');

        return [
            'available' => ! $missing,
            'code' => $missing ? null : $result->exitCode(),
            'output' => $missing ? "`php artisan $command` is not registered. Is the dply-io/laneshift package installed?" : $output,
        ];
    }

    // ---- Edge: streaming, tracing, rate limit -------------------------------------------------

    public function edge()
    {
        $route = collect(config('laneshift.routes'))->first(fn ($r) => isset($r['rate_limit']));

        return view('demo.edge', [
            'limit' => $route['rate_limit'] ?? null,
            'limitPath' => $route['path'] ?? null,
            'accessLog' => $this->accessLogPath(),
        ]);
    }

    private function accessLogPath(): string
    {
        return storage_path('laneshift/access.jsonl');
    }

    /** Last access-log lines written by laneshift-proxy, newest first; ?trace=<id> filters. */
    public function edgeLog(Request $request)
    {
        $path = $this->accessLogPath();
        if (! File::exists($path)) {
            return response()->json(['available' => false, 'path' => $path, 'rows' => []]);
        }
        $lines = array_slice(file($path, FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES), -400);
        $rows = array_values(array_filter(array_map(fn ($l) => json_decode($l, true), $lines)));
        if ($t = $request->query('trace')) {
            $rows = array_values(array_filter($rows, fn ($r) => ($r['trace_id'] ?? null) === $t));
        }
        // the page's own polling is noise
        $rows = array_values(array_filter($rows, fn ($r) => ! str_starts_with($r['path'] ?? '', '/demo/edge')));

        return response()->json(['available' => true, 'path' => $path, 'rows' => array_slice(array_reverse($rows), 0, 25)]);
    }

    /** Laravel's throttle key for a guest: sha1(domain|ip). The proxy computes the same key. */
    private function limiterKey(Request $request): array
    {
        $ip = trim(explode(',', (string) $request->header('X-Forwarded-For'))[0]) ?: $request->server('REMOTE_ADDR');

        return [sha1('|'.$ip), $ip];
    }

    /** What PHP's own RateLimiter sees in the counter the proxy increments. */
    public function edgeLimiter(Request $request)
    {
        [$key, $ip] = $this->limiterKey($request);

        return response()->json(['ip' => $ip, 'key' => config('cache.prefix').$key, 'attempts' => RateLimiter::attempts($key),
            'available_in' => RateLimiter::attempts($key) > 0 ? RateLimiter::availableIn($key) : 0]);
    }

    public function edgeLimiterHit(Request $request)
    {
        [$key] = $this->limiterKey($request);
        RateLimiter::hit($key, (int) (collect(config('laneshift.routes'))->first(fn ($r) => isset($r['rate_limit']))['rate_limit']['window'] ?? 20));

        return $this->edgeLimiter($request);
    }

    public function edgeLimiterClear(Request $request)
    {
        [$key] = $this->limiterKey($request);
        RateLimiter::clear($key);

        return $this->edgeLimiter($request);
    }

    // ---- Bench ---------------------------------------------------------------------------------

    public function bench()
    {
        $path = realpath(base_path('../docs/bench/results.json')) ?: base_path('../docs/bench/results.json');
        $data = File::exists($path) ? json_decode(File::get($path), true) : null;

        return view('demo.bench', ['data' => is_array($data) ? $data : null, 'path' => $path, 'error' => File::exists($path) && ! is_array($data) ? json_last_error_msg() : null]);
    }
}
