<?php
// Docs widget "Shadow diff lab": the last lines of the proxy's real shadow report (config('laneshift.shadow.report')), optionally one request id.
use Illuminate\Http\Request;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Facades\Route;

Route::get('/lane/php/widgets/shadow/report', function (Request $r) {
    $path = config('laneshift.shadow.report');
    $lines = File::exists($path) ? array_slice(file($path, FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES), -300) : [];
    $rows = array_values(array_filter(array_map(fn ($l) => json_decode($l, true), $lines)));
    if ($id = $r->query('request_id')) {
        $rows = array_values(array_filter($rows, fn ($x) => ($x['request_id'] ?? null) === $id));
    }

    return response()->json(['lines' => array_slice(array_reverse($rows), 0, 40), 'total' => count($rows)]);
});
