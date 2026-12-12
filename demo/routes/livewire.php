<?php

use Illuminate\Support\Facades\Route;

// Feature 30. A Blade page that embeds <livewire:x> is an ordinary PHP route (the router cannot see inside it), so it is also listed in config laneshift.pins.
Route::get('/demo/livewire', fn () => view('demo.livewire'))->name('demo.livewire');
