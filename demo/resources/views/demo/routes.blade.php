@extends('layout')
@section('title','Route map')
@section('content')
@include('demo.partials.pin-note')
<h1>Route map</h1>
<p class="lead">From <code>config/laneshift.php</code>. First match wins, PHP is the fallback. The proxy reads the exported JSON and sends each request to its lane.</p>
<div class="card"><table><tr><th>Path</th><th>Lane</th><th>Methods</th><th>Shadow</th></tr>
@foreach ($routes as $r)<tr><td><code>{{ $r['path'] }}</code></td><td><span class="badge {{ $r['lane'] }}">{{ $r['lane'] }}</span></td><td>{{ implode(', ', $r['methods'] ?? ['any']) }}</td><td>{{ ($r['shadow'] ?? false) ? 'yes' : '' }}</td></tr>@endforeach
<tr><td><code>*</code> (everything else)</td><td><span class="badge php">php</span></td><td>any</td><td></td></tr></table></div>
<h2>Lane health (checked just now by PHP)</h2>
<div class="grid">@foreach ($health as $name=>$h)<div class="card"><span class="badge {{ $name }}">{{ $name }}</span> <span class="badge {{ $h['ok'] ? 'ok' : 'bad' }}">{{ $h['ok'] ? 'up' : 'down' }}</span><br><code>{{ $h['url'] }}</code><pre>{{ json_encode($h['body']) }}</pre></div>@endforeach</div>
<h2>Which lane answers which path (live)</h2>
<div class="card"><table id="probe"><tr><th>Path</th><th>Answered by</th><th>Status</th></tr></table></div>
<h2><code>php artisan laneshift:proxy</code> (Caddy / Nginx / Traefik rules)</h2>
@if (!$snippets['available'])<p class="err">{{ $snippets['output'] }}</p>@else<pre>{{ $snippets['output'] }}</pre>@endif
@if ($exported)<h2>Exported for the lanes and proxy</h2><pre>{{ $exported }}</pre>@endif
@endsection
@push('scripts')<script>
(async()=>{for(const p of ['/shop','/search?q=lamp','/export/products.json','/lane/rust/session','/lane/go/session','/lane/php/session','/api/v2/products?q=mug']){
 const r=await lane(p);document.getElementById('probe').insertAdjacentHTML('beforeend',`<tr><td><code>${esc(p)}</code></td><td>${badge(r.lane)}</td><td>${r.status}</td></tr>`);}})();
</script>@endpush
