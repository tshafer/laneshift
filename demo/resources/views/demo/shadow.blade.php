@extends('layout')
@section('title','Shadow requests')
@section('content')
<x-demo-page eyebrow="Routing" title="Shadow requests: test a lane with real traffic" lanes="rust,php" terms="lane,proxy,shadow" docs="/docs/features/shadow" docs-label="Shadow requests" next="/demo/canary" next-label="Canary">
<x-slot:promise>The proxy answers every request with the primary lane (Rust or Go), then quietly replays a copy on PHP and compares the two. Visitors only ever see one answer.</x-slot:promise>

<x-steps>
<li><b>Send traffic</b>Press the button. It sends 10 searches to the primary lane you pick.</li>
<li><b>Wait a second</b>The page reloads itself so the report includes the replays.</li>
<li><b>Read the score</b>“Same status” and “same body” should equal the total. Any row marked “differs” is a bug to fix before moving the route.</li>
</x-steps>

<h2>Generate some traffic</h2>
<p class="sec-sub"><code>/api/v2/*</code> is served by Rust and <code>/api/v3/*</code> by Go; both have <code>shadow: true</code>, so each GET is copied to PHP in the background. The report is stored at <code>{{ $path }}</code>.</p>
<div class="row">primary lane: <select id="sl" aria-label="Primary lane"><option value="v2">rust (/api/v2)</option><option value="v3">go (/api/v3)</option></select> <button id="gen">Send 10 requests to the primary</button> <button id="base" class="alt">Compare with PHP now</button><span id="gstat" class="mut" aria-live="polite"></span><a class="btn alt" href="/demo/shadow">Refresh report</a></div>

<h2>Score so far</h2>
<div class="grid">
<div class="card"><strong style="font:700 40px/1 var(--font-mono)" data-n="{{ $total }}">{{ $total }}</strong><br><span class="mut">shadowed requests</span></div>
<div class="card"><strong style="font:700 40px/1 var(--font-mono)">{{ $status_ok }}/{{ $total }}</strong><br><span class="mut">same status code</span></div>
<div class="card"><strong style="font:700 40px/1 var(--font-mono)">{{ $body_ok }}/{{ $total }}</strong><br><span class="mut">same response body</span></div></div>

<h2>Latest comparisons</h2>
<div id="basecmp" class="card out" style="margin-bottom:12px"></div>
<div class="card" style="overflow:auto"><table><tr><th>When</th><th>Request</th><th>Primary (seen by visitor)</th><th>Shadow (silent copy)</th><th>Status</th><th>Body</th><th>Δ ms</th></tr>
@forelse ($rows as $r)<tr><td>{{ $r['ts'] ?? '' }}</td><td><code>{{ $r['method'] ?? '' }} {{ $r['path'] ?? '' }}{{ !empty($r['query']) ? '?'.$r['query'] : '' }}</code></td>
<td><span class="badge {{ $r['primary']['lane'] ?? '' }}">{{ $r['primary']['lane'] ?? '?' }}</span> {{ $r['primary']['status'] ?? '' }} · {{ $r['primary']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ $r['shadow']['lane'] ?? '' }}">{{ $r['shadow']['lane'] ?? '?' }}</span> {{ $r['shadow']['status'] ?? '' }} · {{ $r['shadow']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ ($r['status_match'] ?? false) ? 'ok' : 'bad' }}">{{ ($r['status_match'] ?? false) ? 'match' : 'differs' }}</span></td>
<td>@php($bm = $r['body_match'] ?? null)<span class="badge {{ $bm === true ? 'ok' : ($bm === false ? 'bad' : '') }}">{{ $bm === true ? 'match' : ($bm === false ? 'differs' : 'n/a') }}</span></td><td>{{ $r['latency_delta_ms'] ?? '' }}</td></tr>
@empty<tr><td colspan="7" class="mut">No shadow traffic yet. Use the button above (needs the proxy: see run.sh).</td></tr>@endforelse</table></div>

<x-what>
<p>The visitor's response comes from the primary lane and is never delayed by the copy. The shadow result is recorded afterwards, so you learn whether the new lane agrees with PHP using real requests, with no risk.</p>
</x-what>

<h2>The same report on the command line</h2>
<p class="sec-sub"><code>php artisan laneshift:shadow:report</code></p>
@if (!$cli['available'])<p class="err">{{ $cli['output'] }}</p>@else<details class="raw" open><summary>command output</summary><pre>{{ $cli['output'] }}</pre></details>@endif
</x-demo-page>
@endsection
@push('scripts')<script>
document.getElementById('gen').onclick=async()=>{const s=document.getElementById('gstat');let lanes=new Set();
 for(let i=0;i<10;i++){const r=await lane('/api/'+document.getElementById('sl').value+'/products?q='+['lamp','mug','clock','tray','wool','brass','maple','slate','bottle','stool'][i]);lanes.add(r.lane);s.textContent=`sent ${i+1}/10, answered by ${[...lanes]}`;}
 LS.toast('10 requests sent. Reloading the report…');setTimeout(()=>location.reload(),1200);};
document.getElementById('base').onclick=async()=>{const v=document.getElementById('sl').value,q='?q=mug';
 const [p,x]=await Promise.all([lane('/lane/php/api/products'+q),lane('/api/'+v+'/products'+q)]);
 const n=(r)=>JSON.stringify(r.data);
 document.getElementById('basecmp').innerHTML=badge(x.lane)+' vs '+badge(p.lane)+` <span class="badge ${n(x)===n(p)?'ok':'bad'}">${n(x)===n(p)?'same body':'bodies differ'}</span> <span class="ms">${x.ms.toFixed(0)} ms vs ${p.ms.toFixed(0)} ms</span>`;};
</script>@endpush
