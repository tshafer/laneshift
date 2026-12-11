<?php

use Laneshift\Proxy\Generator;
use Laneshift\RouteMap;

it('generates caddy rules', function () {
    $o = Generator::caddy(app(RouteMap::class), '127.0.0.1:8080');
    expect($o)->toContain('path /search*')->toContain('method GET POST')->toContain('reverse_proxy 127.0.0.1:7002')
        ->toContain('X-Laneshift-Lane rust')->toContain("handle {\n\t\treverse_proxy 127.0.0.1:8000");
});

it('generates nginx config that nginx accepts', function () {
    $conf = Generator::nginx(app(RouteMap::class), '127.0.0.1:8080');
    expect($conf)->toContain('~^[A-Z]+:/search.*$"')->toContain('~^(GET|POST):/export/.*$"');
    if (! ($bin = trim((string) shell_exec('which nginx')))) {
        $this->markTestSkipped('nginx not installed');
    }
    $dir = $this->tmp.'/nginx';
    @mkdir($dir.'/logs', 0775, true);
    file_put_contents("$dir/laneshift.conf", $conf);
    file_put_contents("$dir/nginx.conf", "pid $dir/n.pid;\nerror_log $dir/e.log;\nevents {}\nhttp { access_log off;\n  client_body_temp_path $dir; proxy_temp_path $dir; fastcgi_temp_path $dir; uwsgi_temp_path $dir; scgi_temp_path $dir;\n  include $dir/laneshift.conf; }\n");
    exec("$bin -t -c $dir/nginx.conf 2>&1", $out, $code);
    expect($code)->toBe(0, implode("\n", $out));
});

it('generates traefik rules in route order', function () {
    $o = Generator::traefik(app(RouteMap::class));
    expect($o)->toContain('PathRegexp(`^/search.*$`)')->toContain('Method(`GET`, `POST`)')->toContain('priority: 1')
        ->and(strpos($o, 'lane0'))->toBeLessThan(strpos($o, 'lane1'));
});

it('prints and writes snippets via the command', function () {
    $this->artisan('laneshift:proxy caddy')->expectsOutputToContain('handle @lane0')->assertSuccessful();
    $this->artisan('laneshift:proxy nginx --write')->assertSuccessful();
    expect(file_exists(storage_path('laneshift/proxy/laneshift.nginx.conf')))->toBeTrue();
    $this->artisan('laneshift:proxy haproxy')->assertFailed();
});
