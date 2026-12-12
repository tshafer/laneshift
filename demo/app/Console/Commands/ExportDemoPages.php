<?php

namespace App\Console\Commands;

use App\Support\DemoMenu;
use Illuminate\Console\Command;

/** php artisan demo:pages-export  ->  site/public/shared/demo-pages.json (static hosts: docs, site). The demo itself serves it live. */
class ExportDemoPages extends Command
{
    protected $signature = 'demo:pages-export';

    protected $description = 'Write site/public/shared/demo-pages.json from config/demo-pages.php';

    public function handle(): int
    {
        $file = base_path('../site/public/shared/demo-pages.json');
        file_put_contents($file, json_encode(DemoMenu::data(), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE)."\n");
        $this->info("wrote $file");

        return 0;
    }
}
