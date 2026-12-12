<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

/** Tags every PHP response so demo pages can show which lane really answered. */
class ServedBy
{
    public function handle(Request $request, Closure $next)
    {
        $response = $next($request);
        $response->headers->set('X-Served-By', 'php');

        return $response;
    }
}
