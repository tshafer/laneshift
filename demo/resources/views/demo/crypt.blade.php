@extends('layout')
@section('title','Crypt and Hash')
@section('content')
<x-pb.page title="Crypt and Hash" dio="crypt-hash" :lanes="['go','php']" mod="pb-crypto" eyebrow="demo / security" :badges="['go','php']"
  :terms="['encrypt / decrypt' => 'Turn readable text into scrambled bytes with a secret key, and back again. Only someone with the key can reverse it.', 'APP_KEY' => 'The shared secret. Both lanes hold it, so what one locks the other can open.', 'AES-256-CBC + HMAC' => 'The lock Laravel uses, plus a tamper check on the scrambled bytes.', 'hash' => 'A one-way scramble for passwords. You can check a guess against it but never recover the password. bcrypt is the recipe.']">
  <x-slot:promise>Laravel's encrypted payloads and password hashes are readable by Go as well as PHP. Lock a message in one lane, unlock it in the other, and see the same words come back.</x-slot:promise>

  <x-pb.step title="Encrypt, then decrypt" say="The left panel is the scrambled payload from the first lane. The right panel is what the second lane read from it.">
    <div class="row"><input id="val" value="a secret from the browser" size="36" aria-label="Value"> encrypt in <select id="enc" aria-label="Encrypting lane"><option>go</option><option>php</option></select> decrypt in <select id="dec" aria-label="Decrypting lane"><option>php</option><option>go</option></select> <button id="cr">Encrypt then decrypt</button></div>
    <div class="lanecols"><div id="c1" class="card out"></div><div id="c2" class="card out"></div></div>
  </x-pb.step>
  <x-pb.step title="Hash, then check" say="The hash is made in one lane and checked by the other. bcrypt is slow on purpose, so a thief cannot try guesses quickly.">
    <div class="row"><input id="pw" value="correct horse" aria-label="Password"> hash in <select id="hm" aria-label="Hashing lane"><option>go</option><option>php</option></select> check in <select id="hc" aria-label="Checking lane"><option>php</option><option>go</option></select> <button id="hs">Hash then check</button></div>
    <div class="lanecols"><div id="h1" class="card out"></div><div id="h2" class="card out"></div></div>
  </x-pb.step>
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
