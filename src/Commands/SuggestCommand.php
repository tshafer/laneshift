<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\RouteMap;
use Laneshift\Shadow\Report;
use Laneshift\Suggest\Ranker;
use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\BufferedOutput;

class SuggestCommand extends Command
{
    protected $signature = 'laneshift:suggest {--limit=15} {--json : Machine-readable output} {--file= : Shadow report file}';

    protected $description = 'Rank the app\'s routes by how safe and valuable they are to move to a lane';

    public function handle(RouteMap $map): int
    {
        $this->getApplication()->find('route:list')->run(new ArrayInput(['--json' => true]), $buffer = new BufferedOutput);
        $routes = json_decode($buffer->fetch(), true);
        if (! is_array($routes)) {
            $this->error('Could not read route:list --json: '.substr($buffer->fetch(), 0, 300));

            return self::FAILURE;
        }
        $ranked = array_slice(Ranker::rank($routes, $map, Report::entries($this->option('file') ?: (string) config('laneshift.shadow.report')), (array) config('laneshift.suggest.ignore', [])), 0, (int) $this->option('limit'));
        if ($this->option('json')) {
            $this->line(json_encode($ranked, JSON_UNESCAPED_SLASHES));

            return self::SUCCESS;
        }
        $this->table(['score', 'safe', 'value', 'route', 'why'], array_map(fn ($r) => [$r['score'], $r['safe'], $r['value'], $r['methods'].' '.$r['route'], implode(', ', $r['why'])], $ranked));
        $this->line('Next: add a route to config/laneshift.php with `shadow => true`, then re-run after traffic.');

        return self::SUCCESS;
    }
}
