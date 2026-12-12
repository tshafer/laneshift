<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Top;
use Symfony\Component\Console\Helper\Table;
use Symfony\Component\Console\Output\BufferedOutput;

class TopCommand extends Command
{
    protected $signature = 'laneshift:top {--once : Print one snapshot and exit} {--interval=1 : Seconds between refreshes} {--url= : Stats URL (default http://<laneshift.proxy.listen>/__laneshift/stats)} {--token= : Bearer token (default laneshift.console.token)}';

    protected $description = 'Live terminal table of the proxy console: lanes, routes, canary, cache and shadow stats';

    public function handle(): int
    {
        $url = $this->option('url') ?: 'http://'.config('laneshift.proxy.listen', '127.0.0.1:8080').'/__laneshift/stats';
        $token = $this->option('token') ?: config('laneshift.console.token');
        while (true) {
            try {
                $out = $this->render(Top::fetch($url, $token), $url);
            } catch (\Throwable $e) {
                $this->error($e->getMessage());
                if ($this->option('once')) {
                    return self::FAILURE;
                }
                $out = $e->getMessage()."\n";
            }
            $this->option('once') || $this->output->write("\033[H\033[2J");
            foreach (explode("\n", rtrim($out)) as $line) {
                $this->line($line);
            }
            if ($this->option('once')) {
                return self::SUCCESS;
            }
            sleep(max(1, (int) $this->option('interval')));
        }
    }

    private function render(array $stats, string $url): string
    {
        $buf = new BufferedOutput;
        $buf->writeln("laneshift top  $url  uptime ".Top::uptime($stats)."\n");
        foreach ([Top::lanes($stats), Top::routes($stats)] as [$head, $rows]) {
            (new Table($buf))->setHeaders($head)->setRows($rows ?: [array_fill(0, count($head), '-')])->render();
            $buf->writeln('');
        }

        return $buf->fetch();
    }
}
