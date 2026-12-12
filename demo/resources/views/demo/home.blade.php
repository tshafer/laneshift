@extends('layout')
@section('title','One shop, three lanes')
@section('content')
@php $routes = config('laneshift.routes'); $fb = config('laneshift.fallback_lane', 'php'); @endphp
<section class="hero">
  <div>
    <p class="prompt"><b>$</b> php artisan laneshift:proxy</p>
    <h1>One shop,<br><em>three lanes.</em></h1>
    <p class="lead">An ordinary Laravel shop. A small proxy in front sends <code>/search</code> to a <span class="badge rust">rust</span> service, <code>/export</code> to a <span class="badge go">go</span> service, and everything else to <span class="badge php">php</span>. Every page here calls the real services on this origin and shows which lane replied, and how long it took.</p>
    <div class="row"><a class="btn" href="/demo/routes">Open the route map</a><a class="btn alt" href="/docs/">Read the docs</a></div>
    <p class="mut">Demo login: <code>demo@example.com</code> / <code>password</code></p>
  </div>
  <div class="wire-box" id="hero" aria-label="Live route table: type a path to see which lane it goes to">
    <div class="wire-head"><span class="dots" aria-hidden="true"><i></i><i></i><i></i></span><span>config/laneshift.php</span><span class="t"><span class="badge live">live</span></span></div>
    <div class="wire-body">
      <table class="rt" id="rt"><tbody>
      @foreach ($routes as $i => $r)
        <tr class="{{ $r['lane'] }}" data-i="{{ $i }}"><td class="n">{{ $i + 1 }}</td><td><code>{{ $r['path'] }}</code></td><td class="mut">{{ implode(',', $r['methods'] ?? ['*']) }}{{ ($r['shadow'] ?? false) ? ' · shadow' : '' }}</td><td><span class="badge {{ $r['lane'] }}">{{ $r['lane'] }}</span></td></tr>
      @endforeach
        <tr class="{{ $fb }}" data-i="fallback"><td class="n">∗</td><td><code>everything else</code></td><td class="mut">*</td><td><span class="badge {{ $fb }}">{{ $fb }}</span></td></tr>
      </tbody></table>
      <div class="pipe" id="pipe" aria-hidden="true"><svg preserveAspectRatio="none"></svg></div>
    </div>
    <div class="dests" id="dests" aria-hidden="true">
      <div class="dest php" data-lane="php"><b>php</b>laravel</div>
      <div class="dest rust" data-lane="rust"><b>rust</b>:7001</div>
      <div class="dest go" data-lane="go"><b>go</b>:7002</div>
    </div>
    <form class="pg" id="pg" autocomplete="off">
      <label for="pg-path">GET</label><input id="pg-path" value="/search?q=lamp" spellcheck="false" aria-describedby="pg-res">
      <button type="submit">send</button>
      <div class="res" id="pg-res" role="status" aria-live="polite">Type a path. The table predicts the lane; then a real request confirms it.</div>
    </form>
  </div>
</section>
<h2>Pages</h2>
<div class="grid">
@foreach ([
 ['/demo/routes','Route map','The config that decides which lane serves which path, with live lane health.','php'],
 ['/demo/search','Search → Rust','Product search served by the Rust lane next to the same query in PHP.','rust'],
 ['/demo/export','Export → Go','CSV and JSON exports streamed by the Go lane.','go'],
 ['/demo/session','Shared login, session, CSRF','Log in once in PHP; Rust and Go see you, and verify CSRF tokens.','php'],
 ['/demo/cache','Shared cache and lock','Same Redis keys across lanes; one lock, three contenders.','php'],
 ['/demo/rust-storage','Rust: uploads, signed URLs, S3','Upload an image through the Rust lane; PHP lists and serves the same file. Signed local URLs and S3 presigned URLs.','rust'],
 ['/demo/rust-broadcast','Rust: broadcasting, Pusher/Reverb','Rust signs and sends a broadcast event; a Pusher-protocol receiver delivers it to your browser over WebSocket.','rust'],
 ['/demo/queue','Queue bridge','Jobs pushed from any lane, run by any lane (including Laravel).','php'],
 ['/demo/models','Model import','Rust and Go structs generated from your Eloquent models, used live.','php'],
 ['/demo/shadow','Shadow requests','Rust answers; PHP is replayed in the background and diffed.','rust'],
 ['/demo/ops','Ops: maintenance, flags, suggest, compose','php artisan down hits every lane; feature flags shared with the lanes; which routes to move next; Docker stack.','php'],
 ['/demo/edge','Edge: streams, tracing, rate limit','SSE and WebSocket through the proxy, request id + traceparent, JSON access log, edge rate limit on Laravel\'s Redis keys.','go'],
 ['/demo/canary','Canary rollout','Send a share of one route to another lane, watch it split, roll it back by hand or automatically.','go'],
 ['/demo/rcache','Response cache','The proxy caches a route; one PHP action invalidates it by tag.','php'],
 ['/demo/console','Live console','Lane latency, route hits, canary and cache state, in the browser and as laneshift:top.','php'],
 ['/demo/storage','Storage, broadcasting, cache tags','Local and S3 disks with signed URLs, multipart uploads, Pusher/Reverb events and auth, response-cache tags, from the Go lane.','go'],
 ['/demo/canary-live','Live canary rollback','Move the slider from PHP, break the canary lane on purpose, watch the proxy roll back, with the proxy console embedded.','go'],
 ['/lane/rust/lab','Sanctum tokens (Rust lab)','Mint a personal access token and call a protected route with abilities, served by the Rust lane.','rust'],
 ['/lane/go/round2','Sanctum tokens (Go lab)','The same token flow in the Go lane, plus its rate limit, tracing and flags.','go'],
 ['/demo/livewire','Livewire stays on PHP','A real Livewire v3 counter next to a Rust-lane product list: the proxy pins /livewire/update to PHP while the API call moves, with the trace to prove it.','php'],
 ['/demo/inertia','Inertia in Rust and Go','The same Vue page served by Laravel, the Rust lane and the Go lane, with the Inertia protocol (partial reloads, versions, validation errors) implemented byte for byte.','php'],
 ['/demo/bench','Benchmarks','The same endpoint in PHP, Rust and Go through the proxy, measured on this machine.','go'],
 ['/demo/signed-rust','Signed URLs (Rust)','temporarySignedRoute in PHP or Rust, verified by either: same HMAC, same expiry rules.','rust'],
 ['/demo/crypt-rust','Crypt and Hash (Rust)','Encrypted cookie round trip with PHP, Crypt payloads and bcrypt hashes checked across lanes.','rust'],
 ['/demo/validation-rust','Validation → 422 (Rust)','The same form rules in Rust and PHP; Laravel\'s exact 422 JSON from both.','rust'],
 ['/demo/resources-rust','Resources + pagination (Rust)','Paginated products API (length, simple, cursor) from Rust, diffed against Eloquent.','rust'],
 ['/demo/signed','Signed URLs','Go signs and verifies Laravel\'s temporary signed URLs, and PHP verifies Go\'s.','go'],
 ['/demo/crypt','Crypt and Hash','Encrypt in one lane, decrypt in the other; bcrypt hashes both ways.','go'],
 ['/demo/validation','Validation','Laravel rules and messages evaluated by Go, side by side with PHP.','go'],
 ['/demo/resources','Resources and pagination','Laravel-shaped length, simple and cursor pages served by Go.','go'],
 ['/demo/doctor','Doctor','Preflight checks of config, sessions, tables, lanes and proxy rules.','php'],
 ['/shop','The shop itself','Plain PHP pages: browse, add to cart, log in, check out.','php'],
 ['/site/','Marketing site','The redesigned laneshift site: live route diagram, route playground, dark and light.','php'],
 ['/docs/','Docs','The documentation site, same origin.','php'],
] as [$href,$title,$desc,$l])
 <a class="card rv" href="{{ $href }}"><span class="badge {{ $l }}">{{ $l }}</span> <strong>{{ $title }}</strong><br><span class="mut">{{ $desc }}</span></a>
@endforeach
</div>
@endsection
@push('scripts')
<script>window.LANESHIFT_ROUTES = @json($routes);</script>
<script src="/demo/hero.js"></script>
@endpush
