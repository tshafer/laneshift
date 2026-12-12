<?php
// A real Laravel 12 app in one file: the origin the Rails lane is tested against (vectors and live).
// Run with `php -S 127.0.0.1:PORT app.php`; APP_BASE is a scratch directory it may write to.
require __DIR__.'/vendor/autoload.php';

use Illuminate\Auth\GenericUser;
use Illuminate\Foundation\Application;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Route;

$base = getenv('APP_BASE');
foreach (['bootstrap/cache', 'config', 'storage/framework/views', 'storage/logs'] as $d) {
    @mkdir("$base/$d", 0700, true);
}
is_file("$base/composer.json") || file_put_contents("$base/composer.json", '{"autoload":{"psr-4":{"App\\\\":"app/"}}}');

$app = Application::configure(basePath: $base)
    ->withRouting(using: fn () => Route::middleware('web')->group(function () {
        $me = fn () => session()->get(Auth::guard()->getName());
        Route::get('/__laneshift/health', fn () => ['ok' => true, 'lane' => 'php']);
        Route::get('/login', function (Request $r) {
            Auth::login(new GenericUser(['id' => (int) $r->query('user', '7'), 'password' => 'x']));

            return ['token' => csrf_token()];
        });
        Route::get('/errors', fn () => redirect('/api/whoami')->withErrors(['name' => 'required'])->with('note', 'Zoë'));
        Route::get('/api/whoami', fn () => ['lane' => 'php', 'user' => $me()]);
        Route::post('/api/visit', fn () => ['lane' => 'php', 'user' => $me()]);
    }))
    ->withMiddleware(fn () => null)
    ->withExceptions(fn () => null)
    ->booting(fn () => config([
        'app.cipher' => getenv('APP_CIPHER') ?: 'AES-256-CBC',
        'auth.providers.users' => ['driver' => 'database', 'table' => 'users'], // no model class needed
    ]))
    ->create();
$app->useStoragePath("$base/storage");
$app->handleRequest(Request::capture());
