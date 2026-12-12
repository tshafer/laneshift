<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="csrf-token" content="{{ csrf_token() }}">
<meta name="color-scheme" content="dark light">
<title>@yield('title', 'Laneshift demo shop') · laneshift</title>
<script>document.documentElement.classList.add('js');try{var t=localStorage.getItem('ls-theme');if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
<link rel="stylesheet" href="/demo/demo.css">
<link rel="stylesheet" href="/shared/header.css">
<link rel="stylesheet" href="/demo/ui/iso.css">
<link rel="stylesheet" href="/demo/ui/ui.css">
</head>
<body>
@use('App\Support\Lane')
@php
  $lane = Lane::current(); $sw = Lane::switchPath(); $cartN = Lane::cartCount();
  $links = [[Lane::url('/shop'),'Shop'],[Lane::url('/cart'),'Cart'.($cartN ? " ($cartN)" : '')],['/demo/routes','Route map'],['/demo/search','Search'],['/demo/export','Export'],['/demo/session','Session'],['/demo/cache','Cache'],['/demo/queue','Queues'],['/demo/models','Models'],['/demo/shadow','Shadow'],['/demo/ops','Ops'],['/demo/edge','Edge'],['/demo/canary','Canary'],['/demo/rcache','Resp. cache'],['/demo/console','Console'],['/demo/canary-live','Live canary'],['/demo/bench','Bench'],['/demo/storage','Storage'],['/demo/doctor','Doctor'],['/site/','Site'],['/docs/','Docs'],['/demo/signed-rust','Signed URLs (Rust)'],['/demo/crypt-rust','Crypt+Hash (Rust)'],['/demo/validation-rust','Validation (Rust)'],['/demo/resources-rust','Resources (Rust)'],['/demo/rust-storage','Files (rust)'],['/demo/rust-broadcast','Push (rust)'],['/demo/signed','Signed'],['/demo/crypt','Crypt'],['/demo/validation','Validation'],['/demo/resources','Pagination']];
@endphp
<a class="skip" href="#main">Skip to content</a>
<header id="lsh" class="lsh"><div class="lsh-in">
  <a class="lsh-brand" href="/" title="laneshift home" aria-label="laneshift home"><svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 3h6l4 6h4M2 9h6M2 15h6l4-6"/></svg><span>laneshift</span></a>
  <nav class="lsh-nav" aria-label="laneshift">
    <a data-s="home" href="/">Home</a><a data-s="features" href="/#features">Features</a><a data-s="docs" href="/docs/">Docs</a><a data-s="demo" href="/demo/home" @if (request()->is('demo*', 'lane*', 'login')) aria-current="page" @endif>Demo</a><a data-s="shop" href="/shop" @if (request()->is('shop*', 'cart')) aria-current="page" @endif>Shop</a><a class="lsh-gh-m" href="https://github.com/dply-io/laneshift">GitHub ↗</a>
  </nav>
  <span class="lsh-sp"></span>
  <span class="lsh-tools"><button class="lsh-btn" id="theme" type="button" aria-label="Toggle light or dark theme" title="Toggle theme (t)"><span aria-hidden="true">◐</span></button></span>
  <a class="lsh-gh" href="https://github.com/dply-io/laneshift">GitHub ↗</a>
</div></header>
<nav class="subbar" aria-label="Demo pages"><div class="subbar-in">
  <div class="subbar-links">@foreach ($links as [$href, $label])<a href="{{ $href }}" @if (trim($href,'/') !== '' && request()->is(trim($href,'/').'*')) aria-current="page" @endif>{{ $label }}</a>@endforeach</div>
  @auth <span class="who-am-i">{{ auth()->user()->email }}</span>
    <form method="post" action="/logout">@csrf <button class="logout" type="submit">log out</button></form>
  @else <a class="logout" href="/login">log in</a> @endauth
</div></nav>
<main id="main">
@if (session('status'))<div class="flash" role="status">{{ session('status') }}</div>@endif
@yield('content')
</main>
<footer class="statusbar" role="status" aria-label="Lane and timing">
  <div class="statusbar-in">
    <span title="Lane that rendered this page"><span class="badge {{ $lane }}" id="sb-lane">{{ $lane }}</span> <span class="hide-s">rendered this page</span></span>
    @if ($sw !== null)
    <span class="pills" role="group" aria-label="Render this page with"><span class="hide-s mut">render with</span>@foreach (['php','rust','go'] as $l)<a class="pill {{ $l }}" data-lane="{{ $l }}" href="/lane/{{ $l }}{{ $sw }}" @if ($l === $lane) aria-current="true" @endif>{{ $l }}</a>@endforeach</span>
    @endif
    <span>ttfb <b class="ms" id="sb-ttfb">…</b></span>
    <span class="hide-s">load <b class="ms" id="sb-load">…</b></span>
    @if ($sw !== null)
    <span class="hide-s" id="sb-hist" title="Last 5 loads per lane: ttfb / server render"></span>
    <button type="button" class="alt cmp-btn" id="cmp-btn" aria-expanded="false" aria-controls="cmp">Compare</button>
    @endif
    <span id="sb-last" class="push" aria-live="polite"><span class="mut">no lane calls yet</span></span>
    <span class="hide-s"><kbd>t</kbd> theme</span>
  </div>
  @if ($sw !== null)
  <div class="cmp" id="cmp" hidden data-path="{{ $sw }}">
    <div class="cmp-head"><b>Same page, three lanes</b> <span class="mut">fetched 3 warm-up + 20 timed times per lane from this browser; dev machine, includes proxy hop; no caching</span></div>
    <div class="cmp-body" id="cmp-body"><span class="mut">press Compare</span></div>
  </div>
  @endif
</footer>
<script src="/demo/demo.js"></script>
<script src="/demo/ui/ui.js"></script>
<script src="/shared/header.js" defer></script>
@stack('scripts')
</body></html>
