<?php

namespace Laneshift\Commands;

use Illuminate\Console\Command;
use Laneshift\Flags;

class FlagsCommand extends Command
{
    protected $signature = 'laneshift:flags {action=list : list|set|forget} {name?} {value=true : JSON value, e.g. true, false, 25, "beta"}';

    protected $description = 'List or change the feature flags shared with the Rust and Go lanes (Redis)';

    public function handle(Flags $flags): int
    {
        $name = $this->argument('name');
        switch ($this->argument('action')) {
            case 'list':
                $rows = array_map(fn ($k, $v) => [$k, json_encode($v)], array_keys($all = $flags->all()), $all);
                $rows ? $this->table(['flag', 'value'], $rows) : $this->line('No flags set.');

                return self::SUCCESS;
            case 'set':
            case 'forget':
                if (! $name) {
                    $this->error('Name required.');

                    return self::FAILURE;
                }
                if ($this->argument('action') === 'forget') {
                    $flags->forget($name);
                } else {
                    $value = json_decode($this->argument('value'), true, 512, JSON_INVALID_UTF8_SUBSTITUTE);
                    if ($value === null && strtolower($this->argument('value')) !== 'null') {
                        $this->error('Value must be JSON (true, false, 25, "text").');

                        return self::FAILURE;
                    }
                    $flags->set($name, $value);
                }
                $this->info("{$this->argument('action')} $name");

                return self::SUCCESS;
        }
        $this->error('Action must be list, set or forget.');

        return self::FAILURE;
    }
}
