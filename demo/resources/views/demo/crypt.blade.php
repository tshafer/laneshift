@extends('layout')
@section('title','Crypt and Hash')
@section('content')
<x-pb.page docs="/docs/features/crypt-hash" docs-label="Crypt and Hash" next="/demo/crypt-rust" next-label="Crypt and Hash (Rust)" title="Crypt and Hash" :lanes="['go','php']" mod="pb-crypto" eyebrow="Security"
  :terms="['encrypt / decrypt' => 'Turn readable text into scrambled bytes with a secret key, and back again. Only someone with the key can reverse it.', 'APP_KEY' => 'The shared secret. Both lanes hold it, so what one locks the other can open.', 'AES-256-CBC + HMAC' => 'The lock Laravel uses, plus a tamper check on the scrambled bytes.', 'hash' => 'A one-way scramble for passwords. You can check a guess against it but never recover the password. bcrypt is the recipe.']">
  <x-slot:promise>Laravel's encrypted payloads and password hashes are readable by Go as well as PHP. Lock a message in one lane, unlock it in the other, and see the same words come back.</x-slot:promise>

<x-steps>
<li><b>Encrypt, then decrypt</b>The left panel is the scrambled payload from the first lane.</li>
<li><b>Hash, then check</b>The hash is made in one lane and checked by the other.</li>
</x-steps>


  <h2>Encrypt, then decrypt</h2>
<p class="sec-sub">The left panel is the scrambled payload from the first lane. The right panel is what the second lane read from it.</p>
    <div class="row"><input id="val" value="a secret from the browser" size="36" aria-label="Value"> encrypt in <select id="enc" aria-label="Encrypting lane"><option>go</option><option>php</option></select> decrypt in <select id="dec" aria-label="Decrypting lane"><option>php</option><option>go</option></select> <button id="cr">Encrypt then decrypt</button></div>
    <div class="lanecols"><div id="c1" class="card out"></div><div id="c2" class="card out"></div></div>
  
  <h2>Hash, then check</h2>
<p class="sec-sub">The hash is made in one lane and checked by the other. bcrypt is slow on purpose, so a thief cannot try guesses quickly.</p>
    <div class="row"><input id="pw" value="correct horse" aria-label="Password"> hash in <select id="hm" aria-label="Hashing lane"><option>go</option><option>php</option></select> check in <select id="hc" aria-label="Checking lane"><option>php</option><option>go</option></select> <button id="hs">Hash then check</button></div>
    <div class="lanecols"><div id="h1" class="card out"></div><div id="h2" class="card out"></div></div>
  
<x-what>
<p>Laravel packs the scrambled text, a one-time value and a tamper check into one string. Go knows the same packing, so it can open what PHP sealed and the other way round.</p>
</x-what>
</x-pb.page>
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
