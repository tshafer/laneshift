<?php
// Docs widgets that show the real stack: the PHP side of the Inertia echo, the fallback probe, and the two artisan-only
// generators (suggest, models). The Rust and Go lanes serve /lane/{rust,go}/widgets/inertia and /demo/widgets/probe too.
use App\Http\Controllers\Widgets\InertiaWidget;
use Illuminate\Support\Facades\Process;
use Illuminate\Support\Facades\Route;
use Laneshift\Commands\ModelsCommand;
use Laneshift\Models\Generator;

// No web group: the handler swaps in its own array session and writes nothing.
Route::post('/lane/php/widgets/inertia', fn (\Illuminate\Http\Request $r) => InertiaWidget::run($r))->withoutMiddleware('web')->middleware('throttle:120,1,widgets-inertia');

// Matched by no route in config/laneshift.php, so the fallback lane answers it. ?down=1 makes a Rust or Go lane answer 503.
Route::get('/demo/widgets/probe', fn () => response()->json(['lane' => 'php', 'ok' => true]))->withoutMiddleware('web');

// Package commands are console-only, so run artisan as a process (as /demo/ops does).
Route::get('/lane/php/widgets/suggest', function () {
    $run = Process::path(base_path())->timeout(30)->run([PHP_BINARY, 'artisan', 'laneshift:suggest', '--json', '--no-ansi']);
    abort_unless($run->successful(), 500, 'laneshift:suggest failed');

    return response()->json(['lane' => 'php', 'routes' => json_decode($run->output(), true) ?: []]);
})->middleware('throttle:30,1,widgets-artisan');

Route::get('/lane/php/widgets/models', function () {
    $gen = new Generator(ModelsCommand::discover(config('laneshift.models.paths', [])));

    return response()->json(['lane' => 'php', 'models' => $gen->describe(), 'rust' => $gen->rust(), 'go' => $gen->go(config('laneshift.models.go_package', 'models'))]);
})->middleware('throttle:30,1,widgets-artisan');
