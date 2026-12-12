<?php
// Docs widget "Rate limit lab": the PHP side of the shared `demo` limiter (5 per 30 s per client IP, key md5('demo'.ip) like Laravel's named limiter,
// the same key lane-go uses, so php and go hit one Redis counter). CSRF is replaced by the custom header, like the Go lane's demoPost.
use App\Http\Controllers\Widgets\RateLimitController;
use Illuminate\Foundation\Http\Middleware\ValidateCsrfToken;
use Illuminate\Support\Facades\Route;

Route::get('/lane/php/widgets/limited', [RateLimitController::class, 'hit']);
Route::delete('/lane/php/widgets/limited', [RateLimitController::class, 'clear'])->withoutMiddleware([ValidateCsrfToken::class]);
