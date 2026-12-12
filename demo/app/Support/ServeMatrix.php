<?php

namespace App\Support;

/**
 * Every demo route and which lanes can serve it (ARCHITECTURE §29, demo/serve-matrix.md is generated from this).
 * mode: page   = full HTML page exported by `demo:export-pages`, served by Rust and Go from the exported shell
 *       static = file under public/, site/dist or docs dist, passed through by Rust and Go
 *       lane   = JSON/SSE/WS endpoint that a lane implements itself (its own route, already routed by the route map)
 *       pinned = PHP only, `why` says why (sent as X-Laneshift-Pinned; the header badge shows it)
 *       native = the Rust and Go lanes render it themselves (/shop, /cart)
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
        '/demo/signed-rust' => ['view demo.signed-rust', 'static shell, JS calls /lane/rust/*'],
        '/demo/crypt-rust' => ['view demo.crypt-rust', 'static shell, JS calls /lane/rust/*'],
        '/demo/validation-rust' => ['view demo.validation-rust', 'static shell, JS calls /lane/rust/*'],
        '/demo/resources-rust' => ['view demo.resources-rust', 'static shell, JS calls /lane/rust/*'],
        '/demo/sanctum' => ['view demo.sanctum', 'static shell, JS calls /lane/*/tokens'],
        '/demo/rust-broadcast' => ['MediaController@broadcast', 'static shell (user id substituted)'],
        '/demo/console' => ['Round3Controller@console', 'static shell'],
        '/demo/contracts' => ['ContractsDemoController@index', 'static shell; lanes serve /demo/contracts/data from PHP output captured at export time'],
        '/demo/livewire' => ['routes/livewire.php', 'static shell; the counter is a PHP-pinned fragment (/demo/livewire/counter) and /livewire/update'],
    ];

    public const STATIC = [
        '/' => 'marketing site (site/dist/index.html)',
        '/assets/*' => 'marketing site assets',
        '/favicon.svg' => 'marketing site',
        '/shared/*' => 'shared header, menu, lane switch (site/dist/shared); /shared/demo-pages.json is the exported copy',
        '/art/*' => 'isometric art sprites and images (site/dist/art)',
        '/build/*' => 'public/build (Inertia assets)',
        '/favicon.ico' => 'public/',
        '/robots.txt' => 'public/',
        '/demo/*.css|js' => 'public/demo (demo.css, demo.js, hero.js, tokens.css)',
        '/site/*' => 'site/dist',
        '/docs/*' => 'docs/.vitepress/dist (x, x.html, x/index.html)',
    ];

    /** [path, methods, lane that answers, why] for what no lane can render. Order = first match in config/laneshift.php. */
    public const PINNED = [
        ['/lane/php/*', 'any', 'it IS the PHP lane API the session/cache pages compare against'],
        ['/lane/boot', 'GET', 'creates the Laravel session and CSRF token a lane cannot mint'],
        ['/demo/doctor', 'GET', 'needs artisan: runs `php artisan laneshift:doctor`'],
        ['/demo/ops*', 'any', 'needs artisan: `down`/`up`, `laneshift:suggest`, `laneshift:compose`'],
        ['/demo/routes', 'GET', 'needs artisan: `laneshift:proxy` snippets, health fan-out'],
        ['/demo/shadow/data', 'GET', 'needs artisan: `laneshift:shadow:report`'],
        ['/demo/contracts/matrix', 'POST', 'needs artisan: the PHP contract tester (`laneshift:contracts:test`) drives all three lanes'],
        ['/demo/contracts/break', 'POST', 'needs artisan: the PHP differ (`laneshift:contracts:diff`)'],
        ['/demo/inertia/start', 'GET', 'creates the Laravel session a lane cannot mint, then redirects back'],
        ['/demo/livewire/counter', 'GET', 'Livewire renders the component and signs its state for this origin'],
        ['/demo/events', 'GET', 'Eloquent LaneEvent list (JSON)'],
        ['/demo/edge/*', 'any', 'access-log reader and PHP RateLimiter'],
        ['/demo/canary*', 'any', 'Laneshift\Canary (PHP package) and live Redis state'],
        ['/demo/rcache/*', 'any', 'tag invalidation through Laneshift\Cache (PHP package)'],
        ['/demo/console/*', 'any', 'runs `php artisan laneshift:top`'],
        ['/demo/bench', 'GET', 'reads docs/bench/results.json at request time (an exported copy could go stale)'],
        ['/demo/signed', 'GET', 'a redirect to /demo/signed-rust; the lanes export pages, not redirects'],
        ['/demo/crypt', 'GET', 'a redirect to /demo/crypt-rust; same'],
        ['/demo/validation', 'GET', 'a redirect to /demo/validation-rust; same'],
        ['/demo/resources', 'GET', 'a redirect to /demo/resources-rust; same'],
        ['/demo/storage', 'GET', 'a redirect to /demo/rust-storage; same'],
        ['/demo/rust-storage*', 'GET', 'lists and serves files through Laravel Storage'],
        ['/demo/r3/*', 'any', 'the PHP side of the signed, crypt and validation comparisons'],
        ['/storage/*', 'GET', 'Laravel public disk'],
        ['/_inertia/*', 'GET', 'Inertia devtools, part of the PHP adapter'],
        ['/login', 'any', 'validation, flash and auth guard'],
        ['/logout', 'POST', 'auth guard'],
        ['/checkout', 'POST', 'places the order: database, session, cache lock and a queued job'],
        ['/up', 'GET', 'Laravel health route'],
        ['/*', 'POST, PUT, PATCH, DELETE', 'no lane implements writes outside /lane/*; one catch-all pin keeps them on PHP'],
    ];

    /** Paths the cross-lane test fetches (GET, HTML) under every fallback setting. */
    public static function testPaths(): array
    {
        return array_merge(array_keys(self::PAGES), ['/demo/doctor', '/demo/routes', '/demo/ops', '/demo/bench', '/demo/canary', '/shop', '/cart', '/login', '/', '/demo/demo.css', '/demo/demo.js', '/docs/']);
    }

    /** Lanes that implement the exported pages and the native shop. A new runtime joins here once it does. */
    public const IMPLEMENTS = ['rust', 'go'];

    public static function markdown(array $laneProbe = []): string
    {
        $lanes = ['php', ...self::IMPLEMENTS];
        $head = fn (string $first, string $last) => "| $first | ".implode(' | ', $lanes)." | $last |\n|".str_repeat('---|', count($lanes) + substr_count($first, '|') + 2)."\n";
        $yes = str_repeat(' yes |', count($lanes));
        $o = "# Serve matrix\n\nGenerated by `php artisan demo:serve-matrix`; do not edit. Which lanes can answer each demo route when the fallback lane is\n`php`, `rust` or `go` (ARCHITECTURE §29). \"pinned\" routes keep `lane: php` in `config/laneshift.php`, so they answer from PHP\nwhatever the visitor picked; the header badge says why.\n\n";
        $o .= "## Pages (exported shells, parity-tested against PHP)\n\n".$head('Route', 'Why a lane can serve it');
        foreach (self::PAGES as $path => [, $why]) {
            $o .= "| `$path` |$yes $why |\n";
        }
        $o .= "\n## Rendered natively by every lane\n\n".$head('Route', 'Source');
        foreach (['/shop', '/shop/{slug}', '/cart', '/checkout', '/order/{id}'] as $path) {
            $o .= "| `$path` |$yes Blade, maud, html/template (demo/render-pages.md) |\n";
        }
        $o .= "\n## Static pass-through\n\n".$head('Route', 'Source');
        foreach (self::STATIC as $path => $src) {
            $o .= "| `$path` |$yes $src |\n";
        }
        $o .= "\n## Lane-rendered pages (each lane builds them itself)\n\n`/demo/inertia`: Rust and Go serve it as the fallback lane with their own Inertia handlers; its buttons then call `/lane/{rust,go}/inertia*`.\n\n";
        $o .= "\n## Lane APIs (own routes, already mapped to their lane)\n\n`/search*`, `/export/*`, `/api/v2/*`, `/lane/rust/*`, `/lane/go/*`: routed by explicit route-map entries, unaffected by the fallback.\n";
        $o .= "\n## Pinned to PHP\n\n".$head('Route | Methods', 'Why it is pinned');
        foreach (self::PINNED as [$path, $m, $why]) {
            $o .= "| `$path` | $m | yes |".str_repeat(' no |', count(self::IMPLEMENTS))." $why |\n";
        }

        return $o;
    }
}
