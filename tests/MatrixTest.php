<?php

use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;
use Laneshift\RouteMap;

class MatrixController
{
    public function page() { return view('x'); }

    public function json() { return ['ok' => true]; }
}

it('says which route can run where and why not', function () {
    config(['laneshift.lanes.node' => ['url' => 'http://127.0.0.1:7003']]);
    app()->forgetInstance(RouteMap::class);
    Route::get('/page', [MatrixController::class, 'page']);
    Route::get('/api/v2/users/{id}', [MatrixController::class, 'json']);
    Route::get('/api/v2/page', [MatrixController::class, 'page']); // shadowed on rust but renders Blade

    expect(Artisan::call('laneshift:matrix --json'))->toBe(0);
    $by = collect(json_decode(Artisan::output(), true))->keyBy('path');

    expect($by['/page']['lanes'])->toBe(['php' => 'live', 'rust' => 'rewrite: Blade/view rendering', 'go' => 'rewrite: Blade/view rendering', 'node' => 'rewrite: Blade/view rendering'])
        ->and($by['/api/v2/users/{id}']['lanes'])->toBe(['php' => 'shadow', 'rust' => 'live', 'go' => 'port', 'node' => 'port'])
        ->and($by['/api/v2/page']['lanes']['rust'])->toBe('BROKEN rewrite: Blade/view rendering')
        ->and($by['/search*']['lanes']['php'])->toBe('no: app has no such route');
});

it('accepts any lane name, any-to-any canary, shadow_lane and failover', function () {
    $lanes = ['rust' => ['url' => 'http://a'], 'rails' => ['url' => 'http://b']];
    $map = new RouteMap(['lanes' => $lanes, 'fallback_lane' => 'rails', 'fallback_failover' => 'rust', 'routes' => [
        ['path' => '/x', 'lane' => 'rust', 'shadow' => true, 'shadow_lane' => 'rails', 'canary' => ['percent' => 5, 'lane' => 'rails']],
    ]]);
    expect($map->validate())->toBe([])->and($map->export()['routes'][0]['shadow_lane'])->toBe('rails');
    $bad = new RouteMap(['lanes' => $lanes, 'fallback_failover' => 'go', 'routes' => [['path' => '/x', 'lane' => 'rust', 'shadow_lane' => 'go']]]);
    expect($bad->validate())->toHaveCount(2);
});
