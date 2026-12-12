@extends('layout')
@section('title','Livewire coexistence')
@section('content')
<h1>Livewire → pinned to PHP</h1>
<p class="lead">Lanes cannot run Livewire components, so the proxy pins Livewire traffic to PHP. Everything <em>else</em> a Livewire page calls can be a lane. Click +1, search, and read the trace below: <code>/livewire/update</code> says <b>php, pinned</b> while <code>/search</code> says <b>rust</b>.</p>
@livewireStyles
<livewire:counter />
<div class="card"><h2 style="margin-top:0">What the proxy did</h2>
<table class="tbl" id="lw-trace"><thead><tr><th>request</th><th>lane</th><th>pinned</th><th>status</th><th>ms</th></tr></thead><tbody><tr class="none"><td colspan="5" class="mut">no requests yet</td></tr></tbody></table></div>
@endsection
@push('scripts')
@livewireScripts
<script>
// Records the proxy's answer (X-Laneshift-Lane / -Pinned) for every fetch on this page, Livewire's own included.
(() => { const f = window.fetch, body = document.querySelector('#lw-trace tbody');
  window.fetch = async function (input, init) {
    const t = performance.now(), url = new URL(typeof input === 'string' ? input : input.url, location.href), method = (init && init.method) || 'GET';
    const res = await f.apply(this, arguments), lane = res.headers.get('X-Laneshift-Lane') || '?', pin = res.headers.get('X-Laneshift-Pinned');
    body.querySelector('.none')?.remove();
    const tr = body.insertRow(0);
    tr.innerHTML = `<td><code>${esc(method)} ${esc(url.pathname)}</code></td><td><span class="badge ${esc(lane)}">${esc(lane)}</span></td><td>${pin ? 'pinned: ' + esc(pin) : '–'}</td><td>${res.status}</td><td class="ms">${(performance.now() - t).toFixed(1)}</td>`;
    while (body.rows.length > 12) body.deleteRow(-1);
    return res; }; })();
</script>
@endpush
