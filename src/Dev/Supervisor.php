<?php

namespace Laneshift\Dev;

use Symfony\Component\Process\Process;

/** Runs named shell commands and multiplexes their output as `[name] line`. */
class Supervisor
{
    /** @var array<string, Process> */
    private array $procs = [];

    private array $partial = [];

    private bool $stop = false;

    /** @param callable(string):void $write */
    public function __construct(private $write) {}

    public function add(string $name, string $command, ?string $cwd = null, array $env = []): void
    {
        // exec so stop() signals the real server, not an intermediate sh (skipped for compound commands)
        if (! preg_match('/[;&|]/', $command)) {
            $command = 'exec '.$command;
        }
        $p = Process::fromShellCommandline($command, $cwd && is_dir($cwd) ? $cwd : null, $env ?: null, null, null);
        $this->procs[$name] = $p;
    }

    public function stop(): void
    {
        $this->stop = true;
    }

    /** Blocks until every process exits or stop() is called. Returns name => exit code. */
    public function run(): array
    {
        foreach ($this->procs as $name => $p) {
            $p->start();
        }
        while (! $this->stop && array_filter($this->procs, fn ($p) => $p->isRunning())) {
            $this->drain();
            usleep(50_000);
        }
        // taken before stopping: once a parent dies its children are reparented and can't be found
        $children = $this->descendants(array_filter(array_map(fn ($p) => $p->getPid(), $this->procs)));
        foreach ($this->procs as $p) {
            if ($p->isRunning()) {
                $p->stop(3);
            }
        }
        // `go run` and friends do not pass the signal on, and would keep their port
        if ($children) {
            exec('kill '.implode(' ', $children).' 2>/dev/null');
        }
        $this->drain(true);

        return array_map(fn ($p) => $p->getExitCode(), $this->procs);
    }

    /** @return int[] every process below the given ones; none on Windows */
    private function descendants(array $pids): array
    {
        if (PHP_OS_FAMILY === 'Windows' || ! $pids) {
            return [];
        }
        exec('ps -A -o pid=,ppid=', $rows);
        $tree = [];
        foreach ($rows as $row) {
            [$pid, $parent] = array_map('intval', preg_split('/\s+/', trim($row)));
            $tree[$parent][] = $pid;
        }
        $found = [];
        for ($queue = array_values($pids); $queue;) {
            foreach ($tree[array_shift($queue)] ?? [] as $child) {
                $found[] = $queue[] = $child;
            }
        }

        return $found;
    }

    private function drain(bool $final = false): void
    {
        foreach ($this->procs as $name => $p) {
            $this->emit($name, $p->getIncrementalOutput());
            $this->emit($name, $p->getIncrementalErrorOutput(), 'err');
            if ($final) {
                foreach ($this->partial[$name] ?? [] as $k => $rest) {
                    if ($rest !== '') {
                        ($this->write)($this->line($name, $rest));
                    }
                }
                $this->partial[$name] = [];
            }
        }
    }

    private function emit(string $name, string $chunk, string $stream = 'out'): void
    {
        if ($chunk === '') {
            return;
        }
        $buf = ($this->partial[$name][$stream] ?? '').$chunk;
        $lines = explode("\n", $buf);
        $this->partial[$name][$stream] = array_pop($lines);
        foreach ($lines as $l) {
            ($this->write)($this->line($name, rtrim($l, "\r")));
        }
    }

    private function line(string $name, string $l): string
    {
        return sprintf('[%s] %s', $name, $l);
    }
}
