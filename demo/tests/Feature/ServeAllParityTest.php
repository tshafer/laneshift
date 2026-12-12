<?php

namespace Tests\Feature;

use App\Support\ServeMatrix;
use GuzzleHttp\Cookie\CookieJar;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

/**
 * Fetches every lane-servable route through the running stack under each fallback setting (php, rust, go) and compares
 * status, X-Laneshift-Lane and normalized HTML with what PHP answers. Needs the stack from demo/run.sh; skipped otherwise.
 *   LANESHIFT_TEST_BASE=http://127.0.0.1:8080 php artisan test --filter=ServeAllParityTest
 */
class ServeAllParityTest extends TestCase
{
    private string $base;

    protected function setUp(): void
    {
        parent::setUp();
        if (! getenv("LANESHIFT_TEST_SERVEALL")) {
            $this->markTestSkipped("switches the live stack's fallback lane (and shares Redis with every stack); run with LANESHIFT_TEST_SERVEALL=1 and a private stack");
        }
        $this->base = rtrim(getenv('LANESHIFT_TEST_BASE') ?: 'http://127.0.0.1:8080', '/');
        try {
            Http::timeout(2)->get($this->base.'/__laneshift/fallback')->throw();
        } catch (\Throwable) {
            $this->markTestSkipped("no laneshift stack at {$this->base} (start demo/run.sh)");
        }
    }

    private function norm(string $h): string
    {
        $h = preg_replace('#(name="csrf-token" content=")[^"]*#', '$1X', $h);
        $h = preg_replace('#(name="_token" value=")[^"]*#', '$1X', $h);
        $h = preg_replace('#class="badge (php|rust|go)" id="sb-lane">(php|rust|go)<#', 'class="badge L" id="sb-lane">L<', $h);
        $h = preg_replace('/\s+/', ' ', $h);

        return preg_replace('/>\s+</', '><', trim($h));
    }

    private function switchTo(string $lane, CookieJar $jar): void
    {
        $page = Http::withOptions(['cookies' => $jar])->get($this->base.'/demo/home');
        preg_match('#name="csrf-token" content="([^"]+)"#', $page->body(), $m);
        Http::withOptions(['cookies' => $jar])->withHeaders(['X-CSRF-TOKEN' => $m[1] ?? '', 'Accept' => 'application/json'])
            ->post($this->base.'/demo/serve-all', ['lane' => $lane])->throw();
        for ($i = 0; $i < 30; $i++) { // the proxy polls Redis once a second
            if (Http::get($this->base.'/__laneshift/fallback')->json('lane') === $lane) {
                return;
            }
            usleep(200000);
        }
        $this->fail("proxy never switched to $lane");
    }

    private function login(CookieJar $jar): void
    {
        $form = Http::withOptions(['cookies' => $jar])->get($this->base.'/login');
        preg_match('#name="_token" value="([^"]+)"#', $form->body(), $m);
        Http::withOptions(['cookies' => $jar])->asForm()->post($this->base.'/login', ['_token' => $m[1] ?? '', 'email' => 'demo@example.com', 'password' => 'password']);
    }

    /** @return array<string, array{int, string, string}> path => [status, lane header, body] */
    private function fetchAll(CookieJar $jar): array
    {
        $out = [];
        foreach (ServeMatrix::testPaths() as $path) {
            $r = Http::withOptions(['cookies' => $jar])->get($this->base.$path);
            $out[$path] = [$r->status(), $r->header('X-Laneshift-Lane'), $r->body()];
        }

        return $out;
    }

    public function test_every_route_matches_php_under_each_fallback(): void
    {
        $guest = new CookieJar;
        $user = new CookieJar;
        $this->switchTo('php', $guest);
        $this->login($user);
        $baseline = ['guest' => $this->fetchAll($guest), 'user' => $this->fetchAll($user)];
        $servable = array_merge(array_keys(ServeMatrix::PAGES), ['/demo/bench/results.json', '/', '/demo/demo.css', '/demo/demo.js', '/docs/']);

        foreach (['rust', 'go'] as $lane) {
            $this->switchTo($lane, $guest);
            foreach (['guest' => $guest, 'user' => $user] as $who => $jar) {
                foreach ($this->fetchAll($jar) as $path => [$status, $served, $body]) {
                    [$bStatus, , $bBody] = $baseline[$who][$path];
                    $want = in_array($path, $servable, true) ? $lane : 'php';
                    $this->assertSame($want, $served, "$lane/$who $path: X-Laneshift-Lane");
                    $this->assertSame($bStatus, $status, "$lane/$who $path: status");
                    if (in_array($path, $servable, true)) {
                        $html = (bool) preg_match('#^/demo/[^.]*$#', $path); // exported pages: compare normalized; assets, site, docs: byte for byte
                        $this->assertTrue($html ? $this->norm($bBody) === $this->norm($body) : $bBody === $body, "$lane/$who $path: body differs from PHP");
                    }
                }
            }
        }
        $this->switchTo('php', $guest);
    }
}
