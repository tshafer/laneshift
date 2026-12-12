<?php
// Drives real Illuminate components so the Rust crate is tested against genuine Laravel formats.
// usage: php laravel.php <cmd> '<json args>'   -> prints one JSON document
require __DIR__.'/vendor/autoload.php';

use Illuminate\Container\Container;
use Illuminate\Encryption\Encrypter;
use Illuminate\Cookie\CookieValuePrefix;
use Illuminate\Redis\RedisManager;
use Illuminate\Cache\RedisStore;
use Illuminate\Cache\Repository;
use Illuminate\Session\CacheBasedSessionHandler;
use Illuminate\Session\DatabaseSessionHandler;
use Illuminate\Session\Store;
use Illuminate\Queue\RedisQueue;
use Illuminate\Database\Capsule\Manager as DB;

require __DIR__.'/RunLaneJob.php';

function key_bytes(string $k): string { return str_starts_with($k, 'base64:') ? base64_decode(substr($k, 7)) : $k; }
function redis_mgr(array $a): RedisManager {
    $u = parse_url($a['redis']);
    return new RedisManager(new Container, 'phpredis', ['default' => [
        'host' => $u['host'], 'port' => $u['port'] ?? 6379, 'database' => (int) ltrim($u['path'] ?? '/0', '/'),
        'options' => ['prefix' => $a['redis_prefix'] ?? ''],
    ]]);
}
function cache_repo(array $a): Repository { return new Repository(new RedisStore(redis_mgr($a), $a['cache_prefix'], 'default')); }
function login_key(): string { return 'login_web_'.sha1('Illuminate\Auth\SessionGuard'); }
function out($v) { echo json_encode($v, JSON_UNESCAPED_SLASHES); }

[$cmd, $a] = [$argv[1], json_decode($argv[2] ?? '{}', true)];
$key = isset($a['key']) ? key_bytes($a['key']) : null;
$enc = $key ? new Encrypter($key, $a['cipher'] ?? 'AES-256-CBC') : null;

switch ($cmd) {
case 'encrypt_cookie': // what EncryptCookies sends for a cookie
    out(rawurlencode($enc->encrypt(CookieValuePrefix::create($a['name'], $key).$a['value'], false)));
    break;
case 'xsrf': // XSRF-TOKEN cookie value
    out(rawurlencode($enc->encrypt(CookieValuePrefix::create('XSRF-TOKEN', $key).$a['value'], false)));
    break;
case 'decrypt_cookie': // PHP decrypting a cookie produced by Rust
    $p = $enc->decrypt(rawurldecode($a['cookie']), false);
    out(['valid' => CookieValuePrefix::validate($a['name'], $p, [$key]) !== null, 'value' => CookieValuePrefix::remove($p)]);
    break;
case 'session_redis': // write a session exactly as Laravel's redis session driver does
    $h = new CacheBasedSessionHandler(cache_repo($a), 120);
    $s = new Store('laravel_session', $h, $a['id']);
    $s->start(); $s->put('_token', $a['csrf']); $s->put('flash', ['a' => 1, 'b' => [true, null, 1.5]]);
    if (!empty($a['user'])) $s->put(login_key(), $a['user']);
    $s->save();
    out(rawurlencode($enc->encrypt(CookieValuePrefix::create('laravel_session', $key).$s->getId(), false)));
    break;
case 'session_db':
    $db = new DB; $db->addConnection(['driver' => 'sqlite', 'database' => $a['db']]); $db->setAsGlobal();
    $h = new DatabaseSessionHandler($db->getConnection(), 'sessions', 120, new Container);
    $s = new Store('laravel_session', $h, $a['id']);
    $s->start(); $s->put('_token', $a['csrf']);
    if (!empty($a['user'])) $s->put(login_key(), $a['user']);
    $s->save();
    out(rawurlencode($enc->encrypt(CookieValuePrefix::create('laravel_session', $key).$s->getId(), false)));
    break;
case 'cache_put':
    cache_repo($a)->put($a['k'], $a['v'], $a['ttl'] ?? 60); out(true); break;
case 'cache_get':
    out(cache_repo($a)->get($a['k'])); break;
case 'lock_acquire': // returns owner or null
    $l = cache_repo($a)->getStore()->lock($a['name'], 30); out($l->get() ? $l->owner() : null); break;
case 'lock_release_owner':
    $l = cache_repo($a)->getStore()->restoreLock($a['name'], $a['owner']); out($l->release()); break;
case 'queue_push': // Laravel pushes a job addressed to a lane
    $q = new RedisQueue(redis_mgr($a), 'default', 'default', 60);
    $q->setContainer(new Container);
    $id = $q->push(new Laneshift\Bridge\RunLaneJob($a['lane'], $a['handler'], $a['args']), '', $a['queue']);
    out($id); break;
case 'queue_pop': // real RedisQueue::pop on something Rust pushed
    $q = new RedisQueue(redis_mgr($a), 'default', 'default', 60);
    $q->setContainer(new Container);
    $j = $q->pop($a['queue']);
    if (!$j) { out(null); break; }
    $p = $j->payload(); $cmdObj = unserialize($p['data']['command']);
    out(['payload' => $p, 'class' => get_class($cmdObj), 'lane' => $cmdObj->lane, 'handler' => $cmdObj->handler,
         'args' => $cmdObj->args, 'attempts' => $j->attempts()]);
    break;
case 'queue_size':
    out((new RedisQueue(redis_mgr($a), 'default', 'default', 60))->size($a['queue'])); break;
default: fwrite(STDERR, "unknown cmd\n"); exit(2);
}
