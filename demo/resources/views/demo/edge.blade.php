@extends('layout')
@section('title','Edge: streams, tracing, rate limit')
@section('content')
<h1>Edge: streams, tracing, rate limit</h1>
<p class="lead">Everything on this page goes through <code>laneshift-proxy</code> (this page itself is served by it too). Nothing here is simulated: each panel shows what the browser actually received, timed with <code>performance.now()</code>.</p>

<h2>1. Server-Sent Events</h2>
<p class="mut">8 ticks, 500 ms apart. If the proxy buffered, all events would arrive at once at about 4 s. Flushed correctly, the offsets climb steadily.</p>
<div class="lanecols">
@foreach (['php','rust','go'] as $l)
<div class="card"><span class="badge {{ $l }}">{{ $l }}</span> <button data-sse="{{ $l }}">Start</button>
<pre id="sse-{{ $l }}" style="min-height:11em">idle</pre></div>
@endforeach
</div>

<h2>2. WebSocket</h2>
<p class="mut">Upgrade tunnelled by the proxy to the lane. PHP under <code>artisan serve</code> has no WebSocket server, so there is no PHP panel: that lane honestly stays out.</p>
<div class="lanecols">
@foreach (['rust','go'] as $l)
<div class="card"><span class="badge {{ $l }}">{{ $l }}</span> <button data-ws="{{ $l }}">Connect</button>
<div class="row"><input id="wsin-{{ $l }}" value="hello" size="14"><button data-wssend="{{ $l }}" disabled>Send</button></div>
<pre id="ws-{{ $l }}" style="min-height:8em">closed</pre></div>
@endforeach
</div>

<h2>3. Request id and traceparent</h2>
<p class="mut">The proxy mints (or keeps) <code>X-Laneshift-Request-Id</code>, joins or starts a W3C trace and gives the lane a new span id. Each lane's <code>/ping</code> echoes what it received.</p>
<div class="row"><button id="trace">Ping php, rust and go with one traceparent</button><span id="tstat" class="mut"></span></div>
<div class="card" style="overflow:auto"><table id="ttable"><tr><th>Lane</th><th>Request id (response header)</th><th>Trace id</th><th>traceparent the lane saw</th><th>Parent matches?</th></tr></table></div>
<h3>Access log, same trace</h3>
<p class="mut">From <code>{{ $accessLog }}</code>, written by the proxy as JSON lines.</p>
<div class="card" style="overflow:auto"><table id="logtable"><tr><th>Time</th><th>Lane</th><th>Request</th><th>Status</th><th>ms</th><th>Kind</th><th>Span</th><th>Parent span</th></tr></table></div>

<h2>4. Edge rate limit</h2>
@if ($limit)
<p>Route <code>{{ $limitPath }}</code> allows <strong>{{ $limit['max'] }}</strong> requests per <strong>{{ $limit['window'] }} s</strong> per client IP. The proxy counts in Redis under the same key Laravel's <code>RateLimiter</code> uses, so PHP sees the same counter.</p>
@else
<p class="err">No route has a <code>rate_limit</code> in <code>config/laneshift.php</code>.</p>
@endif
<div class="row"><button id="burst">Fire 8 requests at {{ $limitPath }}</button><button id="phphit" class="alt">PHP: RateLimiter::hit()</button><button id="clear" class="alt">PHP: RateLimiter::clear()</button><span id="rstat" class="mut"></span></div>
<div class="card" style="overflow:auto"><table id="rtable"><tr><th>#</th><th>Status</th><th>Served by</th><th>X-RateLimit-Remaining</th><th>Retry-After</th></tr></table></div>
<div class="card"><strong>What PHP's RateLimiter sees</strong><pre id="phpview">…</pre></div>
@endsection
@push('scripts')<script>
const $=id=>document.getElementById(id), t0=()=>performance.now();
const esc=s=>String(s).replace(/[&<>]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]));

// SSE
document.querySelectorAll('[data-sse]').forEach(b=>b.onclick=()=>{
  const l=b.dataset.sse, out=$('sse-'+l), start=t0(); out.textContent='connecting…';
  const es=new EventSource(`/lane/${l}/sse?count=8&interval=500`); let n=0;
  es.addEventListener('tick',e=>{const d=JSON.parse(e.data);out.textContent=(n++?out.textContent:'')+`+${Math.round(t0()-start).toString().padStart(5)} ms  tick ${d.n}/${d.of}\n`;});
  es.addEventListener('done',e=>{out.textContent+='done (stream closed by lane)';es.close();});
  es.onerror=()=>{if(es.readyState===2||n===0){out.textContent+='\nerror / closed';es.close();}};
});

// WebSocket
const socks={};
document.querySelectorAll('[data-ws]').forEach(b=>b.onclick=()=>{
  const l=b.dataset.ws, out=$('ws-'+l), send=document.querySelector(`[data-wssend=${l}]`);
  if(socks[l]){socks[l].close();return;}
  out.textContent='connecting…';
  const s=new WebSocket(`${location.protocol==='https:'?'wss':'ws'}://${location.host}/lane/${l}/ws`); socks[l]=s;
  s.onopen=()=>{out.textContent='open\n';b.textContent='Close';send.disabled=false;};
  s.onmessage=e=>{out.textContent+='← '+e.data+'\n';};
  s.onclose=e=>{out.textContent+=`closed (code ${e.code})`;b.textContent='Connect';send.disabled=true;delete socks[l];};
  s.onerror=()=>{out.textContent+='error\n';};
});
document.querySelectorAll('[data-wssend]').forEach(b=>b.onclick=()=>{const l=b.dataset.wssend,v=$('wsin-'+l).value;
  socks[l]?.send(v);$('ws-'+l).textContent+='→ '+v+'\n';});

// trace
const hex=n=>[...crypto.getRandomValues(new Uint8Array(n))].map(x=>x.toString(16).padStart(2,'0')).join('');
$('trace').onclick=async()=>{
  const tid=hex(16), pid=hex(8), tp=`00-${tid}-${pid}-01`, tb=$('ttable');
  tb.innerHTML=tb.rows[0].outerHTML; $('tstat').textContent='sent traceparent '+tp;
  for(const l of ['php','rust','go']){
    const r=await fetch(`/lane/${l}/ping`,{headers:{traceparent:tp}}), j=await r.json();
    const seen=j.traceparent||'', ok=seen.split('-')[1]===tid;
    tb.insertAdjacentHTML('beforeend',`<tr><td><span class="badge ${l}">${l}</span></td><td><code>${esc(r.headers.get('x-laneshift-request-id')||'')}</code></td><td><code>${esc(r.headers.get('x-laneshift-trace-id')||'')}</code></td><td><code>${esc(seen)}</code></td><td><span class="badge ${ok?'ok':'bad'}">${ok?'same trace, new span':'differs'}</span></td></tr>`);
  }
  setTimeout(async()=>{const d=await (await fetch('/demo/edge/log?trace='+tid)).json(), lt=$('logtable');
    lt.innerHTML=lt.rows[0].outerHTML;
    if(!d.available){lt.insertAdjacentHTML('beforeend','<tr><td colspan="8" class="mut">No access log at '+esc(d.path)+' (start the proxy with run.sh).</td></tr>');return;}
    d.rows.forEach(r=>lt.insertAdjacentHTML('beforeend',`<tr><td>${esc((r.ts||'').slice(11,23))}</td><td><span class="badge ${esc(r.lane||'')}">${esc(r.lane||'?')}</span></td><td><code>${esc(r.method)} ${esc(r.path)}</code></td><td>${r.status}</td><td>${r.duration_ms}</td><td>${esc(r.kind)}</td><td><code>${esc(r.span_id)}</code></td><td><code>${esc(r.parent_span_id||'')}</code></td></tr>`));
    if(!d.rows.length)lt.insertAdjacentHTML('beforeend','<tr><td colspan="8" class="mut">No lines for that trace yet.</td></tr>');
  },400);
};

// rate limit
async function phpview(){const j=await (await fetch('/demo/edge/limiter')).json();
  $('phpview').textContent=`client ip     ${j.ip}\nredis key     ${j.key}\nattempts()    ${j.attempts}\navailableIn() ${j.available_in} s`;}
const post=(u)=>fetch(u,{method:'POST',headers:{'X-CSRF-TOKEN':document.querySelector('meta[name=csrf-token]')?.content||''}}).then(r=>r.json());
$('burst').onclick=async()=>{const tb=$('rtable');tb.innerHTML=tb.rows[0].outerHTML;
  for(let i=1;i<=8;i++){const r=await fetch('{{ $limitPath }}'),ok=r.status===200;
    tb.insertAdjacentHTML('beforeend',`<tr><td>${i}</td><td><span class="badge ${ok?'ok':'bad'}">${r.status}</span></td><td>${esc(r.headers.get('x-served-by')||'lane '+(r.headers.get('x-laneshift-lane')||'?'))}</td><td>${esc(r.headers.get('x-ratelimit-remaining')??'')}</td><td>${esc(r.headers.get('retry-after')??'')}</td></tr>`);}
  phpview();};
$('phphit').onclick=async()=>{await post('/demo/edge/limiter/hit');phpview();};
$('clear').onclick=async()=>{await post('/demo/edge/limiter/clear');phpview();};
phpview();
</script>@endpush
