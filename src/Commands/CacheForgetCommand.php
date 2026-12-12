<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Cache;

class CacheForgetCommand extends Command
{
    protected $signature = 'laneshift:cache:forget {--tag= : Forget every cached response carrying this tag} {--all : Forget the whole proxy response cache}';

    protected $description = 'Invalidate the edge response cache (proxy + lanes) by tag or entirely';

    public function handle(): int
    {
        if (! $this->option('tag') xor $this->option('all')) {
            $this->error('Give exactly one of --tag=<name> or --all.');

            return self::FAILURE;
        }
        try {
            $n = $this->option('all') ? Cache::forgetAll() : Cache::forgetTag($this->option('tag'));
        } catch (\Throwable $e) {
            $this->error($e->getMessage());

            return self::FAILURE;
        }
        $this->info($this->option('all') ? "Removed $n keys." : "Forgot tag '{$this->option('tag')}': $n cached responses removed.");

        return self::SUCCESS;
    }
}
