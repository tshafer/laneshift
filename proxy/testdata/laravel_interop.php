<?php
// Drives Laravel's own Redis connection (illuminate/redis + phpredis) for the interop tests.
//   php laravel_interop.php <demo-dir> <redis-port> <op> [args...]
[$_, $demo, $port, $op] = $argv; $args = array_slice($argv, 4);
require $demo.'/vendor/autoload.php';
$redis = new Illuminate\Redis\RedisManager(new Illuminate\Container\Container, 'phpredis', ['default' => ['host' => '127.0.0.1', 'port' => (int) $port, 'database' => 0]]);
$c = $redis->connection();
switch ($op) {
  case 'canary-set': // <prefix> <routekey> <percent>: what `laneshift:canary set` writes
    [$prefix, $rk, $pct] = $args;
    $c->hmset($prefix.'laneshift:canary:'.$rk, ['percent' => (int) $pct, 'updated_at' => gmdate('c')]);
    $c->hdel($prefix.'laneshift:canary:'.$rk, 'rolled_back_at', 'reason');
    echo json_encode(['ok' => true]); break;
  case 'canary-get': // <prefix> <routekey>
    echo json_encode($c->hgetall($args[0].'laneshift:canary:'.$args[1])); break;
  case 'cache-read': // <prefix>: every response-cache entry, decoded the way PHP would
    $out = [];
    foreach ($c->keys($args[0].'laneshift:rcache:*') as $k) {
      $k = preg_replace('/^'.preg_quote((string) config_prefix(), '/').'/', '', $k);
      $e = json_decode($c->get($k), true);
      $out[] = ['key' => $k, 'ttl' => $c->ttl($k), 'status' => $e['status'], 'headers' => $e['headers'], 'body' => base64_decode($e['body_b64'], true), 'keys' => array_keys($e)];
    }
    echo json_encode($out); break;
  case 'tag-members': // <prefix> <tag>
    echo json_encode($c->smembers($args[0].'laneshift:rctag:'.$args[1])); break;
  case 'forget-tag': // <prefix> <tag>: the §22 Lua, as Cache::forgetTag would run it
    $lua = "local m = redis.call('SMEMBERS', KEYS[1]) for _, k in ipairs(m) do redis.call('DEL', k) end redis.call('DEL', KEYS[1]) return #m";
    echo json_encode(['forgot' => $c->eval($lua, 1, $args[0].'laneshift:rctag:'.$args[1])]); break;
  default: fwrite(STDERR, "unknown op\n"); exit(2);
}
function config_prefix() { return ''; }
