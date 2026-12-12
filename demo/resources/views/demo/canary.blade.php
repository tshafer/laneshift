@extends('layout')
@section('title','Canary rollout')
@section('content')
<h1>Canary rollout</h1>
<p class="lead">Route <code>{{ $route['path'] ?? '(no canary route configured)' }}</code> is served by <strong>{{ $route['lane'] ?? '' }}</strong>; <strong>{{ $route['canary']['percent'] ?? '' }}%</strong> of requests go to <strong>{{ $route['canary']['lane'] ?? '' }}</strong> (sticky <code>{{ $route['canary']['sticky'] ?? '' }}</code>). The live percentage lives in Redis and wins over config; the proxy re-reads it every 2 s and rolls back on its own when the 5xx rate passes the threshold.</p>
<div class="row"><button data-act="set" data-p="10">10%</button><button data-act="set" data-p="50" class="alt">50%</button><button data-act="promote" class="alt">promote (100%)</button><button data-act="rollback" class="alt">rollback (0%)</button></div>
<div id="state" class="card out"><pre>{{ json_encode($state, JSON_PRETTY_PRINT) }}</pre></div>
<h2>Send 40 requests</h2>
<p class="mut">Wait about 2 s after changing the percentage. Each request reads <code>X-Laneshift-Canary</code> and <code>X-Laneshift-Lane</code>.</p>
<div class="row"><button id="fire">Send 40 requests to {{ $route['path'] ?? '' }}</button></div>
<div id="tally" class="card out"><span class="mut">not run yet</span></div>
<p class="mut">Same thing in a terminal: <code>php artisan laneshift:canary list</code>, <code>laneshift:canary set {{ $route['path'] ?? '/route' }} 50</code>, <code>laneshift:canary rollback {{ $route['path'] ?? '/route' }}</code></p>
@endsection
@push('scripts')<script>
const act=async(a,p)=>{const r=await lane('/demo/canary/'+a,{method:'POST',json:{percent:p}});show('#state',r,`<span class="badge ok">effective ${r.data.effective}%</span>`);};
document.querySelectorAll('[data-act]').forEach(b=>b.onclick=()=>act(b.dataset.act,b.dataset.p&&+b.dataset.p));
fire.onclick=async()=>{const t={};const path=@json($route['path'] ?? '/');
 for(let i=0;i<40;i++){const res=await fetch(path,{headers:{Accept:'application/json'}});await res.text();
  const k=(res.headers.get('X-Laneshift-Canary')||'(no header)')+' / '+(res.headers.get('X-Laneshift-Lane')||'?');t[k]=(t[k]||0)+1;}
 tally.innerHTML=Object.entries(t).map(([k,v])=>`<div><b>${esc(k)}</b> ${v} <span style="display:inline-block;height:8px;background:currentColor;width:${v*5}px"></span></div>`).join('');};
</script>@endpush
