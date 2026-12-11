<?php

it('summarizes shadow diffs', function () {
    $f = storage_path('laneshift/shadow.jsonl');
    file_put_contents($f, implode("\n", [
        json_encode(['route' => '/api/v2/*', 'lane_status' => 200, 'php_status' => 200, 'body_match' => true, 'lane_ms' => 5, 'php_ms' => 40]),
        json_encode(['route' => '/api/v2/*', 'lane_status' => 200, 'php_status' => 500, 'body_match' => false, 'lane_ms' => 7, 'php_ms' => 60]),
        'garbage',
        json_encode(['path' => '/x', 'status_match' => true, 'body_match' => true, 'lane_ms' => 1, 'php_ms' => 2]),
    ]));
    $this->artisan('laneshift:shadow:report --json')->expectsOutputToContain('"diffs":2')->assertSuccessful();
    $this->artisan('laneshift:shadow:report')->expectsOutputToContain('2 diff(s)')->assertSuccessful();
    $this->artisan('laneshift:shadow:report --fail-on-diff')->assertFailed();
});

it('fails when the report is missing', function () {
    $this->artisan('laneshift:shadow:report')->assertFailed();
});
