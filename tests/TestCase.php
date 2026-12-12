<?php

namespace Laneshift\Tests;

use Laneshift\LaneshiftServiceProvider;
use Orchestra\Testbench\TestCase as Base;

abstract class TestCase extends Base
{
    protected function getPackageProviders($app): array
    {
        return [LaneshiftServiceProvider::class];
    }

    protected function defineEnvironment($app): void
    {
        $app['config']->set('app.key', 'base64:'.base64_encode(random_bytes(32)));
        $app['config']->set('database.default', 'testing');
        $app['config']->set('session.driver', 'database');
        $app['config']->set('laneshift.routes', [
            ['path' => '/search*', 'lane' => 'rust'],
            ['path' => '/export/*', 'lane' => 'go', 'methods' => ['get', 'POST']],
            ['path' => '/api/v2/*', 'lane' => 'rust', 'shadow' => true],
        ]);
        $app['config']->set('laneshift.shadow.report', storage_path('laneshift/shadow.jsonl'));
        $app['config']->set('laneshift.models.rust', storage_path('laneshift/out/models.rs'));
        $app['config']->set('laneshift.models.go', storage_path('laneshift/out/models.go'));
        $app['config']->set('laneshift.models.paths', [__DIR__.'/Fixtures']);
        $app['config']->set('laneshift.contracts', [
            'paths' => [__DIR__.'/Fixtures/Contracts'], 'out' => storage_path('laneshift/contracts'),
            'rust' => storage_path('laneshift/contracts/contracts.rs'), 'go' => storage_path('laneshift/contracts/go/contracts.go'),
            'go_package' => 'contracts', 'php' => storage_path('laneshift/contracts/php'), 'php_namespace' => 'T\\Requests', 'serve' => true,
        ]);
    }

    protected function setUp(): void
    {
        parent::setUp();
        $this->tmp = storage_path('laneshift');
        @mkdir($this->tmp, 0775, true);
    }

    protected function tearDown(): void
    {
        exec('rm -rf '.escapeshellarg($this->tmp));
        parent::tearDown();
    }

    protected string $tmp;
}
