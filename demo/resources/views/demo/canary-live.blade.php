@extends('layout')
@section('title','Live canary rollback')
@section('content')
<x-pb.page eyebrow="Safe releases" title="Live canary rollback" :lanes="['php','go']" mod="pb-canary" docs="/docs/features/canary" docs-label="Canary rollouts" next="/demo/canary" next-label="Canary rollout"
  :terms="['canary' => 'A new version shown to a small slice of visitors first, like a canary in a coal mine: if it falls ill, you find out early.', 'stable / canary lane' => 'Stable is the version everyone gets today (<span class=\'badge php\'>php</span>). Canary is the new one on trial (<span class=\'badge go\'>go</span>).', '5xx' => 'Server error answers, status codes 500 to 599. Too many of them from the canary means it is unhealthy.', 'rollback' => 'Sending everyone back to the stable version. The proxy does this by itself when the error rate is too high.', 'Redis' => 'A shared notebook both PHP and the proxy can read. The slice size is written there, so changing it here changes it live.']">
<x-slot:promise><code>{{ $path }}</code> is normally answered by PHP (stable). The proxy sends a slice of visitors to Go (the canary) instead. If the canary starts failing, the proxy sets the slice back to 0 by itself, and you can watch it happen.</x-slot:promise>
@unless ($canary)<p class="err">No canary route in <code>config/laneshift.php</code>.</p>@endunless

<x-steps>
<li><b>Choose the slice</b>Drag the slider and press Apply. Your lane writes the number to Redis; the proxy sees it within 2 seconds.</li>
<li><b>Send 40 visitors</b>Each request is one dot that lands in the lane that answered it.</li>
<li><b>Break the canary</b>Make Go answer 500, send again, and watch the slice slide back to 0.</li>
</x-steps>

<h2>Choose the slice</h2>
<p class="sec-sub">The bar shows what share of visitors goes to each lane right now.</p>
<div id="pb-split" data-pct="{{ $canary['percent'] ?? 20 }}"></div>
<div class="row"><input id="pct" type="range" min="0" max="100" value="{{ $canary['percent'] ?? 20 }}" style="flex:1;min-width:160px" aria-label="Canary percent"><span id="pctv" class="badge">{{ $canary['percent'] ?? 20 }}%</span><button id="apply">Apply (your lane writes Redis)</button></div>
<div class="mut" id="state">…</div>

<h2>Send 40 visitors</h2>
<p class="sec-sub">The lane is read from the <code>X-Laneshift-Canary</code> header of each answer.</p>
<div class="row"><button id="send">Send 40 requests</button><span id="msg" class="mut"></span></div>
<div class="lanecols">
  <div class="card"><span class="badge php">php (stable)</span><div id="nrust" style="font:600 28px var(--font-mono)">0</div><div class="bar"><i id="brust" style="background:var(--php)"></i></div></div>
  <div class="card"><span class="badge go">go (canary)</span><div id="ngo" style="font:600 28px var(--font-mono)">0</div><div class="bar"><i id="bgo" style="background:var(--go)"></i></div></div>
  <div class="card"><span class="badge bad">errors (5xx)</span><div id="nerr" style="font:600 28px var(--font-mono)">0</div></div>
</div>

<h2>Break the canary and watch the rollback</h2>
<p class="sec-sub">Once more than <b>{{ round(100 * ($canary['rollback']['max_error_rate'] ?? 0.3)) }}%</b> of at least <b>{{ $canary['rollback']['min_requests'] ?? 10 }}</b> canary requests fail within {{ $canary['rollback']['window_seconds'] ?? 60 }} s, the slice slides back to 0.</p>
<div class="row"><button id="fail" class="alt">Make the Go canary fail</button></div>
<div id="toast" class="card" hidden><span class="badge bad">rolled back</span> <span id="toasttext"></span></div>
<p class="pb-hint">Rule in <code>config/laneshift.php</code>: <code>max_error_rate {{ $canary['rollback']['max_error_rate'] ?? '0.3' }}</code>, <code>min_requests {{ $canary['rollback']['min_requests'] ?? 10 }}</code>.</p>

<h2>The proxy's own console</h2>
<p class="sec-sub">The same numbers, live, from the proxy itself.</p>
<iframe src="/__laneshift/console?token=demo" title="Laneshift live console" style="width:100%;height:700px;border:1px solid var(--border);border-radius:var(--radius);background:#08090a"></iframe>
<p class="mut">Full page: <a href="/__laneshift/console?token=demo" target="_blank" rel="noopener">/__laneshift/console</a>.</p>

<x-what>
<p>The proxy flips a coin for each visitor, weighted by the slice, and remembers the answer for them (sticky). The header <code>X-Laneshift-Canary</code> tells you which side you landed on.</p>
<p>Behind the scenes the proxy counts canary errors. Past the threshold it writes <code>percent = 0</code> to Redis and records the reason, which is what the red banner shows.</p>
</x-what>
</x-pb.page>
<style>.bar{height:6px;background:var(--secondary);border-radius:3px;margin-top:8px;overflow:hidden}.bar i{display:block;height:100%;width:0;transition:width .3s}</style>
@endsection
@push('scripts')<script>
const $=id=>document.getElementById(id), csrf=document.querySelector('meta[name=csrf-token]')?.content||'';
const H={'X-CSRF-TOKEN':csrf,'Content-Type':'application/json','X-Laneshift-Demo':'1'};
let c={rust:0,go:0,err:0}, failing=false;
const paint=()=>{const t=(c.rust+c.go)||1;$('nrust').textContent=c.rust;$('ngo').textContent=c.go;$('nerr').textContent=c.err;
  $('brust').style.width=100*c.rust/t+'%';$('bgo').style.width=100*c.go/t+'%';};
$('pct').oninput=()=>$('pctv').textContent=$('pct').value+'%';
const HERE=$('sb-lane').textContent.trim(), ROUTE=@json($path);
async function state(){const j=await (await fetch(`/lane/${HERE}/canary/state?path=${encodeURIComponent(ROUTE)}`,{cache:'no-store'})).json();
  const s=j.live&&j.live.percent!==null?j.live:null;
  $('state').innerHTML=s?`Redis <code>${j.key.slice(-40)}</code>: percent <b>${s.percent}</b>${s.rolled_back_at?` · <span style="color:var(--bad)">rolled back ${new Date(s.rolled_back_at*1000).toLocaleTimeString()}: ${s.reason||''}</span>`:''}`:'No Redis state yet: the proxy uses the config value.';
  if(s&&s.rolled_back_at){$('toast').hidden=false;$('toasttext').textContent=s.reason||'';$('pct').value=s.percent;$('pctv').textContent=s.percent+'%';}else $('toast').hidden=true;}
$('apply').onclick=async()=>{await fetch(`/lane/${HERE}/canary/set`,{method:'POST',headers:H,body:JSON.stringify({path:ROUTE,percent:+$('pct').value})});
  $('msg').textContent='percent written; the proxy reads it within 2 s';state();};
$('send').onclick=async()=>{$('send').disabled=true;
  for(let i=0;i<40;i++){const r=await fetch('{{ $path }}?i='+i,{cache:'no-store'});
    const l=r.headers.get('x-laneshift-lane');if(l==='go')c.go++;else c.rust++;if(r.status>=500)c.err++;paint();
    if(i%8===7)state();await new Promise(r=>setTimeout(r,60));}
  $('send').disabled=false;setTimeout(state,2500);};
$('fail').onclick=async()=>{failing=!failing;
  await fetch('/lane/go/canary/failing?on='+(failing?1:0),{method:'POST',headers:H});
  $('fail').textContent=failing?'Go canary is failing (click to heal)':'Make the Go canary fail';
  $('msg').textContent=failing?'now send requests: Go answers 500, the proxy rolls back':'';};
state();setInterval(state,3000);
</script>@endpush
