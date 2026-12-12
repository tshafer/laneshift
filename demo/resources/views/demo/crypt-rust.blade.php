@extends('layout')
@section('title','Crypt and Hash')
@section('content')
<x-pb.page title="Crypt and Hash (Rust)" dio="crypt-hash" :lanes="['rust','php']" mod="pb-crypto" eyebrow="demo / security" :badges="['rust','php']"
  :terms="['encrypt / decrypt' => 'Scramble text with a secret key, and unscramble it again. Without the key the bytes are noise.', 'payload' => 'The scrambled package: the data, a one-time value, and a tamper check, packed together.', 'encrypted cookie' => 'A cookie the browser stores but cannot read. Only the lanes with the key can.', 'hash' => 'A one-way scramble for passwords (bcrypt, argon2id): checkable, never reversible.']">
  <x-slot:promise>Laravel's <code>Encrypter</code> and <code>Hash</code>, in Rust. Whatever one lane produces, the other reads: payloads, encrypted cookies and password hashes.</x-slot:promise>

  <x-pb.step title="Encrypt in one lane, decrypt in the other" say="Watch the left panel settle into ciphertext, then the right one settle back into your words.">
    <div class="row"><input id="text" value="meet me at the loading dock" size="30" aria-label="Text"> encrypt in <select id="encl"><option>rust</option><option>php</option></select>
     decrypt in <select id="decl"><option>php</option><option>rust</option></select> <button id="enc">Encrypt, then decrypt</button></div>
    <div class="lanecols"><div id="eout" class="card out"></div><div id="dout" class="card out"></div></div>
  </x-pb.step>
  <x-pb.step title="An encrypted cookie" say="The cookie is <code>lane_note</code>. PHP's <code>EncryptCookies</code> middleware encrypts what PHP sets; Rust does the same by hand. The browser only ever holds ciphertext. Then corrupt it and see it refused.">
    <div class="row"><input id="note" value="set by the browser's favourite lane" size="30" aria-label="Cookie value"> set it with <select id="cset"><option>rust</option><option>php</option></select>
     read it with <select id="cget"><option>php</option><option>rust</option></select> <button id="ck">Set, then read</button> <button id="ckx" class="alt">Corrupt the cookie, then read</button></div>
    <div class="lanecols"><div id="cs" class="card out"></div><div id="cg" class="card out"></div></div>
    <div class="card"><strong>What the browser stores</strong> <span class="mut">(HttpOnly, so this is the Set-Cookie value the lane reported)</span><pre id="craw">-</pre></div>
  </x-pb.step>
  <x-pb.step title="Password hashes" say="Right password should verify, wrong one should not. bcrypt takes a moment on purpose.">
    <div class="row"><input id="pw" value="correct horse battery staple" size="28" aria-label="Password"> hash in <select id="hl"><option>rust</option><option>php</option></select>
     check in <select id="hc"><option>php</option><option>rust</option></select> <button id="hs">Hash, then check</button></div>
    <div class="lanecols"><div id="hout" class="card out"></div><div id="cout" class="card out"></div></div>
  </x-pb.step>
</x-pb.page>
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
