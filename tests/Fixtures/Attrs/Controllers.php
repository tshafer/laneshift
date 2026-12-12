<?php

namespace Laneshift\Tests\Fixtures\Attrs;

use Laneshift\Attributes\Lane;
use Laneshift\Attributes\PinnedToPhp;

#[Lane('rust', cache: ['ttl' => 60, 'tags' => ['products']])]
class ProductController
{
    public function index() { return []; }

    public function show($product) { return []; }

    #[Lane('go', canary: ['percent' => 10, 'lane' => 'php', 'sticky' => 'session'], rateLimit: ['max' => 60, 'window' => 60])]
    public function stats() { return []; }

    #[PinnedToPhp('writes session')]
    public function store() { return back()->with('ok', 1); }
}

#[Lane('rust', shadow: true)]
class InvokableReport
{
    public function __invoke() { return []; }
}

class PageController
{
    #[Lane('rust')]
    public function home() { return view('home'); }

    #[Lane('rust'), PinnedToPhp]
    public function both() { return []; }

    #[Lane('ruby')]
    public function bad() { return []; }

    #[Lane('rust', shadow: true, methods: ['POST'])]
    public function shadowPost() { return []; }
}
