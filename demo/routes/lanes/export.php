<?php

use App\Http\Controllers\LaneExportController;
use Illuminate\Support\Facades\Route;

Route::get('/lane/php/export/products.csv', [LaneExportController::class, 'csv']);
Route::get('/lane/php/export/products.json', [LaneExportController::class, 'json']);
