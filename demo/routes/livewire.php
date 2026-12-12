<?php

use Illuminate\Support\Facades\Route;

// Feature 30. Livewire's own routes are pinned to PHP by laneshift:export-config. The page is a plain shell, so it is exported for the Rust and
// Go lanes (ServeMatrix::PAGES). The counter is a separate PHP-pinned fragment: its snapshot is signed by PHP and bound to the request's origin,
// so an exported copy would be rejected by /livewire/update.
Route::get('/demo/livewire', fn () => view('demo.livewire'))->name('demo.livewire');
Route::get('/demo/livewire/counter', fn () => \Illuminate\Support\Facades\Blade::render('<livewire:counter />'));
