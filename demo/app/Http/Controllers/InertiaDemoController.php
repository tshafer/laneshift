<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;
use Inertia\Inertia;

/** The PHP lane of /demo/inertia. Items live in Redis under one key that the Rust and Go lanes read and write too. */
class InertiaDemoController extends Controller
{
    private const KEY = 'demo:inertia:items';

    public static function items(): array
    {
        return json_decode((string) Cache::get(self::KEY), true) ?: [];
    }

    public function index(Request $request)
    {
        $t = hrtime(true);
        $items = self::items();

        return Inertia::render('Demo/Items', [
            'lane' => 'php',
            'base' => $this->base($request),
            'items' => $items,
            'total' => count($items),
            'server_time' => fn () => now()->toIso8601String(),
            'stats' => Inertia::defer(fn () => ['by_lane' => array_count_values(array_column($items, 'lane')) ?: (object) []]),
            'old' => (object) ($request->session()->get('_old_input') ?: []),
            'served_ms' => round((hrtime(true) - $t) / 1e6, 2),
        ]);
    }

    public function store(Request $request)
    {
        $data = $request->validate(['name' => 'required|string|min:3|max:40', 'qty' => 'required|integer|between:1,99']);
        $items = self::items();
        $items[] = ['id' => count($items) + 1, 'name' => $data['name'], 'qty' => (int) $data['qty'], 'lane' => 'php'];
        Cache::put(self::KEY, json_encode(array_slice($items, -20)), 300);
        Inertia::flash('toast', "Added {$data['name']} (php lane)");

        return redirect($this->base($request));
    }

    /** /lane/php/inertia is the same page, lane-prefixed like the Rust and Go ones. */
    private function base(Request $request): string
    {
        return str_starts_with($request->path(), 'lane/php/') ? '/lane/php/inertia' : '/demo/inertia';
    }

    /** Lanes cannot create a session; they send visitors here once, then back. */
    public function start(Request $request)
    {
        $to = (string) $request->query('to', '/demo/inertia');
        $request->session()->put('inertia_demo', true);

        return redirect(str_starts_with($to, '/') && ! str_starts_with($to, '//') ? $to : '/demo/inertia');
    }
}
