<?php

// Fallback lane (ARCHITECTURE §29), loaded from routes/web.php.
use App\Http\Controllers\ServeAllController;
use Illuminate\Support\Facades\Route;

Route::get('/lane/boot', [ServeAllController::class, 'boot']);
Route::get('/demo/shadow/data', [App\Http\Controllers\DemoController::class, 'shadowData']);

// PHP-pinned fragments of the exported demo pages (artisan output), and the bench file (also served by the lanes).
Route::get('/demo/doctor/data', [App\Http\Controllers\DemoController::class, 'doctorData']);
Route::get('/demo/ops/data', [App\Http\Controllers\DemoController::class, 'opsData']);
Route::get('/demo/routes/data', [App\Http\Controllers\DemoController::class, 'routesData']);
Route::get('/demo/bench/results.json', [App\Http\Controllers\DemoController::class, 'benchResults']);

// Lane lab pages: exported for /lane/rust/lab and /lane/go/round2.
Route::view('/demo/lab-rust', 'demo.lab-rust');
Route::view('/demo/lab-go', 'demo.lab-go');
