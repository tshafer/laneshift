<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Contracts\Differ;
use Laneshift\Contracts\OpenApi;
use Laneshift\Contracts\Reader;
use Symfony\Component\Process\Process;

class ContractsDiffCommand extends Command
{
    protected $signature = 'laneshift:contracts:diff {old? : openapi.json (or its directory)} {new? : openapi.json (or its directory); default = generated from the PHP contracts now} {--git= : take OLD from this git ref (the committed contracts/openapi.json)} {--json}';

    protected $description = 'Report breaking changes between two contract schema versions (exit 1 when there are any)';

    public function handle(): int
    {
        try {
            $old = $this->load($this->argument('old'), $this->option('git'));
            $new = $this->argument('new') ? $this->load($this->argument('new')) : json_decode(json_encode(OpenApi::build(Reader::read((array) config('laneshift')))), true);
        } catch (\RuntimeException|\InvalidArgumentException $e) {
            $this->error($e->getMessage());

            return self::FAILURE;
        }
        $findings = Differ::diff($old, $new);
        if ($this->option('json')) {
            $this->line(json_encode($findings, JSON_UNESCAPED_SLASHES));
        } else {
            foreach ($findings as $f) {
                $tag = ['breaking' => '<error> BREAKING </error>', 'warning' => '<comment> warning </comment>', 'info' => '<info> info </info>'][$f['level']];
                $this->line("$tag {$f['op']}: {$f['message']}");
            }
            $b = count(array_filter($findings, fn ($f) => $f['level'] === 'breaking'));
            $this->line($b ? "<error>$b breaking change(s)</error>" : '<info>No breaking changes</info>');
        }

        return Differ::breaking($findings) ? self::FAILURE : self::SUCCESS;
    }

    private function load(?string $path, ?string $git = null): array
    {
        if ($git) {
            $rel = ltrim(str_replace(rtrim(base_path(), '/'), '', rtrim((string) config('laneshift.contracts.out'), '/')), '/').'/openapi.json';
            $p = new Process(['git', 'show', "$git:./$rel"], base_path());
            $p->run();
            if (! $p->isSuccessful()) {
                throw new \RuntimeException("git show $git:$rel failed: ".trim($p->getErrorOutput()));
            }
            $json = $p->getOutput();
        } else {
            if (! $path) {
                throw new \InvalidArgumentException('Give OLD (a file or directory) or --git=<ref>.');
            }
            $file = is_dir($path) ? rtrim($path, '/').'/openapi.json' : $path;
            if (! is_file($file)) {
                throw new \InvalidArgumentException("No such file: $file");
            }
            $json = file_get_contents($file);
        }
        $doc = json_decode($json, true);
        if (! is_array($doc) || ! isset($doc['openapi'])) {
            throw new \InvalidArgumentException('Not an OpenAPI document'.($path ? ": $path" : ''));
        }

        return $doc;
    }
}
