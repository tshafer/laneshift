<?php

use Illuminate\Support\Facades\Artisan;

require __DIR__.'/serve-console.php';

Artisan::command('demo:ping', fn () => $this->info('pong'))->purpose('Sanity check');

// laneshift:export-config plus the keys the package's exporter does not carry yet (rate_limit).
Artisan::command('demo:export-config', function () {
    $this->call('laneshift:export-config');
    $path = storage_path('laneshift/config.json');
    $json = json_decode(file_get_contents($path), true);
    foreach ($json['routes'] as &$exported) {
        foreach (config('laneshift.routes') as $src) {
            if (($src['path'] ?? null) === $exported['path'] && ($src['lane'] ?? null) === $exported['lane'] && isset($src['rate_limit'])) {
                $exported['rate_limit'] = $src['rate_limit'];
            }
        }
    }
    unset($exported);
    if ($rl = config('laneshift.rate_limit')) {
        $json['rate_limit'] = $rl;
    }
    file_put_contents($path.'.tmp', json_encode($json, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES)."\n");
    rename($path.'.tmp', $path);
    $this->info('Added rate_limit to '.$path);
})->purpose('Export the route map for the proxy, including rate limits');
