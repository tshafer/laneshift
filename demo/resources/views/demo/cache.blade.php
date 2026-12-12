@extends('layout')
@section('title','Shared cache and lock')
@section('content')
<h1>Shared cache and lock</h1>
<p class="lead">Rust and Go read and write the same Redis keys Laravel uses. <strong>Remember</strong>: the first lane to miss computes the value (it takes 400 ms); the others hit. <strong>Lock</strong>: one lane holds <code>demo-lock</code> for 3 s while the others try to get it.</p>
<h2>Cache::remember across lanes</h2>
<div class="row"><button id="flush" class="alt">Forget the key (via PHP)</button>
@foreach (['php','rust','go'] as $l)<button data-rem="{{ $l }}">Remember via {{ $l }}</button>@endforeach</div>
<div class="lanecols">@foreach (['php','rust','go'] as $l)<div id="rem-{{ $l }}" class="card out"><span class="mut">{{ $l }}: not called yet</span></div>@endforeach</div>
<h2>Write in one lane, read in another</h2>
<div class="row"><input id="val" value="hello from the browser" aria-label="Value"> writer: <select id="w"><option>php</option><option>rust</option><option>go</option></select> reader: <select id="r"><option>go</option><option>rust</option><option>php</option></select> <button id="wr">Write then read</button></div>
<div class="lanecols"><div id="wout" class="card out"></div><div id="rout" class="card out"></div></div>
<h2>Lock contention</h2>
<div class="row">holder: <select id="holder"><option>php</option><option>rust</option><option>go</option></select> <button id="lk">Hold the lock 3 s and let the others try</button></div>
<div class="lanecols"><div id="lk-php" class="card out"></div><div id="lk-rust" class="card out"></div><div id="lk-go" class="card out"></div></div>
@endsection
@push('scripts')<script>
document.querySelectorAll('[data-rem]').forEach(b=>b.onclick=async()=>{const l=b.dataset.rem;const r=await lane(`/lane/${l}/cache/remember`);
 show('#rem-'+l,r,r.data&&`<span class="badge ${r.data.hit?'ok':'bad'}">${r.data.hit?'cache hit':'miss: computed here'}</span>`);});
document.getElementById('flush').onclick=async()=>{const r=await lane('/lane/php/cache/forget',{method:'POST',json:{key:'remember'}});
 document.querySelectorAll('[id^=rem-]').forEach(e=>e.innerHTML='<span class="mut">key forgotten</span>');};
document.getElementById('wr').onclick=async()=>{const w=wsel('w'),rd=wsel('r'),v=document.getElementById('val').value;
 show('#wout',await lane(`/lane/${w}/cache`,{method:'POST',json:{key:'greeting',value:v}}));
 show('#rout',await lane(`/lane/${rd}/cache?key=greeting`));};
function wsel(id){return document.getElementById(id).value}
document.getElementById('lk').onclick=async()=>{const h=wsel('holder');const others=['php','rust','go'].filter(x=>x!==h);
 document.querySelectorAll('[id^=lk-]').forEach(e=>e.innerHTML='<span class="mut">waiting…</span>');
 const held=lane(`/lane/${h}/lock`,{method:'POST',json:{hold_ms:3000}}).then(r=>show('#lk-'+h,r,'<span class="badge ok">holder</span>'));
 await new Promise(r=>setTimeout(r,500));
 await Promise.all(others.map(async o=>{const r=await lane(`/lane/${o}/lock`,{method:'POST',json:{hold_ms:0}});
  show('#lk-'+o,r,`<span class="badge ${r.data&&r.data.acquired?'ok':'bad'}">${r.data&&r.data.acquired?'got the lock':'lock busy'}</span>`);}));await held;};
</script>@endpush
