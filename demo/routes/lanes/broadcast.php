<?php

use App\Http\Controllers\LaneBroadcastController;
use Illuminate\Support\Facades\Route;

// php is a Pusher *sender* only (no WebSocket server); `receiver` = rust|go picks the lane whose receiver is signed to.
Route::post('/lane/php/broadcast', [LaneBroadcastController::class, 'send']);
Route::post('/lane/php/broadcast/auth', [LaneBroadcastController::class, 'auth']);
Route::get('/lane/php/broadcast/log', [LaneBroadcastController::class, 'log']);
