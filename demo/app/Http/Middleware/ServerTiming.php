<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

/** `Server-Timing: render;dur=<ms>` (request start to response ready) and no caching, for the switchable pages. */
class ServerTiming
{
    public function handle(Request $request, Closure $next)
    {
        $response = $next($request);
        $ms = (microtime(true) - (defined('LARAVEL_START') ? LARAVEL_START : $request->server('REQUEST_TIME_FLOAT'))) * 1000;
        $response->headers->set('Server-Timing', sprintf('render;dur=%.2f', $ms));
        $response->headers->set('Cache-Control', 'no-store');

        return $response;
    }
}
