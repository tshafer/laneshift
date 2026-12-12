<?php
// Round-3 cross-language fixture (signed URLs, Crypt, Hash, validation, resources/pagination).
// Drives REAL Illuminate code. Usage: php round3.php '<json command>'; LARAVEL_VENDOR points at a composer vendor dir.
namespace {

$vendor = getenv('LARAVEL_VENDOR') ?: __DIR__ . '/vendor';
require $vendor . '/autoload.php';

use Illuminate\Container\Container;
use Illuminate\Encryption\Encrypter;
use Illuminate\Http\Request;
use Illuminate\Routing\RouteCollection;
use Illuminate\Routing\Route;
use Illuminate\Routing\UrlGenerator;
use Illuminate\Support\Carbon;

$cmd = json_decode($argv[1], true, 512, JSON_BIGINT_AS_STRING);
$container = new Container();
Container::setInstance($container);

function keyOf(string $appKey): string {
    return str_starts_with($appKey, 'base64:') ? base64_decode(substr($appKey, 7)) : $appKey;
}
function out($v) { echo json_encode($v, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION); exit(0); }

function urlGen(array $cmd): UrlGenerator {
    $routes = new RouteCollection();
    $r = new Route(['GET'], 'dl/{id}', fn () => 'x');
    $r->name('dl');
    $routes->add($r);
    $routes->refreshNameLookups();
    $gen = new UrlGenerator($routes, Request::create('http://shop.test/'));
    $keys = array_map('keyOf', $cmd['keys']);
    $gen->setKeyResolver(fn () => $keys);
    return $gen;
}

switch ($cmd['op']) {
    case 'signed_make':
        $gen = urlGen($cmd);
        $params = ['id' => $cmd['id']] + ($cmd['params'] ?? []);
        $exp = isset($cmd['expires']) ? Carbon::createFromTimestamp($cmd['expires']) : null;
        out(['url' => $gen->signedRoute('dl', $params, $exp, $cmd['absolute'] ?? true)]);
    case 'signed_check':
        $gen = urlGen($cmd);
        Carbon::setTestNow(isset($cmd['now']) ? Carbon::createFromTimestamp($cmd['now']) : null);
        $req = Request::create($cmd['url']);
        $abs = ! ($cmd['relative'] ?? false);
        $ignore = $cmd['ignore'] ?? [];
        out(['valid' => $gen->hasValidSignature($req, $abs, $ignore), 'correct' => $gen->hasCorrectSignature($req, $abs, $ignore)]);
    case 'crypt_encrypt':
        $e = new Encrypter(keyOf($cmd['key']), $cmd['cipher']);
        out(['payload' => $cmd['serialize'] ? $e->encrypt($cmd['value'], true) : $e->encryptString($cmd['value'])]);
    case 'crypt_decrypt':
        $e = new Encrypter(keyOf($cmd['key']), $cmd['cipher']);
        if (! empty($cmd['previous'])) $e->previousKeys(array_map('keyOf', $cmd['previous']));
        try {
            out(['value' => $cmd['serialize'] ? $e->decrypt($cmd['payload'], true) : $e->decryptString($cmd['payload'])]);
        } catch (\Throwable $t) { out(['error' => get_class($t)]); }
    case 'hash_make':
        $h = $cmd['algo'] === 'argon2id' ? new \Illuminate\Hashing\Argon2IdHasher(['memory' => 1024, 'time' => 2, 'threads' => 1]) : new \Illuminate\Hashing\BcryptHasher(['rounds' => $cmd['cost'] ?? 4]);
        out(['hash' => $h->make($cmd['plain'])]);
    case 'hash_check':
        out(['ok' => password_verify($cmd['plain'], $cmd['hash'])]);
    case 'hash_needs_rehash':
        $h = new \Illuminate\Hashing\BcryptHasher(['rounds' => $cmd['cost'], 'verify' => false]);
        out(['needs' => $h->needsRehash($cmd['hash'])]);
}
fwrite(STDERR, "unknown op {$cmd['op']}\n");
exit(2);
}
