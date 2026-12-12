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
    $keys = $cmd['keys']; // RoutingServiceProvider hands over config('app.key') as is, no base64 decoding
    $gen->setKeyResolver(fn () => $keys);
    return $gen;
}

function validatorFor(array $cmd) {
    global $vendor, $container;
    $loader = new \Illuminate\Translation\ArrayLoader();
    $loader->addMessages('en', 'validation', require $vendor . '/laravel/framework/src/Illuminate/Translation/lang/en/validation.php');
    $factory = new \Illuminate\Validation\Factory(new \Illuminate\Translation\Translator($loader, 'en'), $container);
    if (! empty($cmd['db'])) {
        $cap = new \Illuminate\Database\Capsule\Manager($container);
        $cap->addConnection(['driver' => 'sqlite', 'database' => $cmd['db']]);
        $factory->setPresenceVerifier(new \Illuminate\Validation\DatabasePresenceVerifier($cap->getDatabaseManager()));
    }
    $rules = [];
    foreach ($cmd['rules'] as [$f, $r]) { $rules[$f] = $r; }
    return $factory->make($cmd['data'], $rules, $cmd['messages'] ?? [], $cmd['attributes'] ?? []);
}

function resourceJson(array $cmd) {
    global $container;
    $container->bind(\Illuminate\Contracts\Routing\ResponseFactory::class, fn () => new class extends \Illuminate\Routing\ResponseFactory { public function __construct() {} });
    global $vendor;
    $loader = new \Illuminate\Translation\ArrayLoader();
    $loader->addMessages('en', 'pagination', require $vendor . '/laravel/framework/src/Illuminate/Translation/lang/en/pagination.php');
    $container->instance('translator', new \Illuminate\Translation\Translator($loader, 'en'));
    $opts = ['path' => $cmd['path'] ?? '/'];
    switch ($cmd['kind']) {
        case 'length':
            $p = new \Illuminate\Pagination\LengthAwarePaginator($cmd['items'], $cmd['total'], $cmd['per_page'], $cmd['page'], $opts);
            break;
        case 'simple':
            $p = new \Illuminate\Pagination\Paginator($cmd['items'], $cmd['per_page'], $cmd['page'], $opts);
            break;
        case 'cursor':
            $cur = isset($cmd['cursor']) ? \Illuminate\Pagination\Cursor::fromEncoded($cmd['cursor']) : null;
            $p = new \Illuminate\Pagination\CursorPaginator($cmd['items'], $cmd['per_page'], $cur, $opts + ['parameters' => $cmd['params']]);
            break;
        case 'plain':
            return json_encode(\Illuminate\Http\Resources\Json\JsonResource::collection($cmd['items'])->toResponse(Request::create('/'))->getData(true));
    }
    $q = []; foreach ($cmd['query_pairs'] ?? [] as [$k, $v]) { $q[$k] = $v; }
    if ($q) $p->appends($q);
    $res = \Illuminate\Http\Resources\Json\JsonResource::collection($p);
    return $res->toResponse(Request::create('/'))->getContent();
}

switch ($cmd['op']) {
    case 'cursor_encode':
        $c = new \Illuminate\Pagination\Cursor(array_intersect_key($cmd['params'], array_flip($cmd['keys'])), $cmd['next']);
        out(['cursor' => $c->encode()]);
    case 'resource':
        echo resourceJson($cmd); exit(0);
    case 'validate':
        $v = validatorFor($cmd);
        if ($v->fails()) {
            $e = new \Illuminate\Validation\ValidationException($v);
            $errs = $v->errors()->toArray();
            out(['passes' => false, 'fields' => array_keys($errs), 'errors' => (object) $errs, 'message' => $e->getMessage()]);
        }
        out(['passes' => true, 'validated' => (object) $v->validated()]);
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
