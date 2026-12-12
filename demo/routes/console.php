<?php

use Illuminate\Support\Facades\Artisan;

Artisan::command('demo:ping', fn () => $this->info('pong'))->purpose('Sanity check');
