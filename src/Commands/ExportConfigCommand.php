<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\RouteMap;

class ExportConfigCommand extends Command
{
    protected $signature = 'laneshift:export-config {--path= : Output file (default storage/laneshift/config.json)}';

    protected $description = 'Write the route map as JSON for the Rust/Go lanes and the proxy';

    public function handle(RouteMap $map): int
    {
        if ($errors = $map->validate()) {
            foreach ($errors as $e) {
                $this->error($e);
            }

            return self::FAILURE;
        }
        $path = $this->option('path') ?: self::defaultPath();
        @mkdir(dirname($path), 0775, true);
        file_put_contents($path, $map->exportJson());
        $this->info("Wrote $path");

        return self::SUCCESS;
    }

    public static function defaultPath(): string
    {
        return storage_path('laneshift/config.json');
    }
}
