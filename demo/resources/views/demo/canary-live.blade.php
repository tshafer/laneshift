@extends('layout')
@section('title','Live canary rollback')
@section('content')
<x-pb.page title="Live canary rollback" dio="canary" :lanes="['php','go']" mod="pb-canary" eyebrow="demo / safe releases" :badges="['php','go']"
  :terms="['canary' => 'A new version shown to a small slice of visitors first, like a canary in a coal mine: if it falls ill, you find out early.', 'stable / canary lane' => 'Stable is the version everyone gets today (<span class=\'badge php\'>php</span>). Canary is the new one on trial (<span class=\'badge go\'>go</span>).', '5xx' => 'Server error answers, status codes 500 to 599. Too many of them from the canary means it is unhealthy.', 'rollback' => 'Sending everyone back to the stable version. The proxy does this by itself when the error rate is too high.', 'Redis' => 'A shared notebook both PHP and the proxy can read. The slice size is written there, so changing it here changes it live.']">
  <x-slot:promise><code>{{ $path }}</code> is normally answered by PHP (stable). The proxy sends a slice of visitors to Go (the canary) instead. If the canary starts failing, the proxy sets the slice back to 0 by itself. You can watch it happen.</x-slot:promise>
@unless ($canary)<p class="err">No canary route in <code>config/laneshift.php</code>.</p>@endunless

  <x-pb.step title="Choose the slice" say="Drag the slider to pick what percent of visitors go to the canary, then press Apply. PHP writes the number to Redis and the proxy picks it up within 2 seconds.">
    <div id="pb-split" data-pct="{{ $canary['percent'] ?? 20 }}"></div>
    <div class="row"><input id="pct" type="range" min="0" max="100" value="{{ $canary['percent'] ?? 20 }}" style="flex:1;min-width:160px" aria-label="Canary percent"><span id="pctv" class="badge">{{ $canary['percent'] ?? 20 }}%</span><button id="apply">Apply (PHP writes Redis)</button></div>
    <div class="mut" id="state">…</div>
  </x-pb.step>

  <x-pb.step title="Send 40 visitors" say="Each request is one visitor. Every dot below is a real request: it leaves the proxy and lands on the lane that answered it, read from the <code>X-Laneshift-Canary</code> header.">
    <div class="row"><button id="send">Send 40 requests</button><span id="msg" class="mut"></span></div>
    <div class="lanecols">
      <div class="card"><span class="badge php">php (stable)</span><div id="nrust" style="font:600 28px var(--font-mono)">0</div><div class="bar"><i id="brust" style="background:var(--php)"></i></div></div>
      <div class="card"><span class="badge go">go (canary)</span><div id="ngo" style="font:600 28px var(--font-mono)">0</div><div class="bar"><i id="bgo" style="background:var(--go)"></i></div></div>
      <div class="card"><span class="badge bad">errors (5xx)</span><div id="nerr" style="font:600 28px var(--font-mono)">0</div></div>
    </div>
  </x-pb.step>

  <x-pb.step title="Break the canary and watch the rollback" say="Press the red-ish button to make Go answer <code>500</code>, then send 40 visitors again. Once more than <b>{{ round(100 * ($canary['rollback']['max_error_rate'] ?? 0.3)) }}%</b> of at least <b>{{ $canary['rollback']['min_requests'] ?? 10 }}</b> canary requests fail within {{ $canary['rollback']['window_seconds'] ?? 60 }} s, the slice slides back to 0.">
    <div class="row"><button id="fail" class="alt">Make the Go canary fail</button></div>
    <div id="toast" class="card" hidden><span class="badge bad">rolled back</span> <span id="toasttext"></span></div>
    <p class="pb-hint">Rule in <code>config/laneshift.php</code>: <code>max_error_rate {{ $canary['rollback']['max_error_rate'] ?? '0.3' }}</code>, <code>min_requests {{ $canary['rollback']['min_requests'] ?? 10 }}</code>, <code>window_seconds {{ $canary['rollback']['window_seconds'] ?? 60 }}</code>.</p>
  </x-pb.step>

  <x-slot:after>
    <x-pb.sect title="The proxy's own console" say="The same numbers, live, from the proxy itself.">
      <iframe src="/__laneshift/console" title="Laneshift live console" style="width:100%;height:700px;border:1px solid var(--border);border-radius:var(--radius);background:#08090a"></iframe>
      <p class="mut">Full page: <a href="/__laneshift/console" target="_blank" rel="noopener">/__laneshift/console</a>.</p>
    </x-pb.sect>
  </x-slot:after>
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
async function state(){const j=await (await fetch('/demo/canary-live/state')).json(), s=j.state;
  $('state').innerHTML=s?`Redis <code>${j.key.slice(-40)}</code>: percent <b>${s.percent}</b>${s.rolled_back_at?` · <span style="color:var(--bad)">rolled back ${new Date(s.rolled_back_at*1000).toLocaleTimeString()}: ${s.reason||''}</span>`:''}`:'No Redis state yet: the proxy uses the config value.';
  if(s&&s.rolled_back_at){$('toast').hidden=false;$('toasttext').textContent=s.reason||'';$('pct').value=s.percent;$('pctv').textContent=s.percent+'%';}else $('toast').hidden=true;}
$('apply').onclick=async()=>{await fetch('/demo/canary-live/percent',{method:'POST',headers:H,body:JSON.stringify({percent:+$('pct').value})});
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
