<?php

use Illuminate\Support\Facades\Route;

// The PHP lane (POST /lane/php/tokens, GET /lane/php/protected) is parity's, in widgets/lane-php.php. Page for /demo/sanctum (Rust: /lane/rust/tokens + /protected, Go: /lane/go/tokens + /protected).
Route::view('/demo/sanctum', 'demo.sanctum')->name('demo.sanctum');
