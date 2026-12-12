@extends('layout')
@section('title','Crypt and Hash')
@section('content')
<h1>Crypt and Hash</h1>
<p class="lead">Laravel's <code>Encrypter</code> (AES-256-CBC with HMAC, or GCM) and <code>Hash</code> (bcrypt, argon2id), in PHP, Rust and Go. Whatever one lane produces, the other reads: payloads, encrypted cookies, password hashes.</p>

<h2>1. Encrypt in one lane, decrypt in the other</h2>
<div class="row"><input id="text" value="meet me at the loading dock" size="30" aria-label="Text"> encrypt in <select id="encl"><option>rust</option><option>go</option><option>php</option></select>
 decrypt in <select id="decl"><option>php</option><option>rust</option><option>go</option></select> <button id="enc">Encrypt, then decrypt</button></div>
<div class="lanecols"><div id="eout" class="card out"></div><div id="dout" class="card out"></div></div>

<h2>2. An encrypted cookie, round trip with PHP</h2>
<p class="mut">The cookie is <code>lane_note</code>. PHP's <code>EncryptCookies</code> middleware encrypts what PHP sets and decrypts what arrives; the Rust and Go lanes do the same by hand with <code>encrypt_cookie</code> / <code>EncryptCookie</code> (HMAC name prefix included). The browser only ever holds ciphertext.</p>
<div class="row"><input id="note" value="set by the browser's favourite lane" size="30" aria-label="Cookie value"> set it with <select id="cset"><option>rust</option><option>go</option><option>php</option></select>
 read it with <select id="cget"><option>php</option><option>rust</option><option>go</option></select> <button id="ck">Set, then read</button> <button id="ckx" class="alt">Corrupt the cookie, then read</button></div>
<div class="lanecols"><div id="cs" class="card out"></div><div id="cg" class="card out"></div></div>
<div class="card"><strong>What the browser stores</strong> <span class="mut">(document.cookie cannot see it: HttpOnly, so this is the Set-Cookie value the lane reported)</span><pre id="craw">-</pre></div>

<h2>3. Password hashes</h2>
<div class="row"><input id="pw" value="correct horse battery staple" size="28" aria-label="Password"> hash in <select id="hl"><option>rust</option><option>go</option><option>php</option></select>
 check in <select id="hc"><option>php</option><option>rust</option><option>go</option></select> <button id="hs">Hash, then check</button></div>
<div class="lanecols"><div id="hout" class="card out"></div><div id="cout" class="card out"></div></div>
@endsection
@push('scripts')<script>
const v = (id) => document.getElementById(id).value;
document.getElementById('enc').onclick = async () => {
  const e = await lane(`/lane/${v('encl')}/crypt/encrypt`, {method: 'POST', json: {text: v('text')}});
  show('#eout', e);
  if (!e.data) return;
  const d = await lane(`/lane/${v('decl')}/crypt/decrypt`, {method: 'POST', json: {payload: e.data.payload}});
  show('#dout', d, `<span class="badge ${d.ok ? 'ok' : 'bad'}">${d.ok ? 'decrypted' : 'rejected'}</span>`);
};
let cookieValue = null;
document.getElementById('ck').onclick = async () => {
  const s = await lane(`/lane/${v('cset')}/crypt/cookie`, {method: 'POST', json: {value: v('note')}});
  show('#cs', s); cookieValue = s.data && s.data.cookie_value;
  document.getElementById('craw').textContent = cookieValue || '(PHP encrypts at the edge of the response: the browser has the ciphertext, this page does not see it)';
  const g = await lane(`/lane/${v('cget')}/crypt/cookie`);
  show('#cg', g, `<span class="badge ${g.data && g.data.value ? 'ok' : 'bad'}">${g.data && g.data.value ? 'read OK' : 'rejected'}</span>`);
};
document.getElementById('ckx').onclick = async () => {
  // a client-side cookie of the same name overrides nothing the lane trusts: the MAC fails and the value is null
  document.cookie = 'lane_note=' + encodeURIComponent('eyJpdiI6IkFBQUEiLCJ2YWx1ZSI6IkJCQkIiLCJtYWMiOiJub3BlIiwidGFnIjoiIn0=') + '; path=/';
  const g = await lane(`/lane/${v('cget')}/crypt/cookie`);
  show('#cg', g, `<span class="badge ${g.data && g.data.value ? 'ok' : 'bad'}">${g.data && g.data.value ? 'read OK' : 'forged cookie rejected'}</span>`);
};
document.getElementById('hs').onclick = async () => {
  document.getElementById('hout').innerHTML = document.getElementById('cout').innerHTML = '<span class="mut">hashing (bcrypt is slow on purpose)…</span>';
  const h = await lane(`/lane/${v('hl')}/hash/make`, {method: 'POST', json: {plain: v('pw')}});
  show('#hout', h);
  if (!h.data) return;
  const c = await lane(`/lane/${v('hc')}/hash/check`, {method: 'POST', json: {plain: v('pw'), hashed: h.data.hash}});
  const w = await lane(`/lane/${v('hc')}/hash/check`, {method: 'POST', json: {plain: v('pw') + '!', hashed: h.data.hash}});
  show('#cout', c, `<span class="badge ${c.data && c.data.check ? 'ok' : 'bad'}">right password: ${c.data && c.data.check}</span> <span class="badge ${w.data && !w.data.check ? 'ok' : 'bad'}">wrong password: ${w.data && w.data.check}</span>`);
};
</script>@endpush
