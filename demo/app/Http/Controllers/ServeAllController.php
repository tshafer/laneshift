<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;

/** Fallback lane helper. The per-visitor switch is a cookie the proxy reads (site/public/shared/lane-switch.js). */
class ServeAllController extends Controller
{
    /** Lanes cannot mint a Laravel session; they send visitors here once, then back (?booted=1 stops loops). */
    public function boot(Request $request)
    {
        $request->session()->token();
        $next = (string) $request->query('next', '/demo/home');
        $next = preg_match('#^/[A-Za-z0-9/_.\-]*(\?[A-Za-z0-9/_.\-?&=%+]*)?$#', $next) && ! str_starts_with($next, '//') ? $next : '/demo/home';

        return redirect($next.(str_contains($next, '?') ? '&' : '?').'booted=1');
    }
}
