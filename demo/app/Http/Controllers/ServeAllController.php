<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Laneshift\Fallback;
use Laneshift\RouteMap;

/** The "Serve everything with: php | rust | go" switch and its small PHP-pinned helpers. */
class ServeAllController extends Controller
{
    public function set(Request $request, Fallback $fallback, RouteMap $map)
    {
        $lane = $request->validate(['lane' => 'required|in:php,rust,go'])['lane'];
        $fallback->set($map, $lane);

        return response()->json(['lane' => $lane, 'configured' => $map->fallbackLane()]);
    }

    /** Lanes cannot mint a Laravel session; they send visitors here once, then back (?booted=1 stops loops). */
    public function boot(Request $request)
    {
        $request->session()->token();
        $next = (string) $request->query('next', '/demo/home');
        $next = preg_match('#^/[A-Za-z0-9/_.\-]*(\?[A-Za-z0-9/_.\-?&=%+]*)?$#', $next) && ! str_starts_with($next, '//') ? $next : '/demo/home';

        return redirect($next.(str_contains($next, '?') ? '&' : '?').'booted=1');
    }
}
