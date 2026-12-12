<?php
// Docs widgets "Canary rollout" / "Response cache": CSRF-free (custom-header guarded, like the Go lane's demoPost) wrappers around the
// existing demo controllers, so a static docs page can drive them with fetch(). Same Redis state the proxy reads.
use App\Http\Controllers\ProxyDemoController;
use App\Http\Controllers\Round3Controller;
use Illuminate\Http\Request;
use Illuminate\Foundation\Http\Middleware\ValidateCsrfToken;
use Illuminate\Support\Facades\Route;

$guard = fn (Request $r) => abort_unless($r->header('X-Laneshift-Demo') === '1', 400, 'missing X-Laneshift-Demo header');

Route::post('/lane/php/widgets/canary/percent', function (Request $r) use ($guard) {
    $guard($r);

    return app(ProxyDemoController::class)->canarySet($r);
})->withoutMiddleware([ValidateCsrfToken::class]);

Route::post('/lane/php/widgets/rcache/product', function (Request $r) use ($guard) {
    $guard($r);

    return app(Round3Controller::class)->updateProduct($r);
})->withoutMiddleware([ValidateCsrfToken::class]);
