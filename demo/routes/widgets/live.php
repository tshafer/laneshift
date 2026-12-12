<?php
// Docs widgets that show the real stack: the PHP side of the Inertia echo, the fallback probe, and the two artisan-only
// generators (suggest, models). The Rust and Go lanes serve /lane/{rust,go}/widgets/inertia and /demo/widgets/probe too.
use App\Http\Controllers\Widgets\InertiaWidget;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;
use Laneshift\Commands\ModelsCommand;
use Laneshift\Models\Generator;

// No web group: the handler swaps in its own array session and writes nothing.
Route::post('/lane/php/widgets/inertia', fn (\Illuminate\Http\Request $r) => InertiaWidget::run($r))->withoutMiddleware('web')->middleware('throttle:120,1');

// Matched by no route in config/laneshift.php, so the fallback lane answers it. ?down=1 makes a Rust or Go lane answer 503.
Route::get('/demo/widgets/probe', fn () => response()->json(['lane' => 'php', 'ok' => true]))->withoutMiddleware('web');

Route::get('/lane/php/widgets/suggest', function () {
    Artisan::call('laneshift:suggest', ['--json' => true]);

    return response()->json(['lane' => 'php', 'routes' => json_decode(Artisan::output(), true) ?: []]);
})->middleware('throttle:30,1');

Route::get('/lane/php/widgets/models', function () {
    $gen = new Generator(ModelsCommand::discover(config('laneshift.models.paths', [])));

    return response()->json(['lane' => 'php', 'models' => $gen->describe(), 'rust' => $gen->rust(), 'go' => $gen->go(config('laneshift.models.go_package', 'models'))]);
})->middleware('throttle:30,1');
