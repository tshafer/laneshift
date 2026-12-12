<?php

// Fallback lane (ARCHITECTURE §29), loaded from routes/web.php.
use App\Http\Controllers\ServeAllController;
use Illuminate\Support\Facades\Route;

Route::post('/demo/serve-all', [ServeAllController::class, 'set']);
Route::get('/lane/boot', [ServeAllController::class, 'boot']);
Route::get('/demo/shadow/data', [App\Http\Controllers\DemoController::class, 'shadowData']);
