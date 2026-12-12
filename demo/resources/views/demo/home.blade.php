@extends('layout')
@section('title', 'Laneshift demo shop')
@section('content')
<h1>One shop, three lanes</h1>
<p class="lead">This is an ordinary Laravel shop. A small proxy in front of it sends <code>/search</code> to a Rust service, <code>/export</code> to a Go service, and everything else to PHP. Each page below calls the real services on this same origin and prints which lane replied.</p>
<p>This page was answered by <span class="badge php">php</span>.</p>
<div class="grid">
@foreach ([
 ['/demo/routes','Route map','The config that decides which lane serves which path, with live lane health.'],
 ['/demo/search','Search → Rust','Product search served by the Rust lane next to the same query in PHP.'],
 ['/demo/export','Export → Go','CSV and JSON exports streamed by the Go lane.'],
 ['/demo/session','Shared login, session, CSRF','Log in once in PHP; Rust and Go see you, and verify CSRF tokens.'],
 ['/demo/cache','Shared cache and lock','Same Redis keys across lanes; one lock, three contenders.'],
 ['/demo/queue','Queue bridge','Jobs pushed from any lane, run by any lane (including Laravel).'],
 ['/demo/models','Model import','Rust and Go structs generated from your Eloquent models, used live.'],
 ['/demo/shadow','Shadow requests','Rust answers; PHP is replayed in the background and diffed.'],
 ['/demo/edge','Edge: streams, tracing, rate limit','SSE and WebSocket through the proxy, request id + traceparent, JSON access log, edge rate limit on Laravel\'s Redis keys.'],
 ['/demo/bench','Benchmarks','The same endpoint in PHP, Rust and Go through the proxy, measured on this machine.'],
 ['/demo/doctor','Doctor','Preflight checks of config, sessions, tables, lanes and proxy rules.'],
 ['/shop','The shop itself','Plain PHP pages: browse, add to cart, log in, check out.'],
 ['/docs/','Docs','The documentation site, same origin.'],
] as [$href,$title,$desc])
 <a class="card" href="{{ $href }}" style="text-decoration:none"><strong>{{ $title }}</strong><br><span class="mut">{{ $desc }}</span></a>
@endforeach
</div>
<p class="mut">Demo login: <code>demo@example.com</code> / <code>password</code></p>
@endsection
