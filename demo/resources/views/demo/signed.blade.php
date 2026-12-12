@extends('layout')
@section('title','Signed URLs')
@section('content')
<x-pb.page docs="/docs/features/signed-urls" docs-label="Signed URLs" next="/demo/signed-rust" next-label="Signed URLs (Rust)" title="Signed URLs" :lanes="['go','php']" mod="pb-crypto" eyebrow="Security"
  :terms="['signed URL' => 'A link with a stamp (the <code>signature</code>) built from the link itself plus a secret. Change the link and the stamp no longer fits.', 'HMAC-SHA256' => 'The recipe for the stamp: a one-way mix of the URL and <code>APP_KEY</code>.', 'APP_KEY' => 'The app\'s secret. PHP and Go both know it, so each can make and check the other\'s stamps.', '403' => 'The answer for &ldquo;not allowed&rdquo;. A bad or expired signature gets one.']">
  <x-slot:promise>A link made by one lane opens in the other, and it only works untouched. Make one, open it, then change a single character and watch it get refused.</x-slot:promise>

<x-steps>
<li><b>Make a signed link</b>Choose which lane stamps the link, which lane it points at, and how long it lives.</li>
<li><b>Open it, untouched</b>The lane recomputes the stamp and compares.</li>
<li><b>Tamper, then open</b>This flips one character of the signature before opening.</li>
</x-steps>


  <h2>Make a signed link</h2>
<p class="sec-sub">Choose which lane stamps the link, which lane it points at, and how long it lives. A 2 second life is fun: wait, then open it.</p>
    <div class="row">signed by <select id="by" aria-label="Signing lane"><option>go</option><option>php</option></select> for <select id="to" aria-label="Target lane"><option>go</option><option>php</option></select>
     id <input id="id" value="7" size="4" aria-label="Id"> expires in <select id="ttl" aria-label="Expiry"><option value="0">never</option><option value="60" selected>60 s</option><option value="2">2 s</option></select> <button id="mk">Make link</button></div>
    <div id="made" class="card out"></div>
  
  <h2>Open it, untouched</h2>
<p class="sec-sub">The lane recomputes the stamp and compares. A match means the link is genuine and the page is served.</p>
    <div class="row"><input id="u" size="70" aria-label="Signed URL" placeholder="the link appears here"> <button id="open">Open it</button></div>
  
  <h2>Tamper, then open</h2>
<p class="sec-sub">This flips one character of the signature before opening. Expect a shake and a <code>403</code>.</p>
    <div class="row"><button id="tamper" class="alt">Tamper then open</button></div>
    <div id="opened" class="card out"></div>
  
<x-what>
<p>The stamp is computed from the whole link plus <code>APP_KEY</code>. Changing even one character changes what the stamp should be, so the check fails and the lane answers 403 without ever looking at the file.</p>
</x-what>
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
