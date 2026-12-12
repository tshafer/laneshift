<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="csrf-token" content="{{ csrf_token() }}">
<title>@yield('title', 'Laneshift demo shop')</title>
<link rel="stylesheet" href="/demo/demo.css">
</head>
<body>
<header><nav aria-label="Main">
  <a class="brand" href="/">Laneshift Demo Shop</a>
  <a href="/shop">Shop</a><a href="/cart">Cart</a>
  <a href="/demo/routes">Route map</a><a href="/demo/search">Search</a><a href="/demo/export">Export</a>
  <a href="/demo/session">Session</a><a href="/demo/cache">Cache + lock</a><a href="/demo/queue">Queues</a>
  <a href="/demo/models">Models</a><a href="/demo/shadow">Shadow</a><a href="/demo/edge">Edge</a><a href="/demo/bench">Bench</a><a href="/demo/doctor">Doctor</a><a href="/docs/">Docs</a>
  <span style="margin-left:auto">
  @auth <span class="mut">{{ auth()->user()->email }}</span>
    <form method="post" action="/logout" style="display:inline">@csrf <button class="alt">Log out</button></form>
  @else <a href="/login">Log in</a> @endauth
  </span>
</nav></header>
<main>
@if (session('status'))<div class="flash" role="status">{{ session('status') }}</div>@endif
@yield('content')
</main>
<script src="/demo/demo.js"></script>
@stack('scripts')
</body></html>
