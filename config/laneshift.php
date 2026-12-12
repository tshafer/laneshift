<?php

return [
    'lanes' => [
        'rust' => ['url' => env('LANESHIFT_RUST_URL', 'http://127.0.0.1:7001')],
        'go' => ['url' => env('LANESHIFT_GO_URL', 'http://127.0.0.1:7002')],
    ],

    // First match wins; PHP is the fallback. `*` matches any chars including `/`.
    'routes' => [
        // ['path' => '/search*', 'lane' => 'rust'],
        // ['path' => '/export/*', 'lane' => 'go', 'methods' => ['GET', 'POST']],
        // ['path' => '/api/v2/*', 'lane' => 'rust', 'shadow' => true],
    ],

    'shadow' => [
        'sample' => 0.1,
        'report' => storage_path('laneshift/shadow.jsonl'),
    ],

    // --- PHP-side only (not read by lanes) ---
    'php' => ['url' => env('LANESHIFT_PHP_URL', 'http://127.0.0.1:8000')],

    // Where the proxy listens in `laneshift:dev` and in generated snippets.
    'proxy' => [
        'listen' => env('LANESHIFT_LISTEN', '127.0.0.1:8080'),
    ],

    // `laneshift:dev` runs these (name => [command, cwd]) next to `artisan serve`.
    'dev' => [
        'lanes' => [
            'rust' => ['command' => 'cargo run', 'cwd' => base_path('lanes/rust')],
            'go' => ['command' => 'go run .', 'cwd' => base_path('lanes/go')],
        ],
        'proxy' => ['command' => 'laneshift-proxy -config {config} -listen {listen} -php {php}', 'cwd' => base_path()],
    ],

    // Feature flags shared with the lanes live in this Laravel cache store (null = default); must be Redis for lanes to see them.
    'flags' => ['store' => env('LANESHIFT_FLAGS_STORE')],

    // Proxy console (ARCHITECTURE §23). `token` is exported for the proxy and used by laneshift:top; null = loopback only.
    'console' => ['token' => env('LANESHIFT_CONSOLE_TOKEN')],

    // laneshift:suggest skips routes whose path (no leading /) matches any of these regexes.
    'suggest' => ['ignore' => []],

    'models' => [
        'paths' => [app_path('Models')],
        'rust' => base_path('lanes/rust/src/models.rs'),
        'go' => base_path('lanes/go/models/models.go'),
        'go_package' => 'models',
    ],
];
