<?php

use App\Http\Controllers\LaneBroadcastController;
use Illuminate\Support\Facades\Route;

// /lane/php/broadcast{,/auth,/log} belong to the parity loopback (widgets/lane-php.php); these are the real signed sender.
// php is a Pusher *sender* only (no WebSocket server); `receiver` = rust|go picks the lane whose receiver is signed to.
Route::post('/lane/php/broadcast/signed', [LaneBroadcastController::class, 'send']);
Route::post('/lane/php/broadcast/signed/auth', [LaneBroadcastController::class, 'auth']);
Route::get('/lane/php/broadcast/signed/log', [LaneBroadcastController::class, 'log']);
