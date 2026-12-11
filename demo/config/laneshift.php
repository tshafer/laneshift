<?php

return [
    'lanes' => [
        'rust' => ['url' => env('LANE_RUST_URL', 'http://127.0.0.1:7001')],
        'go' => ['url' => env('LANE_GO_URL', 'http://127.0.0.1:7002')],
    ],

    // First match wins; PHP is the fallback.
    'routes' => [
        ['path' => '/search*', 'lane' => 'rust'],
        ['path' => '/lane/rust/*', 'lane' => 'rust', 'methods' => ['GET', 'POST']],
        ['path' => '/export/*', 'lane' => 'go', 'methods' => ['GET', 'POST']],
        ['path' => '/lane/go/*', 'lane' => 'go', 'methods' => ['GET', 'POST']],
        // Shadowed: Rust answers, the proxy replays to PHP and diffs.
        ['path' => '/api/v2/*', 'lane' => 'rust', 'shadow' => true],
    ],

    'shadow' => [
        'sample' => 1.0, // demo: shadow every GET
        'report' => storage_path('laneshift/shadow.jsonl'),
    ],
];
