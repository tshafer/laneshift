<?php

use Laneshift\Dev\Supervisor;

it('multiplexes output from several processes with prefixes', function () {
    $lines = [];
    $s = new Supervisor(function ($l) use (&$lines) { $lines[] = $l; });
    $s->add('a', 'echo one; echo two; sleep 0.2; echo three');
    $s->add('b', 'echo "$X" >&2; printf partial', null, ['X' => 'err-line']);
    $s->add('c', 'sh -c "exit 3"');
    $codes = $s->run();
    expect($codes)->toBe(['a' => 0, 'b' => 0, 'c' => 3])
        ->and($lines)->toContain('[a] one', '[a] two', '[a] three', '[b] err-line', '[b] partial');
});

it('stop() terminates long-running processes', function () {
    $s = new Supervisor(fn () => null);
    $s->add('x', 'sleep 30');
    $s->stop();
    $t = microtime(true);
    $s->run();
    expect(microtime(true) - $t)->toBeLessThan(5);
});

it('dev command runs lane commands with PORT and exits when all exit', function () {
    $out = $this->tmp.'/dev.txt';
    config([
        'laneshift.dev.lanes.rust' => ['command' => 'echo rust-port=$PORT lane=$LANESHIFT_LANE', 'cwd' => $this->tmp],
        'laneshift.dev.lanes.go' => ['command' => 'echo go-port=$PORT', 'cwd' => $this->tmp],
        'laneshift.dev.proxy' => ['command' => 'echo proxy {config} {listen} {php}', 'cwd' => $this->tmp],
    ]);
    $this->artisan('laneshift:dev --no-serve')
        ->expectsOutputToContain('[rust] rust-port=7001 lane=rust')
        ->expectsOutputToContain('[go] go-port=7002')
        ->expectsOutputToContain('[proxy] proxy')
        ->assertSuccessful();
    expect(file_exists(storage_path('laneshift/config.json')))->toBeTrue();
});

it('install publishes config and scaffolds lanes', function () {
    $paths = [config_path('laneshift.php'), base_path('lanes/rust/Cargo.toml'), base_path('lanes/rust/src/main.rs'), base_path('lanes/go/go.mod'), base_path('lanes/go/main.go')];
    exec('rm -rf '.escapeshellarg(base_path('lanes')).' '.escapeshellarg(config_path('laneshift.php')));
    $this->artisan('laneshift:install')->assertSuccessful();
    foreach ($paths as $p) {
        expect(file_exists($p))->toBeTrue($p);
    }
    $this->artisan('laneshift:install')->expectsOutputToContain('skip')->assertSuccessful();
    exec('rm -rf '.escapeshellarg(base_path('lanes')).' '.escapeshellarg(config_path('laneshift.php')));
});
