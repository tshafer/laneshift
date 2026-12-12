<?php

namespace App\Http\Middleware;

use Illuminate\Http\Request;
use Inertia\Middleware;

/** PHP side of the Inertia demo; the Rust and Go lanes answer the same page (ARCHITECTURE.md section 29). */
class HandleInertiaDemo extends Middleware
{
    protected $rootView = 'inertia';

    public function share(Request $request): array
    {
        return array_merge(parent::share($request), [
            'auth' => ['user' => $request->user()?->only('id', 'name', 'email')],
        ]);
    }
}
