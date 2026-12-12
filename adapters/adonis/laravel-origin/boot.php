<?php
// Real Illuminate components wired just enough to be a Laravel session origin.
require __DIR__ . '/vendor/autoload.php';

use Illuminate\Cache\RedisStore;
use Illuminate\Cache\Repository;
use Illuminate\Container\Container;
use Illuminate\Database\Capsule\Manager as Capsule;
use Illuminate\Redis\RedisManager;
use Illuminate\Session\CacheBasedSessionHandler;
use Illuminate\Session\DatabaseSessionHandler;

const CACHE_PREFIX = 'laravel_cache:';

function env_or(string $name, string $default): string
{
    return getenv($name) ?: $default;
}

function app_key(): string
{
    return base64_decode(substr(env_or('APP_KEY', ''), 7));
}

/** The redis connection Laravel's cache store and the lane share. */
function redis_manager(): RedisManager
{
    static $manager;
    return $manager ??= new RedisManager(Container::getInstance(), 'predis', [
        'client' => 'predis',
        'options' => ['prefix' => env_or('REDIS_KEY_PREFIX', 'ls-adonis-demo:')],
        'default' => [
            'host' => env_or('REDIS_HOST', '127.0.0.1'),
            'port' => (int) env_or('REDIS_PORT', '6379'),
            'database' => (int) env_or('REDIS_DB', '14'),
        ],
    ]);
}

function cache_repository(): Repository
{
    return new Repository(new RedisStore(redis_manager(), CACHE_PREFIX, 'default'));
}

function database(string $file): Capsule
{
    touch($file);
    $capsule = new Capsule;
    $capsule->addConnection(['driver' => 'sqlite', 'database' => $file]);
    if (! $capsule->getConnection()->getSchemaBuilder()->hasTable('sessions')) {
        $capsule->getConnection()->getSchemaBuilder()->create('sessions', function ($t) {
            $t->string('id')->primary();
            $t->longText('payload');
            $t->integer('last_activity');
        });
    }
    return $capsule;
}

function session_handler()
{
    return env_or('SESSION_DRIVER', 'redis') === 'database'
        ? new DatabaseSessionHandler(database(env_or('ORIGIN_DATABASE', ''))->getConnection(), 'sessions', 120)
        : new CacheBasedSessionHandler(cache_repository(), 120);
}
