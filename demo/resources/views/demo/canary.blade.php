@extends('layout')
@section('title','Canary rollout')
@section('content')
<x-pb.page docs="/docs/features/canary" docs-label="Canary rollouts" next="/demo/canary-live" next-label="Live canary rollback" title="Canary rollout" :lanes="[$route['lane'] ?? 'php', $route['canary']['lane'] ?? 'go']" mod="pb-canary" eyebrow="Safe releases"
  :terms="['canary' => 'A new version shown to a small slice of visitors first, so a problem shows up early and small.', 'sticky' => 'The same visitor keeps getting the same version (decided by <code>' . ($route['canary']['sticky'] ?? 'ip') . '</code>), so a page does not flip between two versions.', 'promote / rollback' => 'Promote sends everyone to the new version (100%). Rollback sends everyone back to the old one (0%).', 'Redis' => 'A shared notebook the proxy reads every 2 seconds. The live percentage lives there and wins over config.', '5xx' => 'Server error answers. Too many from the canary makes the proxy roll back by itself.']">
  <x-slot:promise>Route <code>{{ $route['path'] ?? '(no canary route configured)' }}</code> is normally answered by <b>{{ $route['lane'] ?? '' }}</b>. Right now <b>{{ $route['canary']['percent'] ?? '' }}%</b> of visitors are sent to <b>{{ $route['canary']['lane'] ?? '' }}</b> instead. Move the slice and watch the traffic follow.</x-slot:promise>

<x-steps>
<li><b>Move the slice</b>Pick a share of visitors for the canary.</li>
<li><b>Send 40 visitors</b>Wait about 2 seconds after changing the slice.</li>
</x-steps>


  <h2>Move the slice</h2>
<p class="sec-sub">Pick a share of visitors for the canary. Your lane writes it to Redis, and the proxy picks it up within about 2 seconds.</p>
    <div id="pb-split" data-pct="{{ $route['canary']['percent'] ?? 0 }}"></div>
    <div class="row"><button data-act="set" data-p="10">10%</button><button data-act="set" data-p="50" class="alt">50%</button><button data-act="promote" class="alt">promote (100%)</button><button data-act="rollback" class="alt">rollback (0%)</button></div>
    <div id="state" class="card out"><span class="mut">asking your lane…</span></div>
  

  <h2>Send 40 visitors</h2>
<p class="sec-sub">Wait about 2 seconds after changing the slice. Each request reads <code>X-Laneshift-Canary</code> and <code>X-Served-By</code>; the dots above land in the lane that answered.</p>
    <div class="row"><button id="fire">Send 40 requests to {{ $route['path'] ?? '' }}</button></div>
    <div id="tally" class="card out"><span class="mut">not run yet</span></div>
    <p class="pb-hint">Terminal version: <code>php artisan laneshift:canary list</code>, <code>laneshift:canary set {{ $route['path'] ?? '/route' }} 50</code>, <code>laneshift:canary rollback {{ $route['path'] ?? '/route' }}</code></p>
  
<x-what>
<p>The proxy picks a lane for each visitor using the slice size it reads from Redis. The slice you set here is the same one the next page lets you break and roll back.</p>
</x-what>
</x-pb.page>
@endsection
@push('scripts')<script>
const HERE=document.getElementById('sb-lane').textContent.trim(), ROUTE=@json($route['path'] ?? '');
const said=r=>show('#state',r,r.ok?`<span class="badge ok">effective ${r.data.effective}%</span>`:'');
const act=async(a,p)=>said(await lane(`/lane/${HERE}/canary/${a}`,{method:'POST',headers:{'X-Laneshift-Demo':'1'},json:{path:ROUTE,percent:p}}));
(async()=>said(await lane(`/lane/${HERE}/canary/state?path=${encodeURIComponent(ROUTE)}`)))();
document.querySelectorAll('[data-act]').forEach(b=>b.onclick=()=>act(b.dataset.act,b.dataset.p&&+b.dataset.p));
fire.onclick=async()=>{const t={};const path=@json($route['path'] ?? '/');
 for(let i=0;i<40;i++){const res=await fetch(path,{headers:{Accept:'application/json'}});await res.text();
  const k=(res.headers.get('X-Laneshift-Canary')||'(no header)')+' / '+(res.headers.get('X-Served-By')||'?');t[k]=(t[k]||0)+1;}
 tally.innerHTML=Object.entries(t).map(([k,v])=>`<div><b>${esc(k)}</b> ${v} <span style="display:inline-block;height:8px;background:currentColor;width:${v*5}px"></span></div>`).join('');};
</script>@endpush
