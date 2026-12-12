<?php
// A tiny Laravel-session origin for `php -S`: it alone logs users in (session-write).
require __DIR__ . '/boot.php';

use Illuminate\Cookie\CookieValuePrefix;
use Illuminate\Encryption\Encrypter;
use Illuminate\Session\Store;

$path = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);
function reply(array $body, int $status = 200): never
{
    http_response_code($status);
    header('Content-Type: application/json');
    echo json_encode($body);
    exit;
}
if ($path === '/__laneshift/health') {
    reply(['ok' => true, 'lane' => 'php']);
}

$encrypter = new Encrypter(app_key(), 'AES-256-CBC');
$set = fn (string $name, string $value) => setcookie(
    $name,
    $encrypter->encrypt(CookieValuePrefix::create($name, app_key()) . $value, false),
    ['path' => '/', 'httponly' => $name !== 'XSRF-TOKEN', 'samesite' => 'Lax'],
);
$session = new Store('laravel_session', session_handler(), null);
if (isset($_COOKIE['laravel_session'])) {
    $plain = $encrypter->decrypt($_COOKIE['laravel_session'], false);
    $session->setId(CookieValuePrefix::remove($plain));
}
$session->start();
$guard = 'login_web_' . sha1('Illuminate\\Auth\\SessionGuard');

if ($path === '/login' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    $session->migrate(true);
    $session->put($guard, 42);
    $session->put('name', 'Zoë 🚀'); // multibyte: PHP string lengths are bytes
} elseif (preg_match('~^/cache/([\w-]+)$~', $path, $m)) {
    // The origin's own implementation of the route the AdonisJS lane can take over.
    if ($session->get($guard) === null) {
        reply(['lane' => 'php', 'message' => 'Unauthenticated.'], 401);
    }
    if ($_SERVER['REQUEST_METHOD'] === 'POST') {
        if (! hash_equals($session->token(), $_SERVER['HTTP_X_CSRF_TOKEN'] ?? '')) {
            reply(['lane' => 'php', 'message' => 'CSRF token mismatch.'], 419);
        }
        cache_repository()->put($m[1], $_POST['value'] ?? '', 300);
        reply(['lane' => 'php', 'ok' => true]);
    }
    reply(['lane' => 'php', 'value' => cache_repository()->get($m[1])]);
} elseif ($path === '/logout' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    if (! hash_equals($session->token(), $_SERVER['HTTP_X_CSRF_TOKEN'] ?? '')) {
        reply(['lane' => 'php', 'message' => 'CSRF token mismatch.'], 419);
    }
    $session->invalidate();
    $session->regenerateToken();
}
$session->save();
$set('laravel_session', $session->getId());
$set('XSRF-TOKEN', $session->token());
reply(['lane' => 'php', 'userId' => $session->get($guard) === null ? null : (string) $session->get($guard), 'csrfToken' => $session->token()]);
