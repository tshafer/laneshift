<?php

return [
    'lanes' => [
        'rust' => ['url' => env('LANE_RUST_URL', 'http://127.0.0.1:7001')],
        'go' => ['url' => env('LANE_GO_URL', 'http://127.0.0.1:7002')],
    ],

    // First match wins; PHP is the fallback.
    'routes' => [
        ['path' => '/search*', 'lane' => 'rust'],
        // Edge rate limit, enforced by the proxy against the same Redis keys Laravel's RateLimiter uses
        // (5 requests per 20 s per client IP). See the "Edge" demo page.
        ['path' => '/lane/rust/ping', 'lane' => 'rust', 'rate_limit' => ['max' => 5, 'window' => 20]],
        ['path' => '/lane/rust/*', 'lane' => 'rust', 'methods' => ['GET', 'POST']],
        ['path' => '/export/*', 'lane' => 'go', 'methods' => ['GET', 'POST']],
        // Response cache (feature 22): the Go lane tags this response; ForgetTag on the Storage page invalidates it.
        ['path' => '/lane/go/tagged', 'lane' => 'go', 'methods' => ['GET'], 'cache' => ['ttl' => 60]],
        ['path' => '/lane/go/*', 'lane' => 'go', 'methods' => ['GET', 'POST']],
        // Shadowed: Rust answers, the proxy replays to PHP and diffs.
        ['path' => '/api/v2/*', 'lane' => 'rust', 'shadow' => true],
    ],

    // Read by the proxy (ARCHITECTURE.md §11). Redis URL and cache prefix default to $REDIS_URL / $CACHE_PREFIX.
    'rate_limit' => [
        'redis' => 'redis://127.0.0.1:'.env('REDIS_PORT', 6379).'/'.env('REDIS_CACHE_DB', 0),
        'prefix' => env('CACHE_PREFIX', 'laneshift_demo_cache_'),
    ],

    'shadow' => [
        'sample' => 1.0, // demo: shadow every GET
        'report' => storage_path('laneshift/shadow.jsonl'),
    ],

    // laneshift:suggest: don't suggest the demo's own showcase pages and lane endpoints.
    'suggest' => ['ignore' => ['#^(demo|lane|docs|login|logout)(/|$)#']],
];
