<?php
namespace Fixture;

use Illuminate\Container\Container;
use Illuminate\Config\Repository;
use Illuminate\Database\Capsule\Manager as DB;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Events\Dispatcher;
use Illuminate\Support\Facades\Facade;
use Laravel\Sanctum\HasApiTokens;

class User extends Model
{
    use HasApiTokens;
    protected $table = 'users';
    protected $guarded = [];
    public $timestamps = false;
}

/** Container + sqlite + Schema facade so the real Sanctum/Pennant migrations and models run unmodified. */
function boot(string $db): Container
{
    date_default_timezone_set('UTC');
    $c = Container::getInstance();
    $c->instance('config', new Repository(['sanctum' => [], 'session' => ['path' => '/', 'domain' => null],
        'pennant' => ['default' => 'database', 'stores' => ['database' => ['driver' => 'database', 'connection' => null, 'table' => 'features']]]]));
    $c->instance('events', new Dispatcher($c));
    $capsule = new DB($c);
    $capsule->addConnection(['driver' => 'sqlite', 'database' => $db, 'prefix' => '']);
    $capsule->setEventDispatcher($c['events']);
    $capsule->setAsGlobal();
    $capsule->bootEloquent();
    $c->instance('db', $capsule->getDatabaseManager());
    $c->instance('db.schema', $capsule->getConnection()->getSchemaBuilder());
    Facade::setFacadeApplication($c);
    Facade::clearResolvedInstances();
    $schema = $capsule->getConnection()->getSchemaBuilder();
    if (!$schema->hasTable('users')) {
        $schema->create('users', fn ($t) => [$t->id(), $t->string('name')]);
        foreach (['sanctum/database/migrations', 'pennant/database/migrations'] as $dir) {
            foreach (glob(__DIR__."/vendor/laravel/$dir/*.php") as $f) { (require $f)->up(); }
        }
    }
    return $c;
}

function pennant(string $db): \Laravel\Pennant\Drivers\DatabaseDriver
{
    $c = boot($db);
    $c->instance(\Laravel\Pennant\FeatureManager::class, new \Laravel\Pennant\FeatureManager($c));
    return new \Laravel\Pennant\Drivers\DatabaseDriver($c['db'], $c['events'], $c['config'], 'database', []);
}
