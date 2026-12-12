@extends('layout')
@section('title','Signed URLs')
@section('content')
<h1>Signed URLs</h1>
<p class="lead">Laravel's <code>URL::temporarySignedRoute</code> is an HMAC-SHA256 of the URL with <code>APP_KEY</code>. The Go lane signs and verifies the same way, so a link made in one lane opens in the other. Make a link, open it, then change a character and see the 403.</p>
<div class="row">signed by <select id="by" aria-label="Signing lane"><option>go</option><option>php</option></select> for <select id="to" aria-label="Target lane"><option>go</option><option>php</option></select>
 id <input id="id" value="7" size="4" aria-label="Id"> expires in <select id="ttl" aria-label="Expiry"><option value="0">never</option><option value="60" selected>60 s</option><option value="2">2 s</option></select> <button id="mk">Make link</button></div>
<div id="made" class="card out"></div>
<div class="row"><input id="u" size="70" aria-label="Signed URL" placeholder="the link appears here"> <button id="open">Open it</button> <button id="tamper" class="alt">Tamper then open</button></div>
<div id="opened" class="card out"></div>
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
