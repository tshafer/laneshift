<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Redis;

/**
 * Demo for the proxy's canary rollout (§21): PHP writes the same Redis hash the proxy reads.
 */
class ProxyDemoController extends Controller
{
    private const CANARY_PATH = '/demo/canary-live/hit';

    /** `<prefix>laneshift:canary:<md5("METHODS|path")>` with sorted upper-case methods joined by ",". */
    private function canaryKey(): string
    {
        $route = collect(config('laneshift.routes'))->first(fn ($r) => ($r['path'] ?? null) === self::CANARY_PATH);
        $methods = array_map('strtoupper', $route['methods'] ?? ['GET']);
        sort($methods);

        return $this->prefix().'laneshift:canary:'.md5(implode(',', $methods).'|'.self::CANARY_PATH);
    }

    private function prefix(): string
    {
        return (string) config('laneshift.rate_limit.prefix', config('cache.prefix'));
    }

    private function redis()
    {
        return Redis::connection('cache');
    }

    public function canary()
    {
        $route = collect(config('laneshift.routes'))->first(fn ($r) => ($r['path'] ?? null) === self::CANARY_PATH);

        return view('demo.canary-live', ['canary' => $route['canary'] ?? null, 'path' => self::CANARY_PATH]);
    }

    public function canaryState()
    {
        $h = $this->redis()->hgetall($this->canaryKey()) ?: [];

        return response()->json(['key' => $this->canaryKey(), 'state' => $h ?: null]);
    }

    /** Set the live percent and clear a previous rollback, exactly what an operator (or deploy script) would do. */
    public function canarySet(Request $request)
    {
        $percent = max(0, min(100, (int) $request->input('percent', 0)));
        $key = $this->canaryKey();
        $this->redis()->hmset($key, ['percent' => $percent, 'updated_at' => time()]);
        $this->redis()->hdel($key, 'rolled_back_at', 'reason');

        return $this->canaryState();
    }
}
