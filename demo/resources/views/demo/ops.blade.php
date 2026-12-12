@extends('layout')
@section('title','Ops: maintenance, flags, suggest, compose')
@section('content')
<x-demo-page eyebrow="Ops" title="Ops: switches you flip in production" lanes="php,rust,go" terms="lane,maintenance,flag" docs="/docs/features/flags-maintenance" docs-label="Flags and maintenance" next="/demo/edge" next-label="Edge: streams, tracing, limits">
<x-slot:promise>Four everyday tools: take the whole app down politely, turn a feature on for some users, find the next route worth moving, and scaffold a new lane. Maintenance mode and flags are shared, so PHP writes them and Rust and Go obey.</x-slot:promise>

@include('demo.partials.pin-note')
<x-steps>
<li><b>Go down</b>Press “php artisan down”. All three probe panels turn red with HTTP 503.</li>
<li><b>Come back</b>Press “php artisan up”. The panels turn green again.</li>
<li><b>Flip a flag</b>Set “new-checkout” on or to 50%, then ask each lane what it sees.</li>
</x-steps>

<h2>Maintenance mode <span id="dstate" class="badge {{ $down ? 'bad' : 'ok' }}">{{ $down ? 'DOWN' : 'up' }}</span></h2>
<p class="sec-sub"><code>php artisan down --retry=30</code> writes <code>storage/framework/down</code>. PHP, the Rust lane and the Go lane then answer <b>503</b> with <code>Retry-After: 30</code>. This page and <code>/__laneshift/health</code> stay reachable. So that no visitor can leave the site down, the demo lifts maintenance mode by itself after a minute or two.</p>
<div class="row"><button id="down">php artisan down</button><button id="up" class="alt">php artisan up</button><button id="probe" class="alt">Probe all lanes</button></div>
<div class="lanecols">
@foreach ([['php','/shop'],['rust','/search?q=lamp'],['go','/export/products.json']] as [$l,$u])
<section class="panel" data-lane="{{ $l }}"><div class="panel-h"><span class="badge {{ $l }}">{{ $l }}</span><span class="t"><code>{{ $u }}</code></span></div><div class="panel-b"><div id="probe-{{ $l }}" class="out" data-url="{{ $u }}"><span class="mut">not probed yet</span></div></div></section>
@endforeach</div>

<h2>Feature flags</h2>
<p class="sec-sub">A flag is a named switch, stored as a Laravel cache entry <code>laneshift:feature:&lt;name&gt;</code>. PHP writes it with <code>Laneshift\Flags</code> (<code>php artisan laneshift:flags</code>); Rust and Go evaluate the same entry.</p>
<div class="row"><input id="fname" value="new-checkout" aria-label="Flag name"> <button id="fon">Set on</button><button id="f50" class="alt">50% rollout</button><button id="foff" class="alt">Set off</button><button id="fdel" class="alt">Forget</button></div>
<div class="card"><table><tr><th>flag</th><th>state</th><th>rollout</th></tr><tbody id="ftable">
@forelse ($flags as $k => $v)<tr><td><code>{{ $k }}</code></td><td>{{ $v['enabled'] ? 'on' : 'off' }}</td><td>{{ $v['percentage'] }}%</td></tr>@empty<tr><td colspan="3" class="mut">No flags set.</td></tr>@endforelse
</tbody></table></div>
<div class="row"><button id="fprobe" class="alt">Ask each lane to evaluate the demo flags</button></div>
<div class="lanecols">@foreach (['rust','go'] as $l)<x-panel id="flag-{{ $l }}" title="{{ $l }} lane" hint="{{ $l }}: not asked yet" />@endforeach</div>

<x-what>
<p>Both switches live in shared files and cache keys, not in any one lane's memory. That is why flipping one in PHP changes what Rust and Go do on the very next request.</p>
</x-what>

<h2>Suggest what to move next</h2>
<p class="sec-sub"><code>php artisan laneshift:suggest</code> ranks this app's routes by how safe and how valuable it would be to move them to a lane. Already-mapped routes are skipped.</p>
@if (!$suggest_raw['available'])<p class="err">{{ $suggest_raw['output'] }}</p>@else
<div class="card" style="overflow:auto"><table><tr><th>score</th><th>safe</th><th>value</th><th>route</th><th>why</th></tr>
@forelse ($suggest as $r)<tr><td><strong>{{ $r['score'] ?? '-' }}</strong></td><td>{{ $r['safe'] ?? '-' }}</td><td>{{ $r['value'] ?? '-' }}</td><td><code>{{ $r['methods'] }} {{ $r['route'] }}</code></td><td>{{ isset($r['pinned']) ? 'pinned: Livewire (served by php)' : implode(', ', $r['why'] ?? []) }}</td></tr>
@empty<tr><td colspan="5" class="mut">Nothing to suggest. {{ $suggest_raw['code'] ? $suggest_raw['output'] : '' }}</td></tr>@endforelse</table></div>@endif

<h2>Scaffold a new lane</h2>
<p class="sec-sub"><code>php artisan laneshift:make:lane rust|go &lt;name&gt;</code></p>
<p>It creates <code>lanes/&lt;name&gt;</code> with the health route, maintenance mode, flags and the generated models, and adds the route to <code>config/laneshift.php</code>. Example: <code>php artisan laneshift:make:lane go reports --route=/reports/*</code></p>

<h2>Run it with Docker</h2>
<p class="sec-sub"><code>php artisan laneshift:compose</code> previews the generated files.</p>
<details class="card"><summary>docker-compose.laneshift.yml + Dockerfiles</summary>
@if (!$compose['available'])<p class="err">{{ $compose['output'] }}</p>@else<pre data-hl="yaml">{{ $compose['output'] }}</pre>@endif</details>
<x-lane-views id="lv" path="" title="Ask every lane" />
</x-demo-page>
@endsection
@push('scripts')<script>
const post=(u,json)=>lane(u,{method:'POST',json});
const probe=async()=>{for(const el of document.querySelectorAll('[id^=probe-]')){const r=await lane(el.dataset.url);
 show(el,r,`<span class="badge ${r.status===503?'bad':'ok'}">${r.status===503?'maintenance':'serving'}</span>`);}};
const setDown=async d=>{const r=await post('/demo/ops/maintenance',{down:d});const s=document.getElementById('dstate');
 s.textContent=r.data.down?'DOWN':'up';s.className='badge '+(r.data.down?'bad':'ok');await probe();};
down.onclick=()=>setDown(true);up.onclick=()=>setDown(false);document.getElementById('probe').onclick=probe;
const flagUI=async(body)=>{const r=await post('/demo/ops/flags',body);const rows=Object.entries(r.data||{});
 ftable.innerHTML=rows.length?rows.map(([k,v])=>`<tr><td><code>${esc(k)}</code></td><td>${v.enabled?'on':'off'}</td><td>${v.percentage}%</td></tr>`).join(''):'<tr><td colspan="3" class="mut">No flags set.</td></tr>';};
f50.onclick=()=>flagUI({name:fname.value,value:50});fon.onclick=()=>flagUI({name:fname.value,value:true});foff.onclick=()=>flagUI({name:fname.value,value:false});fdel.onclick=()=>flagUI({name:fname.value});
fprobe.onclick=async()=>{for(const [l,u] of [['rust','/lane/rust/flags'],['go','/lane/go/features']]){show('#flag-'+l,await lane(u));}};
</script>@endpush
