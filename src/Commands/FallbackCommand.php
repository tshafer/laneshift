<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Fallback;
use Laneshift\RouteMap;

class FallbackCommand extends Command
{
    protected $signature = 'laneshift:fallback {lane? : a lane name (php or a configured lane) to serve every unmatched request, or "status"} {--clear : drop the live override, config applies}';

    protected $description = 'Show or change the lane that serves every request no route matches (live, the proxy picks it up within a second)';

    public function handle(RouteMap $map, Fallback $fallback): int
    {
        if ($errors = $map->validate()) {
            array_map($this->error(...), $errors);

            return self::FAILURE;
        }
        $lane = $this->argument('lane');
        try {
            if ($this->option('clear')) {
                $fallback->clear();
            } elseif ($lane !== null && $lane !== 'status') {
                $fallback->set($map, $lane);
            }
            $live = $fallback->live();
        } catch (\Throwable $e) {
            $this->error($e->getMessage());

            return self::FAILURE;
        }
        $this->info('fallback lane: '.$fallback->effective($map).' (config '.$map->fallbackLane().', live '.($live ?? 'not set').')');
        $pins = array_filter($map->routes(), fn ($r) => $r['lane'] === 'php');
        $this->line(count($pins).' route(s) pinned to php; failover: '.($map->config['fallback_failover'] ?? 'off'));

        return self::SUCCESS;
    }
}
