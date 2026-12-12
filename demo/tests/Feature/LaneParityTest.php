<?php

namespace Tests\Feature;

use GuzzleHttp\Cookie\CookieJar;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

/**
 * The switchable pages (demo/render-pages.md) must be the same HTML from /lane/php, /lane/rust and /lane/go.
 * Needs the whole stack (`./run.sh`); skipped when LANESHIFT_URL (default http://localhost:8080) does not answer.
 */
class LaneParityTest extends TestCase
{
    private string $base;

    protected function setUp(): void
    {
        parent::setUp();
        $this->base = rtrim(getenv('LANESHIFT_URL') ?: 'http://localhost:8080', '/');
        if (! @fopen($this->base.'/__laneshift/health', 'r')) {
            $this->markTestSkipped("no stack at {$this->base} (run ./run.sh)");
        }
    }

    private function fetch(CookieJar $jar, string $url)
    {
        return Http::withOptions(['cookies' => $jar])->get($this->base.$url);
    }

    public static function normalize(string $html): string
    {
        $html = preg_replace(['#\s+#', '#> <#', '# >#', '# />#'], [' ', '><', '>', '>'], $html);
        $html = preg_replace('#(name="csrf-token" content=|name="_token" value=)"[^"]*"#', '$1"X"', $html);
        $html = preg_replace('#/lane/(php|rust|go)/#', '/lane/L/', $html);
        $html = preg_replace('#class="(badge|pill) (php|rust|go)"#', 'class="$1 L"', $html);
        $html = preg_replace('#(<a class="pill L" data-lane="[a-z]+" href="[^"]*") aria-current="true"#', '$1', $html);
        $html = preg_replace('#<span class="badge L" id="sb-lane">(php|rust|go)</span>#', '<span class="badge L" id="sb-lane">L</span>', $html);
        $html = preg_replace('#class="badge L">(php|rust|go)</span>#', 'class="badge L">L</span>', $html);
        $html = preg_replace('#Rendered by (Laravel|Rust|Go)#', 'Rendered by L', $html);
        $html = preg_replace('#data-lane="[a-z]+" href="/lane/L/#', 'href="/lane/L/', $html);
        $html = str_replace(['&#39;', '&#x27;'], '&#039;', $html);

        return trim($html);
    }

    public function test_pages_render_identically_in_every_lane(): void
    {
        $jar = new CookieJar;
        $shop = $this->fetch($jar, '/shop')->body();           // starts the shared session
        preg_match('#name="csrf-token" content="([^"]+)"#', $shop, $t);
        preg_match('#/shop/([a-z0-9-]+)"#', $shop, $slug);
        preg_match('#href="/shop\?tag=([^"]+)"#', $shop, $tag);
        $pages = ['/shop', '/shop?page=2', '/shop?q=lamp', '/shop?tag='.($tag[1] ?? 'x'), '/shop?tag='.($tag[1] ?? 'x').'&q=o', '/shop/'.$slug[1], '/cart', '/checkout', '/order/1'];

        $check = function (string $page) use ($jar) {
            $out = [];
            foreach (['php', 'rust', 'go'] as $l) {
                $r = $this->fetch($jar, "/lane/$l$page");
                $this->assertSame(200, $r->status(), "$l $page");
                $this->assertSame($l, $r->header('X-Served-By'), "$l $page served by");
                $this->assertMatchesRegularExpression('/^render;dur=\d+(\.\d+)?(, |$)/', $r->header('Server-Timing'), "$l $page Server-Timing");
                $this->assertStringContainsString('no-store', $r->header('Cache-Control'), "$l $page cache");
                $out[$l] = self::normalize($r->body());
            }
            $this->assertSame($out['php'], $out['rust'], "rust differs from php on $page");
            $this->assertSame($out['php'], $out['go'], "go differs from php on $page");
        };
        foreach ($pages as $p) {
            $check($p);
        }

        // a filled cart, same session
        Http::withOptions(['cookies' => $jar])->withHeaders(['Referer' => $this->base.'/lane/php/shop'])->asForm()->withoutRedirecting()->post($this->base.'/cart/add', ['_token' => $t[1], 'product_id' => 1]);
        Http::withOptions(['cookies' => $jar])->withHeaders(['Referer' => $this->base.'/lane/php/shop'])->asForm()->withoutRedirecting()->post($this->base.'/cart/add', ['_token' => $t[1], 'product_id' => 2]);
        $check('/cart');
        $check('/checkout');
        $check('/shop');
    }
}
