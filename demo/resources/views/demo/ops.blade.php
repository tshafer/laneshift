@extends('layout')
@section('title','Ops: maintenance, flags, suggest, compose')
@section('content')
@include('demo.partials.pin-note')
<h1>Ops</h1>
<p class="lead">Four round-2 tools. Maintenance mode and feature flags are <em>shared</em>: PHP writes them, the Rust and Go lanes read the same file and the same Redis key.</p>

<h2>Maintenance mode <span id="dstate" class="badge {{ $down ? 'bad' : 'ok' }}">{{ $down ? 'DOWN' : 'up' }}</span></h2>
<p class="mut"><code>php artisan down --retry=30</code> writes <code>storage/framework/down</code>. PHP, the Rust lane and the Go lane then answer <code>503</code> with <code>Retry-After: 30</code> (this page and <code>/__laneshift/health</code> are excepted).</p>
<div class="row"><button id="down">php artisan down</button><button id="up" class="alt">php artisan up</button><button id="probe" class="alt">Probe all lanes</button></div>
<div class="lanecols">
@foreach ([['php','/shop'],['rust','/search?q=lamp'],['go','/export/products.json']] as [$l,$u])
<div id="probe-{{ $l }}" class="card out" data-url="{{ $u }}"><span class="mut">{{ $l }}: <code>{{ $u }}</code></span></div>
@endforeach</div>

<h2>Feature flags (Laravel cache entries <code>laneshift:feature:&lt;name&gt;</code>)</h2>
<p class="mut">Written here by <code>Laneshift\Flags</code> (<code>php artisan laneshift:flags</code>); the lanes evaluate the same entries (see also the Edge page).</p>
<div class="row"><input id="fname" value="new-checkout" aria-label="Flag name"> <button id="fon">Set on</button><button id="f50" class="alt">50% rollout</button><button id="foff" class="alt">Set off</button><button id="fdel" class="alt">Forget</button></div>
<div class="card"><table><tr><th>flag</th><th>state</th><th>rollout</th></tr><tbody id="ftable">
@forelse ($flags as $k => $v)<tr><td><code>{{ $k }}</code></td><td>{{ $v['enabled'] ? 'on' : 'off' }}</td><td>{{ $v['percentage'] }}%</td></tr>@empty<tr><td colspan="3" class="mut">No flags set.</td></tr>@endforelse
</tbody></table></div>
<div class="row"><button id="fprobe" class="alt">Ask each lane to evaluate the demo flags</button></div>
<div class="lanecols">@foreach (['rust','go'] as $l)<div id="flag-{{ $l }}" class="card out"><span class="mut">{{ $l }}: not asked yet</span></div>@endforeach</div>

<h2><code>php artisan laneshift:suggest</code></h2>
<p class="mut">Ranks this app's routes (from <code>route:list</code> and the shadow report) by safety and value of moving them to a lane. Already-mapped routes are skipped.</p>
@if (!$suggest_raw['available'])<p class="err">{{ $suggest_raw['output'] }}</p>@else
<div class="card" style="overflow:auto"><table><tr><th>score</th><th>safe</th><th>value</th><th>route</th><th>why</th></tr>
@forelse ($suggest as $r)<tr><td><strong>{{ $r['score'] ?? '-' }}</strong></td><td>{{ $r['safe'] ?? '-' }}</td><td>{{ $r['value'] ?? '-' }}</td><td><code>{{ $r['methods'] }} {{ $r['route'] }}</code></td><td>{{ isset($r['pinned']) ? 'pinned: '.$r['pinned'].' (served by php)' : implode(', ', $r['why']) }}</td></tr>
@empty<tr><td colspan="5" class="mut">Nothing to suggest. {{ $suggest_raw['code'] ? $suggest_raw['output'] : '' }}</td></tr>@endforelse</table></div>@endif

<h2><code>php artisan laneshift:make:lane rust|go &lt;name&gt;</code></h2>
<p class="mut">Scaffolds <code>lanes/&lt;name&gt;</code> with the health route, maintenance mode, flags and the generated models, and adds the route to <code>config/laneshift.php</code>. Example: <code>php artisan laneshift:make:lane go reports --route=/reports/*</code></p>

<h2><code>php artisan laneshift:compose</code> (preview)</h2>
<details class="card"><summary>docker-compose.laneshift.yml + Dockerfiles</summary>
@if (!$compose['available'])<p class="err">{{ $compose['output'] }}</p>@else<pre>{{ $compose['output'] }}</pre>@endif</details>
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
