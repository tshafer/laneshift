<?php

use App\Http\Controllers\LaneController;
use Illuminate\Support\Facades\Route;

// The proxy replays a shadowed GET to PHP on the same path, so every shadowed prefix needs its php twin.
Route::get('/api/v3/products', [LaneController::class, 'apiProducts']);
// PHP as the answering lane (the control the page compares the shadowed lanes against; nothing replays it).
Route::get('/lane/php/api/products', [LaneController::class, 'apiProducts']);
