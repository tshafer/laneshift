<?php

namespace Tests\Feature;

use Tests\TestCase;

class WidgetGeneratorsTest extends TestCase
{
    public function test_generators_answer_with_real_output_and_write_nothing(): void
    {
        $this->postJson('/lane/php/widgets/compose', ['listen' => '0.0.0.0:8080', 'local' => true, 'lanes' => ['go' => ['port' => 7002]]])
            ->assertOk()->assertJsonStructure(['files' => ['docker-compose.laneshift.yml', 'docker/go.Dockerfile']]);
        $this->postJson('/lane/php/widgets/proxy', ['listen' => '127.0.0.1:8080', 'routes' => [['path' => '/search*', 'lane' => 'rust']], 'test' => ['method' => 'GET', 'path' => '/search']])
            ->assertOk()->assertJsonPath('match', ['rule' => 0, 'lane' => 'rust']);
        $this->getJson('/lane/php/widgets/contracts?edit=rename')->assertOk()->assertJsonPath('breaking', true);
        $this->getJson('/lane/php/widgets/contracts?edit=pristine')->assertOk()->assertJsonPath('breaking', false);
        $this->getJson('/lane/php/widgets/contracts?edit=../../x')->assertStatus(422);
        $this->postJson('/lane/php/widgets/flags', ['name' => 'x', 'lane' => 'go', 'ids' => ['1', '2'], 'flag' => ['enabled' => true, 'percentage' => 100, 'users' => [], 'lanes' => []]])
            ->assertOk()->assertJsonPath('on', [true, true]);
        $this->postJson('/lane/php/widgets/maintenance', ['path' => '/s3', 'cookie' => 'none', 'payload' => ['secret' => 's3']])->assertOk()->assertJsonPath('status', 302);
        $run = $this->postJson('/lane/php/widgets/make-lane', ['kind' => 'go', 'name' => 'widgetdry', 'route' => '/widgetdry/*'])->assertOk()->assertJsonPath('exit', 0);
        $this->assertStringContainsString('nothing written', $run->json('output'));
        $this->assertDirectoryDoesNotExist(base_path('lanes/widgetdry'));
    }
}
