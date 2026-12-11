<?php
// Cross-language fixture: drives REAL Illuminate components so Go tests can
// prove byte-level compatibility. Usage: php laravel.php '<json command>'
// Needs a composer vendor dir with illuminate/{encryption,support,session,cache,redis,queue,cookie,database} + predis.
namespace Laneshift\Bridge {
    class RunLaneJob { public $lane; public $handler; public $payload; }
}
namespace {

$vendor = getenv('LARAVEL_VENDOR') ?: __DIR__ . '/vendor';
require $vendor . '/autoload.php';

use Illuminate\Container\Container;
use Illuminate\Cache\Repository;
use Illuminate\Cache\RedisStore;
use Illuminate\Cookie\CookieValuePrefix;
use Illuminate\Encryption\Encrypter;
use Illuminate\Redis\RedisManager;
use Illuminate\Session\CacheBasedSessionHandler;
use Illuminate\Session\DatabaseSessionHandler;
use Illuminate\Session\Store;
use Illuminate\Database\Capsule\Manager as Capsule;
use Illuminate\Queue\RedisQueue;

$cmd = json_decode($argv[1], true);
$container = new Container();
Container::setInstance($container);

function redisManager(array $cmd, $container) {
    $opts = isset($cmd['redis_prefix']) ? ['prefix' => $cmd['redis_prefix']] : [];
    return new RedisManager($container, 'predis', [
        'client' => 'predis', 'options' => $opts,
        'default' => ['url' => $cmd['redis_url']],
    ]);
}
function keyOf(string $appKey): string {
    return base64_decode(substr($appKey, 7));
}
function cacheRepo(array $cmd, $container): Repository {
    $redis = redisManager($cmd, $container);
    return new Repository(new RedisStore($redis, $cmd['cache_prefix'], 'default'));
}

$out = [];
switch ($cmd['op']) {
case 'make_session':
    $key = keyOf($cmd['app_key']);
    $enc = new Encrypter($key, 'AES-256-CBC');
    if ($cmd['driver'] === 'redis') {
        $handler = new CacheBasedSessionHandler(cacheRepo($cmd, $container), 120);
    } else {
        $cap = new Capsule;
        $cap->addConnection(['driver' => 'sqlite', 'database' => $cmd['sqlite']]);
        $cap->setAsGlobal();
        $handler = new DatabaseSessionHandler($cap->getConnection(), 'sessions', 120);
    }
    $store = new Store($cmd['cookie'], $handler, null, $cmd['serialization'] ?? 'php');
    $store->start();
    $store->put('_token', $cmd['token']);
    if (!empty($cmd['user_id'])) {
        $store->put('login_web_' . sha1('Illuminate\\Auth\\SessionGuard'), $cmd['user_id']);
    }
    $store->put('flash_demo', ['a' => 1, 'b' => [true, null, 1.5, 'x']]);
    $store->save();
    $id = $store->getId();
    $out = [
        'session_id' => $id,
        'cookie' => rawurlencode($enc->encrypt(CookieValuePrefix::create($cmd['cookie'], $key) . $id, false)),
        'xsrf' => rawurlencode($enc->encrypt(CookieValuePrefix::create('XSRF-TOKEN', $key) . $cmd['token'], false)),
        'old_key_cookie' => null,
    ];
    break;

case 'encrypt_cookie': // encrypt with arbitrary key/cipher
    $key = keyOf($cmd['app_key']);
    $enc = new Encrypter($key, $cmd['cipher']);
    $out = ['cookie' => rawurlencode($enc->encrypt(CookieValuePrefix::create($cmd['name'], $key) . $cmd['value'], false))];
    break;

case 'decrypt': // verify Go-produced ciphertext
    $key = keyOf($cmd['app_key']);
    $enc = new Encrypter($key, 'AES-256-CBC');
    $out = ['plain' => $enc->decrypt(urldecode($cmd['payload']), false)];
    break;

case 'cache_put':
    cacheRepo($cmd, $container)->put($cmd['key'], $cmd['value'], $cmd['ttl']);
    break;
case 'cache_get':
    $out = ['value' => cacheRepo($cmd, $container)->get($cmd['key'])];
    break;
case 'lock_try': // can PHP take the lock Go holds?
    $lock = cacheRepo($cmd, $container)->lock($cmd['name'], 30);
    $out = ['acquired' => $lock->get()];
    if ($out['acquired']) { $lock->release(); }
    break;
case 'lock_hold':
    $lock = cacheRepo($cmd, $container)->lock($cmd['name'], 60);
    $out = ['acquired' => $lock->get(), 'owner' => $lock->owner()];
    break;
case 'lock_release_owner': // restore a lock held by Go and release it
    $lock = cacheRepo($cmd, $container)->restoreLock($cmd['name'], $cmd['owner']);
    $out = ['released' => $lock->release()];
    break;

case 'queue_push': // PHP dispatches a lane job via the real RedisQueue
    $q = new RedisQueue(redisManager($cmd, $container), 'default');
    $q->setContainer($container);
    $job = new \Laneshift\Bridge\RunLaneJob();
    $job->lane = $cmd['lane']; $job->handler = $cmd['handler']; $job->payload = $cmd['payload'];
    $q->push($job, '', $cmd['queue']);
    break;
case 'queue_inspect': // decode a payload the Go side pushed, as Laravel would
    $payload = json_decode($cmd['raw'], true);
    $obj = unserialize($payload['data']['command'], ['allowed_classes' => [\Laneshift\Bridge\RunLaneJob::class]]);
    $out = ['job' => $payload['job'], 'uuid' => $payload['uuid'], 'attempts' => $payload['attempts'],
        'commandName' => $payload['data']['commandName'],
        'class' => get_class($obj), 'lane' => $obj->lane, 'handler' => $obj->handler, 'payload' => $obj->payload];
    break;
}
echo json_encode($out ?: new \stdClass, JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION);
}
