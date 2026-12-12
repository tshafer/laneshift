<?php

use App\Http\Controllers\LaneInfoController;
use Illuminate\Support\Facades\Route;

// One "what does this lane see" endpoint per lane (same shape in rust and go): the pages that are about the proxy
// (route map, console, doctor, ops, edge) ask every lane and show each lane's own answer.
Route::get('/lane/php/info', LaneInfoController::class);

