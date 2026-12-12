<?php

namespace App\Http\Controllers\Widgets;

use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;

class RateLimitController extends Controller
{
    private const MAX = 5;

    private const DECAY = 30;

    private function key(Request $r, string $name = 'demo'): string
    {
        $ip = trim(explode(',', (string) $r->header('X-Forwarded-For'))[0]) ?: $r->server('REMOTE_ADDR');

        return md5($name.$ip);
    }

    public function hit(Request $r)
    {
        $k = $this->key($r);
        $prefix = config('cache.prefix');
        if (RateLimiter::tooManyAttempts($k, self::MAX)) {
            $wait = RateLimiter::availableIn($k);

            return response()->json(['lane' => 'php', 'allowed' => false, 'limit' => self::MAX, 'remaining' => 0, 'retry_after' => $wait, 'redis_key' => $prefix.$k], 429,
                ['X-RateLimit-Limit' => self::MAX, 'X-RateLimit-Remaining' => 0, 'Retry-After' => $wait, 'X-RateLimit-Reset' => time() + $wait]);
        }
        RateLimiter::hit($k, self::DECAY);
        $rem = RateLimiter::remaining($k, self::MAX);

        return response()->json(['lane' => 'php', 'allowed' => true, 'limit' => self::MAX, 'remaining' => $rem, 'retry_after' => null, 'redis_key' => $prefix.$k], 200,
            ['X-RateLimit-Limit' => self::MAX, 'X-RateLimit-Remaining' => $rem]);
    }

    public function clear(Request $r)
    {
        abort_unless($r->header('X-Laneshift-Demo') === '1', 400, 'missing X-Laneshift-Demo header');
        // ?limiter=rust-demo clears the Rust lane's counter too (same Redis, same Laravel key layout); the proxy only routes GET/POST to lanes
        $name = in_array($r->query('limiter'), ['demo', 'rust-demo'], true) ? $r->query('limiter') : 'demo';
        RateLimiter::clear($this->key($r, $name));

        return response()->json(['lane' => 'php', 'cleared' => $name]);
    }
}
