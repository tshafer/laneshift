<?php

use Illuminate\Support\Facades\Http;
use Laneshift\Flags;
use Laneshift\Maintenance;

/** Real Redis only: set LANESHIFT_TEST_REDIS=127.0.0.1:6391 (docker run -p 6391:6379 redis:7-alpine). */
function redisAddr(): ?array
{
    [$h, $p] = explode(':', getenv('LANESHIFT_TEST_REDIS') ?: '127.0.0.1:6391') + [1 => 6391];
    $s = @fsockopen($h, (int) $p, $e, $m, 0.3);

    return $s ? [$h, (int) $p] : null;
}

function memoryRedis(): object
{
    return new class
    {
        public array $h = [];

        public function hget($k, $f) { return $this->h[$k][$f] ?? null; }

        public function hset($k, $f, $v) { $this->h[$k][$f] = $v; }

        public function hdel($k, $f) { unset($this->h[$k][$f]); }

        public function hgetall($k) { return $this->h[$k] ?? []; }
    };
}

it('stores flags as JSON fields of one hash', function () {
    $r = memoryRedis();
    $f = new Flags($r);
    expect($f->enabled('x'))->toBeFalse()->and($f->get('x', 'd'))->toBe('d');
    $f->set('new-checkout');
    $f->set('rollout', 25);
    $f->set('off', false);
    expect($f->enabled('new-checkout'))->toBeTrue()->and($f->get('rollout'))->toBe(25)->and($f->enabled('off'))->toBeFalse()
        ->and($r->h['laneshift:flags']['rollout'])->toBe('25')
        ->and(array_keys($f->all()))->toBe(['new-checkout', 'off', 'rollout']);
    $f->forget('rollout');
    expect($f->all())->not->toHaveKey('rollout');
});

it('flags command lists, sets and forgets', function () {
    $this->app->instance(Flags::class, new Flags(memoryRedis()));
    $this->artisan('laneshift:flags list')->expectsOutputToContain('No flags set')->assertSuccessful();
    $this->artisan('laneshift:flags set beta')->assertSuccessful();
    $this->artisan('laneshift:flags set pct 40')->assertSuccessful();
    $this->artisan('laneshift:flags set bad nope')->assertFailed();
    $this->artisan('laneshift:flags list')->expectsOutputToContain('beta')->assertSuccessful();
    $this->artisan('laneshift:flags forget beta')->assertSuccessful();
    expect(app(Flags::class)->all())->toBe(['pct' => 40]);
});

it('decides maintenance like Laravel: except, redirect, status, retry', function () {
    expect(Maintenance::decide('/x', null))->toBeNull()
        ->and(Maintenance::decide('/x', ['status' => 503, 'retry' => 60]))->toBe(['status' => 503, 'headers' => ['Retry-After' => '60']])
        ->and(Maintenance::decide('/__laneshift/health', ['status' => 503]))->toBeNull()
        ->and(Maintenance::decide('/admin/users', ['except' => ['admin/*']]))->toBeNull()
        ->and(Maintenance::decide('/shop', ['except' => ['admin/*'], 'status' => 502, 'refresh' => 5]))->toBe(['status' => 502, 'headers' => ['Refresh' => '5']])
        ->and(Maintenance::decide('/a', ['redirect' => '/down']))->toBe(['status' => 302, 'headers' => ['Location' => '/down']])
        ->and(Maintenance::decide('/down', ['redirect' => '/down']))->toBe(['status' => 503, 'headers' => []]);
});

it('reads the real down file written by artisan down', function () {
    $this->artisan('up');
    expect(Maintenance::payload())->toBeNull();
    $this->artisan('down --retry=30 --status=503');
    expect(Maintenance::payload())->toMatchArray(['retry' => 30, 'status' => 503]);
    $this->artisan('up');
});

/** Builds the scaffolded lane, runs it against real Redis and the real down file, and probes it over HTTP. */
dataset('lane kinds', fn () => array_keys(array_filter([
    'go' => shell_exec('which go'),
    'rust' => getenv('LANESHIFT_SLOW') ? shell_exec('which cargo') : null, // cargo + sqlx-free build, ~10s cold
])));

it('scaffolded lane honors artisan down and shared flags', function (string $kind) {
    if (! ($addr = redisAddr())) {
        $this->markTestSkipped('no redis (set LANESHIFT_TEST_REDIS)');
    }
    config(['database.redis.default' => ['host' => $addr[0], 'port' => $addr[1], 'database' => 5], 'database.redis.options.prefix' => 'lstest_', 'database.redis.client' => 'phpredis']);
    $this->app->forgetInstance(Flags::class);
    $this->app->forgetInstance('redis');
    $flags = app(Flags::class);
    $flags->forget('example');
    $this->artisan('up');
    exec('rm -rf '.escapeshellarg(base_path('lanes')));
    $this->artisan("laneshift:make:lane $kind probe --route=/probe/*")->assertSuccessful();
    $dir = base_path('lanes/probe');
    $target = getenv('CARGO_TARGET_DIR') ?: "$dir/target";
    $bin = $kind === 'go' ? "$dir/probe-bin" : "$target/debug/probe";
    exec($kind === 'go' ? "cd $dir && go build -o probe-bin . 2>&1" : "cd $dir && CARGO_TARGET_DIR=$target cargo build 2>&1", $o, $c);
    expect($c)->toBe(0, implode("\n", $o));
    $sock = stream_socket_server('tcp://127.0.0.1:0');
    $port = (int) explode(':', stream_socket_get_name($sock, false))[1];
    fclose($sock);
    $proc = proc_open([$bin], [1 => ['file', '/dev/null', 'w'], 2 => ['file', '/dev/null', 'w']], $pipes, $dir, [
        'PORT' => (string) $port, 'REDIS_URL' => "redis://$addr[0]:$addr[1]/5", 'REDIS_PREFIX' => 'lstest_',
        'LANESHIFT_DOWN_FILE' => Maintenance::file(), 'LANESHIFT_CONFIG' => '/nonexistent',
    ]);
    try {
        $base = "http://127.0.0.1:$port";
        for ($i = 0; $i < 50 && ! @fsockopen('127.0.0.1', $port); $i++) {
            usleep(100000);
        }
        $get = fn ($p) => Http::withHeaders(['Accept' => 'application/json'])->get($base.$p);
        // up: health + route, flag off then on (written by PHP, read by the lane)
        expect($get('/__laneshift/health')->json())->toMatchArray(['ok' => true, 'lane' => $kind, 'maintenance' => false]);
        expect($get('/probe/x')->json())->toMatchArray(['lane' => $kind, 'flag_example' => false]);
        $flags->set('example', true);
        expect($get('/probe/x')->json('flag_example'))->toBeTrue();
        $flags->set('example', false);
        expect($get('/probe/x')->json('flag_example'))->toBeFalse();
        // down: 503 + Retry-After, health still ok but reports it
        $this->artisan('down --retry=45');
        $r = $get('/probe/x');
        expect($r->status())->toBe(503)->and($r->header('Retry-After'))->toBe('45')->and($r->json('message'))->toBe('Service Unavailable');
        expect($get('/__laneshift/health')->json())->toMatchArray(['ok' => true, 'maintenance' => true]);
        // except paths (set by a custom down file) pass through
        file_put_contents(Maintenance::file(), json_encode(['except' => ['probe/open*'], 'status' => 503]));
        expect($get('/probe/open/1')->status())->toBe(200)->and($get('/probe/closed')->status())->toBe(503);
        $this->artisan('up');
        expect($get('/probe/x')->status())->toBe(200);
    } finally {
        proc_terminate($proc);
        proc_close($proc);
        $flags->forget('example');
        $this->artisan('up');
        exec('rm -rf '.escapeshellarg(base_path('lanes')));
    }
})->with('lane kinds');
