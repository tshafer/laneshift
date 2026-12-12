<?php

use App\Http\Middleware\ServedBy;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Request;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        commands: __DIR__.'/../routes/console.php',
        health: '/up',
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->append(ServedBy::class);
        $middleware->trustProxies(at: '*');
        // `php artisan down` writes these into storage/framework/down; lanes honor them too, so the ops page stays usable.
        $middleware->preventRequestsDuringMaintenance(except: ['demo/ops*', 'up', '__laneshift/*']);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(
            fn (Request $request) => $request->is('api/*') || $request->is('lane/*') || $request->expectsJson(),
        );
    })->create();
