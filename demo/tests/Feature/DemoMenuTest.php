<?php

namespace Tests\Feature;

use App\Support\DemoMenu;
use Tests\TestCase;

class DemoMenuTest extends TestCase
{
    public function test_exported_json_is_fresh(): void
    {
        $file = base_path('../site/public/shared/demo-pages.json');
        $this->assertSame(DemoMenu::data(), json_decode(file_get_contents($file), true), 'run: php artisan demo:pages-export');
    }

    public function test_every_page_has_a_unique_key_known_group_and_icon(): void
    {
        $d = DemoMenu::data();
        $groups = array_column($d['groups'], 'key');
        $sprite = file_get_contents(base_path('../site/public/art/demo-iso.svg'));
        $keys = array_column($d['pages'], 'key');
        $this->assertSame($keys, array_unique($keys));
        foreach (config('demo-pages.pages') as $p) {
            $this->assertContains($p['group'], $groups);
            $this->assertStringContainsString('id="dmi-'.$p['key'].'"', $sprite, 'run: node scripts/art/demo-iso.mjs');
        }
        foreach ($d['start'] as $k) {
            $this->assertContains($k, $keys);
        }
    }

    public function test_hub_and_menu_json_render(): void
    {
        $this->get('/demo/home')->assertOk()->assertSee('Start here', false)->assertDontSee('subbar', false);
        $this->get('/shared/demo-pages.json')->assertOk()->assertJsonPath('pages.0.key', 'routes');
    }
}
