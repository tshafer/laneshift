<?php

namespace App\Http\Controllers\Widgets;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Facade;
use Illuminate\Support\MessageBag;
use Illuminate\Support\ViewErrorBag;
use Inertia\Inertia;
use Inertia\Middleware;

/**
 * Docs widget "Inertia protocol": runs the caller's request through the real inertia-laravel middleware and returns what it
 * would have sent. Nothing is written: the session is a throwaway array store. Same fixed page as the Rust and Go lanes.
 */
class InertiaWidget extends Middleware
{
    public const VERSION = 'b2c1d4e5f60718293a4b5c6d7e8f9012';

    protected $rootView = 'inertia-widget';

    public function version(Request $request)
    {
        return self::VERSION;
    }

    public function share(Request $request): array
    {
        return array_merge(parent::share($request), ['auth' => ['user' => fn () => ['id' => 7, 'name' => 'Demo']]]);
    }

    private static function props(): array
    {
        return [
            'users' => fn () => [['id' => 1, 'name' => 'Ann'], ['id' => 2, 'name' => 'Bo']],
            'title' => 'Users',
            'filters' => ['q' => '', 'page' => 1],
            'stats' => Inertia::optional(fn () => ['total' => 2]),
            'revenue' => Inertia::defer(fn () => 1200, 'slow'),
            'notice' => Inertia::always('always-on'),
            'feed' => Inertia::merge([1, 2, 3]),
            'plans' => Inertia::once(fn () => ['free', 'pro'])->as('plans-key'),
        ];
    }

    public static function run(Request $outer)
    {
        $in = $outer->validate([
            'method' => 'required|in:GET,POST,PUT,PATCH,DELETE', 'uri' => ['required', 'string', 'max:300', 'starts_with:/'],
            'headers' => 'array|max:20', 'headers.*' => 'string|max:300', 'session' => 'array', 'respond' => 'array',
            'encrypt_history' => 'boolean',
        ]);
        config(['session.driver' => 'array', 'inertia.ssr.enabled' => false]);
        app('session')->forgetDrivers();
        $session = app('session')->driver();
        $session->start();

        $request = Request::create('http://localhost'.$in['uri'], $in['method']);
        foreach ($in['headers'] ?? [] as $k => $v) {
            $request->headers->set($k, $v);
        }
        $request->setLaravelSession($session);
        app()->instance('request', $request);
        Facade::clearResolvedInstance('request');
        Inertia::flushShared();

        $s = $in['session'] ?? [];
        if ($s['errors'] ?? null) {
            $bag = new ViewErrorBag;
            foreach ($s['errors'] as $name => $messages) {
                $bag->put($name, new MessageBag($messages));
            }
            $session->put('errors', $bag);
        }

        $respond = $in['respond'] ?? [];
        $res = app(self::class)->handle($request, function (Request $request) use ($respond, $s, $in) {
            if ($s['flash'] ?? null) {
                Inertia::flash($s['flash']);
            }
            if ($s['clear_history'] ?? false) {
                Inertia::clearHistory();
            }
            if ($to = $respond['redirect'] ?? null) {
                return redirect($to);
            }
            if ($to = $respond['location'] ?? null) {
                return Inertia::location($to);
            }
            if ($respond['empty'] ?? false) {
                return response('', 200);
            }
            Inertia::encryptHistory($in['encrypt_history'] ?? false);

            return Inertia::render('Users/Index', self::props())->toResponse($request);
        });
        $res->prepare($request); // what the kernel does: adds Content-Type to 409s and redirects
        $after = $session->all();
        unset($after['_token']);
        if (($after['errors'] ?? null) instanceof ViewErrorBag) {
            $after['errors'] = array_map(fn ($bag) => $bag->getMessages(), $after['errors']->getBags());
        }
        app()->instance('request', $outer);

        $headers = [];
        foreach (['content-type', 'location', 'vary', 'x-inertia', 'x-inertia-location', 'x-inertia-redirect', 'x-inertia-version'] as $h) {
            if ($res->headers->has($h)) {
                $headers[$h] = $res->headers->get($h);
            }
        }

        return response()->json(['lane' => 'php', 'status' => $res->getStatusCode(), 'headers' => (object) $headers, 'body' => $res->getContent(), 'session' => (object) $after]);
    }
}
