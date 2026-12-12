<?php

use Illuminate\Routing\RouteCollection;
use Laneshift\LaneshiftServiceProvider;

it('answers the health contract for the PHP lane, also while the app is down', function () {
    $this->getJson('/__laneshift/health')->assertOk()->assertExactJson(['ok' => true, 'lane' => 'php', 'maintenance' => false]);

    $this->artisan('down')->assertSuccessful();
    try {
        $this->getJson('/__laneshift/health')->assertOk()->assertJson(['maintenance' => true]);
    } finally {
        $this->artisan('up');
    }
});

it('lets an app route replace it', function () {
    app('router')->get('/__laneshift/health', fn () => ['mine' => true]);
    $this->getJson('/__laneshift/health')->assertExactJson(['mine' => true]);
});

it('can be turned off', function () {
    config(['laneshift.health_route' => false]);
    app('router')->setRoutes(new RouteCollection);
    (new LaneshiftServiceProvider(app()))->boot();
    $this->getJson('/__laneshift/health')->assertNotFound();
});
