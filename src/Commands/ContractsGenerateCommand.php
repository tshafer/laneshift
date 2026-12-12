<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use InvalidArgumentException;
use Laneshift\Contracts\Generator;
use Laneshift\Contracts\Reader;

class ContractsGenerateCommand extends Command
{
    protected $signature = 'laneshift:contracts:generate {--check : Write nothing; exit 1 when a generated file is stale}';

    protected $description = 'Generate OpenAPI/JSON Schema, Rust, Go and PHP request classes from the #[Contract] classes';

    public function handle(): int
    {
        try {
            $config = (array) config('laneshift');
            $files = Generator::files(Reader::read($config), $config);
        } catch (InvalidArgumentException $e) {
            $this->error($e->getMessage());

            return self::FAILURE;
        }
        $check = (bool) $this->option('check');
        $r = Generator::sync($files, ! $check);
        foreach ($r['stale'] as $path) {
            $this->line(($check ? '<error>stale</error> ' : '<info>wrote</info> ').self::rel($path));
        }
        if (! $r['stale']) {
            $this->info(count($files).' generated files up to date');
        } elseif ($check) {
            $this->error('Generated files are stale; run `php artisan laneshift:contracts:generate` and commit the result.');

            return self::FAILURE;
        }

        return self::SUCCESS;
    }

    private static function rel(string $p): string
    {
        $b = rtrim(base_path(), '/').'/';

        return str_starts_with($p, $b) ? substr($p, strlen($b)) : $p;
    }
}
