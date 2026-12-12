@extends('layout')
@section('title','Shadow requests')
@section('content')
<h1>Shadow requests</h1>
<p class="lead"><code>/api/v2/*</code> is served by Rust. Because the route has <code>shadow: true</code>, the proxy also replays each GET to PHP in the background and records whether status and body match, and the latency of each side. The report is <code>{{ $path }}</code>.</p>
<div class="row"><button id="gen">Send 10 requests to /api/v2/products</button><span id="gstat" class="mut"></span><a class="btn alt" href="/demo/shadow">Refresh report</a></div>
<div class="grid">
<div class="card"><strong>{{ $total }}</strong><br><span class="mut">shadowed requests</span></div>
<div class="card"><strong>{{ $status_ok }}/{{ $total }}</strong><br><span class="mut">same status</span></div>
<div class="card"><strong>{{ $body_ok }}/{{ $total }}</strong><br><span class="mut">same body</span></div></div>
<h2>Latest diffs</h2>
<div class="card" style="overflow:auto"><table><tr><th>When</th><th>Request</th><th>Primary</th><th>Shadow</th><th>Status</th><th>Body</th><th>Δ ms</th></tr>
@forelse ($rows as $r)<tr><td>{{ $r['ts'] ?? '' }}</td><td><code>{{ $r['method'] ?? '' }} {{ $r['path'] ?? '' }}{{ !empty($r['query']) ? '?'.$r['query'] : '' }}</code></td>
<td><span class="badge {{ $r['primary']['lane'] ?? '' }}">{{ $r['primary']['lane'] ?? '?' }}</span> {{ $r['primary']['status'] ?? '' }} · {{ $r['primary']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ $r['shadow']['lane'] ?? '' }}">{{ $r['shadow']['lane'] ?? '?' }}</span> {{ $r['shadow']['status'] ?? '' }} · {{ $r['shadow']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ ($r['status_match'] ?? false) ? 'ok' : 'bad' }}">{{ ($r['status_match'] ?? false) ? 'match' : 'differs' }}</span></td>
<td>@php($bm = $r['body_match'] ?? null)<span class="badge {{ $bm === true ? 'ok' : ($bm === false ? 'bad' : '') }}">{{ $bm === true ? 'match' : ($bm === false ? 'differs' : 'n/a') }}</span></td><td>{{ $r['latency_delta_ms'] ?? '' }}</td></tr>
@empty<tr><td colspan="7" class="mut">No shadow traffic yet. Use the button above (needs the proxy: see run.sh).</td></tr>@endforelse</table></div>
<h2><code>php artisan laneshift:shadow:report</code></h2>
@if (!$cli['available'])<p class="err">{{ $cli['output'] }}</p>@else<pre>{{ $cli['output'] }}</pre>@endif
@endsection
@push('scripts')<script>
document.getElementById('gen').onclick=async()=>{const s=document.getElementById('gstat');let lanes=new Set();
 for(let i=0;i<10;i++){const r=await lane('/api/v2/products?q='+['lamp','mug','clock','tray','wool','brass','maple','slate','bottle','stool'][i]);lanes.add(r.lane);s.textContent=`sent ${i+1}/10, answered by ${[...lanes]}`;}
 setTimeout(()=>location.reload(),800);};
</script>@endpush
