<?php

use App\Http\Controllers\LaneInfoController;
use Illuminate\Support\Facades\Route;

// One "what does this lane see" endpoint per lane (same shape in rust and go): the pages that are about the proxy
// (route map, console, doctor, ops, edge) ask every lane and show each lane's own answer.
Route::get('/lane/php/info', LaneInfoController::class);

// Same shape as /lane/{rust,go}/trace: the trace context the proxy forwarded to this lane.
Route::get('/lane/php/trace', function (\Illuminate\Http\Request $r) {
    $tp = (string) $r->header('traceparent');
    $p = explode('-', $tp) + [null, null, null, null];
    return response()->json(['lane' => 'php', 'request_id' => $r->header('X-Request-Id'), 'trace_id' => $p[1], 'parent_span_id' => $p[2],
        'traceparent' => $tp ?: null, 'sampled' => ($p[3] ?? '') === '01', 'incoming_traceparent' => $tp ?: null]);
});
