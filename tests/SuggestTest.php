<?php

use Illuminate\Support\Facades\Route;

beforeEach(function () {
    Route::middleware('web')->group(function () {
        Route::get('/reports/{id}', fn () => 'r');
        Route::post('/orders', fn () => 'o');
        Route::get('/about', fn () => 'a');
    });
    Route::get('/feed', fn () => 'f');
    Route::get('/search', fn () => 's');          // already mapped to rust by TestCase
    Route::middleware('auth')->get('/account', fn () => 'x');
});

function suggest(): array
{
    $code = Illuminate\Support\Facades\Artisan::call('laneshift:suggest', ['--json' => true], $out = new Symfony\Component\Console\Output\BufferedOutput);
    expect($code)->toBe(0);

    return collect(json_decode($out->fetch(), true))->keyBy('route')->all();
}

it('ranks read-only stateless routes above writes and skips mapped routes', function () {
    $r = suggest();
    expect($r)->not->toHaveKey('/search')->and($r)->not->toHaveKey('/__laneshift/health');
    expect($r['/feed']['safe'])->toBeGreaterThan($r['/reports/{id}']['safe'])   // no session/csrf middleware
        ->and($r['/reports/{id}']['safe'])->toBeGreaterThan($r['/orders']['safe'])
        ->and($r['/orders']['why'])->toContain('writes (POST)')
        ->and($r['/account']['why'])->toContain('needs auth')
        ->and($r['/feed']['value'])->toBeGreaterThan($r['/about']['value']);  // name hint
    expect(array_key_first($r))->toBe('/feed');
});

it('uses shadow data: latency raises value, diffs lower safety', function () {
    $f = storage_path('laneshift/shadow.jsonl');
    $line = fn ($path, $ms, $ok = true) => json_encode(['path' => $path, 'route' => '/x/*', 'status_match' => $ok, 'body_match' => $ok,
        'primary' => ['lane' => 'rust', 'status' => 200, 'ms' => 2], 'shadow' => ['lane' => 'php', 'status' => 200, 'ms' => $ms]]);
    file_put_contents($f, implode("\n", [$line('/reports/1', 400), $line('/reports/2', 380), $line('/feed', 5), $line('/feed', 6, false)]));
    $base = suggest();
    expect($base['/reports/{id}']['value'])->toBeGreaterThan($base['/feed']['value'])
        ->and($base['/reports/{id}']['why'])->toContain('2 shadowed, php p95 400ms')
        ->and($base['/feed']['why'])->toContain('1 shadow diff(s)');
});

it('prints a table', function () {
    // not $this->artisan(): its mocked output would swallow the nested route:list run
    expect(Illuminate\Support\Facades\Artisan::call('laneshift:suggest', ['--limit' => 3], $out = new Symfony\Component\Console\Output\BufferedOutput))->toBe(0);
    expect($out->fetch())->toContain('GET /feed', 'score');
});

it('skips routes matching suggest.ignore', function () {
    config(['laneshift.suggest.ignore' => ['#^feed$#']]);
    expect(suggest())->not->toHaveKey('/feed')->toHaveKey('/about');
});
