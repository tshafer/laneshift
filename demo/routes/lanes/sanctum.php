<?php

use App\Http\Controllers\LaneSanctumController;
use Illuminate\Support\Facades\Route;

// The PHP lane of /demo/sanctum (Rust: /lane/rust/tokens + /protected, Go: /lane/go/tokens + /protected).
Route::post('/lane/php/tokens', [LaneSanctumController::class, 'mint']);
Route::get('/lane/php/protected', [LaneSanctumController::class, 'protected']);
Route::view('/demo/sanctum', 'demo.sanctum')->name('demo.sanctum');
