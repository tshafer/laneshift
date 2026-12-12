@extends('layout')
@section('title','Crypt and Hash')
@section('content')
<h1>Crypt and Hash</h1>
<p class="lead">The Go lane reads and writes Laravel's encrypted payloads (AES-256-CBC with an HMAC, keyed by <code>APP_KEY</code>) and its bcrypt hashes. Encrypt in one lane and decrypt in the other.</p>
<h2>Crypt::encryptString</h2>
<div class="row"><input id="val" value="a secret from the browser" size="36" aria-label="Value"> encrypt in <select id="enc" aria-label="Encrypting lane"><option>go</option><option>php</option></select> decrypt in <select id="dec" aria-label="Decrypting lane"><option>php</option><option>go</option></select> <button id="cr">Encrypt then decrypt</button></div>
<div class="lanecols"><div id="c1" class="card out"></div><div id="c2" class="card out"></div></div>
<h2>Hash::make and Hash::check</h2>
<div class="row"><input id="pw" value="correct horse" aria-label="Password"> hash in <select id="hm" aria-label="Hashing lane"><option>go</option><option>php</option></select> check in <select id="hc" aria-label="Checking lane"><option>php</option><option>go</option></select> <button id="hs">Hash then check</button></div>
<div class="lanecols"><div id="h1" class="card out"></div><div id="h2" class="card out"></div></div>
@endsection
@push('scripts')<script>
const v=id=>document.getElementById(id).value, P=l=>l==='go'?'/lane/go':'/demo/r3';
document.getElementById('cr').onclick=async()=>{
  const a=await lane(P(v('enc'))+'/crypt',{method:'POST',json:{value:v('val')}}); show('#c1',a);
  if(!a.data||!a.data.payload) return;
  const b=await lane(P(v('dec'))+'/crypt/decrypt',{method:'POST',json:{payload:a.data.payload}});
  show('#c2',b,`<span class="badge ${b.data&&b.data.value===v('val')?'ok':'bad'}">${b.data&&b.data.value===v('val')?'round trip matches':'mismatch'}</span>`);};
document.getElementById('hs').onclick=async()=>{
  const a=await lane(P(v('hm'))+'/hash',{method:'POST',json:{plain:v('pw')}}); show('#h1',a);
  if(!a.data||!a.data.hash) return;
  const b=await lane(P(v('hc'))+'/hash/check',{method:'POST',json:{plain:v('pw'),hash:a.data.hash}});
  show('#h2',b,`<span class="badge ${b.data&&b.data.match?'ok':'bad'}">${b.data&&b.data.match?'hash verifies':'does not verify'}</span>`);};
</script>@endpush
