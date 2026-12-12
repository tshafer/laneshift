<?php

namespace Laneshift;

use Illuminate\Support\ServiceProvider;
use Laneshift\Commands\CacheForgetCommand;
use Laneshift\Commands\CanaryCommand;
use Laneshift\Commands\DevCommand;
use Laneshift\Commands\TopCommand;
use Laneshift\Commands\DoctorCommand;
use Laneshift\Commands\ExportConfigCommand;
use Laneshift\Commands\InstallCommand;
use Laneshift\Commands\ComposeCommand;
use Laneshift\Commands\FlagsCommand;
use Laneshift\Commands\MakeLaneCommand;
use Laneshift\Commands\ModelsCommand;
use Laneshift\Commands\ProxyCommand;
use Laneshift\Commands\ShadowReportCommand;
use Laneshift\Commands\ContractsGenerateCommand;
use Laneshift\Commands\RoutesCommand;
use Laneshift\Commands\SuggestCommand;

class LaneshiftServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->mergeConfigFrom(__DIR__.'/../config/laneshift.php', 'laneshift');
        $this->app->singleton(Flags::class, fn ($app) => new Flags($app['cache']->store($app['config']->get('laneshift.flags.store'))));
        // not a singleton: #[Lane] attributes are read from the router as it is when the map is asked for (§31A)
        $this->app->bind(RouteMap::class, fn () => RouteMap::fromConfig());
    }

    public function boot(): void
    {
        if ($this->app['config']->get('laneshift.contracts.serve')) {
            Contracts\Registrar::register($this->app['config']->get('laneshift'));
        }
        if (! $this->app->runningInConsole()) {
            return;
        }
        $this->publishes([__DIR__.'/../config/laneshift.php' => config_path('laneshift.php')], 'laneshift-config');
        $this->commands([
            InstallCommand::class, ExportConfigCommand::class, DevCommand::class, ModelsCommand::class,
            DoctorCommand::class, ProxyCommand::class, ShadowReportCommand::class,
            MakeLaneCommand::class, SuggestCommand::class, FlagsCommand::class, ComposeCommand::class,
            CanaryCommand::class, CacheForgetCommand::class, TopCommand::class, RoutesCommand::class, ContractsGenerateCommand::class,
        ]);
    }
}
