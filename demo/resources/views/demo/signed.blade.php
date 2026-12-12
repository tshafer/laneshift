@extends('layout')
@section('title','Signed URLs')
@section('content')
<x-pb.page title="Signed URLs" dio="signed-urls" :lanes="['go','php']" mod="pb-crypto" eyebrow="demo / security" :badges="['go','php']"
  :terms="['signed URL' => 'A link with a stamp (the <code>signature</code>) built from the link itself plus a secret. Change the link and the stamp no longer fits.', 'HMAC-SHA256' => 'The recipe for the stamp: a one-way mix of the URL and <code>APP_KEY</code>.', 'APP_KEY' => 'The app\'s secret. PHP and Go both know it, so each can make and check the other\'s stamps.', '403' => 'The answer for &ldquo;not allowed&rdquo;. A bad or expired signature gets one.']">
  <x-slot:promise>A link made by one lane opens in the other, and it only works untouched. Make one, open it, then change a single character and watch it get refused.</x-slot:promise>

  <x-pb.step title="Make a signed link" say="Choose which lane stamps the link, which lane it points at, and how long it lives. A 2 second life is fun: wait, then open it.">
    <div class="row">signed by <select id="by" aria-label="Signing lane"><option>go</option><option>php</option></select> for <select id="to" aria-label="Target lane"><option>go</option><option>php</option></select>
     id <input id="id" value="7" size="4" aria-label="Id"> expires in <select id="ttl" aria-label="Expiry"><option value="0">never</option><option value="60" selected>60 s</option><option value="2">2 s</option></select> <button id="mk">Make link</button></div>
    <div id="made" class="card out"></div>
  </x-pb.step>
  <x-pb.step title="Open it, untouched" say="The lane recomputes the stamp and compares. A match means the link is genuine and the page is served.">
    <div class="row"><input id="u" size="70" aria-label="Signed URL" placeholder="the link appears here"> <button id="open">Open it</button></div>
  </x-pb.step>
  <x-pb.step title="Tamper, then open" say="This flips one character of the signature before opening. Expect a shake and a <code>403</code>.">
    <div class="row"><button id="tamper" class="alt">Tamper then open</button></div>
    <div id="opened" class="card out"></div>
  </x-pb.step>
</x-pb.page>
@endsection
@push('scripts')<script>
const v=id=>document.getElementById(id).value;
document.getElementById('mk').onclick=async()=>{
  const by=v('by'), path=by==='go'?'/lane/go/signed/make':'/demo/r3/signed/make';
  const r=await lane(`${path}?target=${v('to')}&id=${encodeURIComponent(v('id'))}&ttl=${v('ttl')}`);
  show('#made',r); if(r.data&&r.data.url) document.getElementById('u').value=r.data.url;};
async function openIt(u){const r=await lane(u); const expired=r.status===403&&/expired/i.test(r.body);
  show('#opened',r,`<span class="badge ${r.ok?'ok':'bad'}">${r.ok?'signature accepted':'rejected'}</span>`);}
document.getElementById('open').onclick=()=>openIt(v('u'));
document.getElementById('tamper').onclick=()=>{const u=v('u').replace(/signature=([0-9a-f])/,(m,c)=>'signature='+(c==='0'?'1':'0'));
  document.getElementById('u').value=u; openIt(u);};
</script>@endpush
