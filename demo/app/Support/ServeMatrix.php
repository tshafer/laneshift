<?php

namespace App\Support;

/**
 * Every demo route and which lanes can serve it (ARCHITECTURE §29, demo/serve-matrix.md is generated from this).
 * mode: page   = full HTML page exported by `demo:export-pages`, served by Rust and Go from the exported shell
 *       static = file under public/, site/dist or docs dist, passed through by Rust and Go
 *       lane   = JSON/SSE/WS endpoint that a lane implements itself (its own route, already routed by the route map)
 *       pinned = PHP only, `why` says why
 */
class ServeMatrix
{
    public const PAGES = [
        // path => [view-producing controller action, why it can leave PHP]
        '/demo/home' => ['DemoController@home', 'static markup; the route table is config'],
        '/demo/search' => ['DemoController@search', 'static shell, JS calls /search'],
        '/demo/export' => ['DemoController@export', 'static shell, JS calls /export/*'],
        '/demo/session' => ['DemoController@session', 'static shell (guest/user variants), JS calls /lane/*/session'],
        '/demo/cache' => ['DemoController@cache', 'static shell, JS calls /lane/*/cache'],
        '/demo/queue' => ['DemoController@queue', 'static shell, JS calls /lane/*/queue and /demo/events'],
        '/demo/models' => ['DemoController@models', 'generated model files, read at export time'],
        '/demo/shadow' => ['DemoController@shadow', 'static shell; the report table is a PHP-pinned fragment (/demo/shadow/data)'],
        '/demo/edge' => ['DemoController@edge', 'static shell, JS calls /demo/edge/* and the lanes'],
        '/demo/rcache' => ['Round3Controller@rcache', 'static shell'],
        '/demo/console' => ['Round3Controller@console', 'static shell'],
        '/demo/doctor' => ['DemoController@doctor', 'static shell; the artisan output is a PHP-pinned fragment (/demo/doctor/data)'],
        '/demo/ops' => ['DemoController@ops', 'static shell; maintenance and flags use /lane/*, suggest and compose are a PHP-pinned fragment (/demo/ops/data)'],
        '/demo/routes' => ['DemoController@routes', 'static shell (route table from config), lane health from /lane/*/info; proxy rules are a PHP-pinned fragment (/demo/routes/data)'],
        '/demo/bench' => ['DemoController@bench', 'static shell; every lane serves docs/bench/results.json per request (/demo/bench/results.json)'],
        '/demo/canary' => ['Round3Controller@canary', 'static shell (route from config), state read and written by /lane/*/canary/*'],
        '/demo/canary-live' => ['ProxyDemoController@canary', 'static shell, state read and written by /lane/*/canary/*'],
    ];

    public const STATIC = [
        '/' => 'marketing site (site/dist/index.html)',
        '/assets/*' => 'marketing site assets',
        '/favicon.svg' => 'marketing site',
        '/favicon.ico' => 'public/',
        '/robots.txt' => 'public/',
        '/demo/*.css|js' => 'public/demo (demo.css, demo.js, hero.js, tokens.css, serve-all.*)',
        '/site/*' => 'site/dist',
        '/docs/*' => 'docs/.vitepress/dist (x, x.html, x/index.html)',
    ];

    /** [path, methods, lane that answers, why] for what no lane can render. Order = first match in config/laneshift.php. */
    public const PINNED = [
        ['/lane/php/*', 'any', 'it IS the PHP lane API the session/cache pages compare against'],
        ['/lane/boot', 'GET', 'creates the Laravel session and CSRF token a lane cannot mint'],
        ['/demo/doctor/data', 'GET', 'needs artisan: runs `php artisan laneshift:doctor`'],
        ['/demo/ops/*', 'any', 'needs artisan (`laneshift:suggest`, `laneshift:compose`) or PHP `Laneshift\\Flags` (flag writes from the rust lane, forget)'],
        ['/demo/routes/data', 'GET', 'needs artisan: `laneshift:proxy` snippets'],
        ['/demo/shadow/data', 'GET', 'needs artisan: `laneshift:shadow:report`'],
        ['/demo/events', 'GET', 'Eloquent LaneEvent list (JSON)'],
        ['/demo/edge/*', 'any', 'access-log reader and PHP RateLimiter'],
        ['/demo/canary-live/state', 'GET', 'PHP copy of the canary state; the pages use /lane/*/canary/state'],
        ['/demo/rcache/*', 'any', 'tag invalidation through Laneshift\Cache (PHP package)'],
        ['/demo/console/*', 'any', 'runs `php artisan laneshift:top`'],
        ['/demo/serve-all', 'POST', 'writes the fallback override through Laneshift\Fallback'],
        ['/shop*', 'any', 'Blade + Eloquent paginator; lane renderers (ws4-render-rust/go) are not on main yet'],
        ['/cart*', 'any', 'session write and Blade; same'],
        ['/checkout', 'any', 'review page; placing the order writes the database and the session'],
        ['/order/*', 'GET', 'Blade; same'],
        ['/login', 'any', 'validation, flash and auth guard'],
        ['/logout', 'POST', 'auth guard'],
        ['/demo/contracts*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/crypt*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/inertia*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/livewire*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/r3/*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/resources*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/rust-*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/signed*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/demo/validation*', 'GET', 'not exported for the lanes; a fallback lane would 404 it'],
        ['/shared/*', 'GET', 'the shared header, menu and art-token assets every page loads; PHP serves them from site/public so a fallback lane can never unstyle the site'],
        ['/art/*', 'GET', 'the isometric art sprite the menu inlines; same reason'],
        ['/build/*', 'GET', 'Vite output (the Inertia page); lanes do not serve it'],
        ['/up', 'GET', 'Laravel health route'],
        ['/*', 'POST, PUT, PATCH, DELETE', 'no lane implements writes outside /lane/*; one catch-all pin keeps them on PHP'],
    ];

    /** Paths the cross-lane test fetches (GET, HTML) under every fallback setting. */
    public static function testPaths(): array
    {
        return array_merge(array_keys(self::PAGES), ['/demo/doctor/data', '/demo/routes/data', '/demo/ops/data', '/demo/bench/results.json', '/shop', '/cart', '/login', '/', '/demo/demo.css', '/demo/demo.js', '/docs/']);
    }

    public static function markdown(array $laneProbe = []): string
    {
        $o = "# Serve matrix\n\nGenerated by `php artisan demo:serve-matrix`; do not edit. Which lanes can answer each demo route when the fallback lane is\n`php`, `rust` or `go` (ARCHITECTURE §29). \"pinned\" routes keep `lane: php` in `config/laneshift.php`, so they answer from PHP\nwhatever the fallback is; their pages say `pinned to PHP: needs artisan` where artisan is the reason.\n\n";
        $o .= "## Pages (exported shells, parity-tested against PHP)\n\n| Route | php | rust | go | Why a lane can serve it |\n|---|---|---|---|---|\n";
        foreach (self::PAGES as $path => [, $why]) {
            $o .= "| `$path` | yes | yes | yes | $why |\n";
        }
        $o .= "\n## Static pass-through\n\n| Route | php | rust | go | Source |\n|---|---|---|---|---|\n";
        foreach (self::STATIC as $path => $src) {
            $o .= "| `$path` | yes | yes | yes | $src |\n";
        }
        $o .= "\n## Lane APIs (own routes, already mapped to their lane)\n\n`/search*`, `/export/*`, `/api/v2/*`, `/lane/rust/*`, `/lane/go/*`: routed by explicit route-map entries, unaffected by the fallback.\n";
        $o .= "\n## Pinned to PHP\n\n| Route | Methods | php | rust | go | Why it is pinned |\n|---|---|---|---|---|---|\n";
        foreach (self::PINNED as [$path, $m, $why]) {
            $o .= "| `$path` | $m | yes | no | no | $why |\n";
        }

        return $o;
    }
}
