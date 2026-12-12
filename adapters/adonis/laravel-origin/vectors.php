<?php
// Writes ../testdata/laravel-fixtures.json with real Illuminate code. Needs redis (db 14).
require __DIR__ . '/boot.php';

use Illuminate\Cookie\CookieValuePrefix;
use Illuminate\Encryption\Encrypter;
use Illuminate\Session\Store;

$keys = ['current' => random_bytes(32), 'old' => random_bytes(32), 'unknown' => random_bytes(32)];
$id = str_repeat('a1B2c3D4e5', 4);
$token = str_repeat('t0K3n', 8);
$cookie = fn (string $key, string $cipher, string $name, string $value) => rawurlencode(
    (new Encrypter($keys[$key], $cipher))->encrypt(CookieValuePrefix::create($name, $keys[$key]) . $value, false)
);

$guard = 'login_web_' . sha1('Illuminate\\Auth\\SessionGuard');
$data = ['_token' => $token, $guard => 42, 'name' => 'Zoë 🚀', 'nested' => ['a' => [1, 2, 3], 'b' => [true, null, 1.5]],
    'object' => (object) ['public' => 'yes']];

$stored = [];
foreach (['php', 'json'] as $serialization) {
    $handler = new \Illuminate\Session\CacheBasedSessionHandler(cache_repository(), 5);
    $store = new Store('laravel_session', $handler, $id, $serialization);
    $store->put($data);
    $store->save();
    // the exact bytes in redis
    $stored[$serialization]['redis'] = redis_manager()->connection()->get(CACHE_PREFIX . $id);
    $file = tempnam(sys_get_temp_dir(), 'ls');
    $db = database($file);
    $handler = new \Illuminate\Session\DatabaseSessionHandler($db->getConnection(), 'sessions', 120);
    $store = new Store('laravel_session', $handler, $id, $serialization);
    $store->put($data);
    $store->save();
    $stored[$serialization]['row'] = (array) $db->getConnection()->table('sessions')->first();
    unlink($file);
}
redis_manager()->connection()->del(CACHE_PREFIX . $id);

$cacheValues = ['int' => 7, 'float' => 1.5, 'string' => 'héllo "x";', 'list' => ['a', 'b'], 'map' => ['n' => null, 't' => true, '5' => 'five']];
$cache = [];
foreach ($cacheValues as $name => $value) {
    cache_repository()->put("vector-$name", $value, 60);
    $cache[$name] = ['value' => $value, 'raw' => (string) redis_manager()->connection()->get(CACHE_PREFIX . "vector-$name")];
    cache_repository()->forget("vector-$name");
}

$good = $cookie('current', 'AES-256-CBC', 'laravel_session', $id);
file_put_contents(__DIR__ . '/../testdata/laravel-fixtures.json', json_encode([
    'keys' => array_map(fn ($k) => 'base64:' . base64_encode($k), $keys),
    'sessionId' => $id,
    'token' => $token,
    'data' => $data,
    'cookies' => [
        'cbc' => $good,
        'gcm' => $cookie('current', 'AES-256-GCM', 'laravel_session', $id),
        'oldKey' => $cookie('old', 'AES-256-CBC', 'laravel_session', $id),
        'unknownKey' => $cookie('unknown', 'AES-256-CBC', 'laravel_session', $id),
        'otherName' => $cookie('current', 'AES-256-CBC', 'other_cookie', $id),
        'xsrf' => $cookie('current', 'AES-256-CBC', 'XSRF-TOKEN', $token),
    ],
    'stored' => $stored,
    'cache' => $cache,
], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n");
echo "written\n";
