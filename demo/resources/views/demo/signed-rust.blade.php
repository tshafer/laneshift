@extends('layout')
@section('title','Signed URLs')
@section('content')
<h1>Signed URLs</h1>
<p class="lead">A link signed by one lane is verified by another. The signature is Laravel's own: <code>hmac_sha256(url, APP_KEY)</code> over the URL with its query sorted and <code>expires</code> included. PHP signs with <code>URL::temporarySignedRoute</code>; Rust with <code>Signed::make</code>; Go with <code>Signed.Make</code>. Both verify with the same rules (<code>hasValidSignature</code>), including <code>APP_PREVIOUS_KEYS</code>.</p>

<h2>1. Sign a download link</h2>
<div class="row">signer: <select id="signer"><option>rust</option><option>go</option><option>php</option></select>
 file: <input id="fname" value="report.txt" size="14" aria-label="File name"> valid for <input id="ttl" type="number" value="20" min="1" max="3600" style="width:5em" aria-label="Seconds"> s
 <button id="sign">Sign</button></div>
<div id="signed" class="card out"><span class="mut">nothing signed yet</span></div>

<h2>2. Verify it</h2>
<div class="row">verifier: <select id="verifier"><option>php</option><option>rust</option><option>go</option></select>
 <button id="verify">Verify the link</button> <button id="tamper" class="alt">Change the file name, then verify</button> <button id="dl" class="alt">Open the real download route</button></div>
<div id="vout" class="card out"><span class="mut">sign a link first</span></div>

<h2>3. Matrix: every signer against every verifier</h2>
<div class="row"><button id="matrix">Run all nine (and a tampered link each)</button></div>
<div class="card"><table id="mtable"><tr><th>Signed by</th><th>Verified by</th><th>Untouched</th><th>Tampered</th></tr></table></div>
<p class="mut">Expired links fail too: sign one for 3 seconds, wait, verify. The download route behind <code>/lane/php/signed/download/{id}</code> uses Laravel's <code>signed</code> middleware; <code>/lane/rust/signed/download/{id}</code> and <code>/lane/go/signed/download/{id}</code> check the same thing in Rust and Go. Both answer 403 for a bad or expired signature.</p>
@endsection
@push('scripts')<script>
let link = null;
const q = (id) => document.getElementById(id).value;
const sign = (l) => lane(`/lane/${l}/signed/link?name=${encodeURIComponent(q('fname'))}&ttl=${encodeURIComponent(q('ttl'))}`);
const verify = (l, url) => lane(`/lane/${l}/signed/verify`, {method: 'POST', json: {url}});
const tamper = (url) => url.replace(/name=[^&]*/, 'name=stolen.txt');
document.getElementById('sign').onclick = async () => {
  const r = await sign(q('signer')); link = r.data && r.data.url;
  show('#signed', r, link ? `<a href="${esc(link)}" target="_blank" rel="noopener">open link</a>` : '');
};
document.getElementById('verify').onclick = async () => {
  if (!link) return show('#vout', {lane: 'none', ok: false, status: 0, ms: 0, body: 'sign a link first'});
  const r = await verify(q('verifier'), link);
  show('#vout', r, `<span class="badge ${r.data && r.data.valid ? 'ok' : 'bad'}">${r.data && r.data.valid ? 'valid' : esc(r.data ? r.data.reason : 'error')}</span>`);
};
document.getElementById('tamper').onclick = async () => {
  if (!link) return;
  const r = await verify(q('verifier'), tamper(link));
  show('#vout', r, `<span class="badge ${r.data && r.data.valid ? 'ok' : 'bad'}">${r.data && r.data.valid ? 'valid' : esc(r.data ? r.data.reason : 'error')}</span>`);
};
document.getElementById('dl').onclick = async () => {
  if (!link) return;
  const r = await lane(link);
  show('#vout', r, `<span class="mut">GET on the signed URL itself, answered by ${esc(r.lane)}</span>`);
};
document.getElementById('matrix').onclick = async () => {
  const t = document.getElementById('mtable'); t.innerHTML = t.rows[0].outerHTML;
  const cell = (r) => `<span class="badge ${r.data && r.data.valid ? 'ok' : 'bad'}">${r.data && r.data.valid ? 'valid' : esc(r.data ? r.data.reason : 'error')}</span>`;
  for (const s of ['php', 'rust', 'go']) {
    const url = (await sign(s)).data.url;
    for (const v of ['php', 'rust', 'go']) {
      const [a, b] = [await verify(v, url), await verify(v, tamper(url))];
      t.insertAdjacentHTML('beforeend', `<tr><td><span class="badge ${s}">${s}</span></td><td><span class="badge ${v}">${v}</span></td><td>${cell(a)}</td><td>${cell(b)}</td></tr>`);
    }
  }
};
</script>@endpush
