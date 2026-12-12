@extends('layout')
@section('title','Push: Pusher / Reverb broadcasting')
@section('content')
<h1>Push</h1>
<p class="lead">The <span class="badge rust">rust</span> or <span class="badge go">go</span> lane (your pick below) calls <code>Broadcast::event</code>: it signs <code>POST /apps/{id}/events</code> exactly like Laravel's <code>PusherBroadcaster</code> (<code>body_md5</code>, HMAC-SHA256) and a Pusher-protocol server delivers it to this page over WebSocket. Log in first (<code>demo@example.com</code> / <code>password</code>): sending and channel auth use your Laravel session.</p>
<p class="mut" id="mode">Receiver: this demo has no Reverb configured, so the chosen lane runs a small Pusher-protocol receiver (HTTP API + WebSocket). Set <code>REVERB_APP_ID/KEY/SECRET/HOST/PORT</code> and start <code>php artisan reverb:start</code> to send to the real thing; the request below does not change.</p>

<h2>1. Connect and subscribe</h2>
<div class="row">lane: <select id="lane" aria-label="Lane"><option>rust</option><option>go</option></select> <button id="conn">Connect WebSocket</button> <span id="sock" class="badge">not connected</span></div>
<div class="row">
  <button data-sub="demo.public" class="alt">Subscribe public</button>
  <button data-sub="private-demo.orders" class="alt">Subscribe private (needs auth)</button>
  <button data-sub="presence-demo.room" class="alt">Join presence</button>
</div>
<div id="subs" class="card out"><span class="mut">no subscriptions</span></div>

<h2>2. Broadcast from the lane</h2>
<div class="row"><select id="chan" aria-label="Channel"><option>demo.public</option><option>private-demo.orders</option><option>presence-demo.room</option></select>
 <input id="evt" value="OrderShipped" aria-label="Event name" size="14"> <input id="msg" value="order #42 shipped" aria-label="Message" size="22">
 <label><input id="excl" type="checkbox"> exclude my socket (<code>socket_id</code>)</label> <button id="send">Broadcast</button></div>
<div class="lanecols">
  <div class="card"><strong>Signed request</strong><div id="req" class="out"><span class="mut">nothing sent yet</span></div></div>
  <div class="card"><strong>Delivery</strong><div id="del" class="out"><span class="mut">nothing sent yet</span></div></div>
</div>
<h2>3. Received by this browser</h2>
<div id="frames" class="card out"><span class="mut">frames appear here</span></div>
@endsection
@push('scripts')<script>
const L = () => document.getElementById('lane').value; let ws = null, sid = null; const subs = new Set(); const csrf = document.querySelector('meta[name=csrf-token]').content;
const log = (cls, t) => { const f = document.getElementById('frames'); if (f.querySelector('.mut')) f.innerHTML = ''; f.insertAdjacentHTML('afterbegin', `<div><span class="badge ${cls}">${new Date().toLocaleTimeString()}</span> <code>${esc(t)}</code></div>`); };
const renderSubs = () => document.getElementById('subs').innerHTML = subs.size ? [...subs].map(s => `<span class="badge ok">${esc(s)}</span>`).join(' ') : '<span class="mut">no subscriptions</span>';
document.getElementById('lane').onchange = () => { if (ws) ws.close(); };  // each lane has its own receiver: sockets and sends must use the same one
document.getElementById('conn').onclick = () => {
  if (ws) ws.close(); ws = new WebSocket((location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + `/lane/${L()}/broadcast/ws`); const wl = L();
  ws.onmessage = (e) => { const m = JSON.parse(e.data);
    if (m.event === 'pusher:connection_established') { sid = JSON.parse(m.data).socket_id; const s = document.getElementById('sock'); s.className = 'badge ok'; s.textContent = 'connected, socket_id ' + sid; }
    else if (m.event === 'pusher_internal:subscription_succeeded') { subs.add(m.channel); renderSubs(); log('ok', 'subscribed ' + m.channel + (m.channel.startsWith('presence-') ? ' members ' + m.data : '')); }
    else log(m.event === 'pusher:error' ? 'bad' : wl, m.event + ' ' + (m.channel || '') + ' ' + (m.data || '')); };
  ws.onclose = () => { const s = document.getElementById('sock'); s.className = 'badge'; s.textContent = 'closed'; subs.clear(); renderSubs(); sid = null; };
};
document.querySelectorAll('[data-sub]').forEach(b => b.onclick = async () => {
  if (!sid) { log('bad', 'connect first'); return; }
  const channel = b.dataset.sub; const data = { channel };
  if (/^(private|presence)-/.test(channel)) {
    const r = await fetch(`/lane/${L()}/broadcast/auth`, { method: 'POST', credentials: 'same-origin', headers: { 'X-CSRF-TOKEN': csrf, 'Content-Type': 'application/x-www-form-urlencoded', Accept: 'application/json' }, body: new URLSearchParams({ socket_id: sid, channel_name: channel }) });
    const j = await r.json(); log(r.ok ? L() : 'bad', 'auth ' + r.status + ' ' + JSON.stringify(j));
    if (!r.ok) return; Object.assign(data, j);
  }
  ws.send(JSON.stringify({ event: 'pusher:subscribe', data }));
});
document.getElementById('send').onclick = async () => {
  const r = await lane(`/lane/${L()}/broadcast`, { method: 'POST', json: { channel: chan.value, event: evt.value, message: msg.value, socket_id: excl.checked ? sid : null } });
  const d = r.data || {}, q = d.request;
  document.getElementById('mode').innerHTML = 'Receiver: ' + esc(d.receiver || 'unknown');
  document.getElementById('req').innerHTML = q ? `${badge(r.lane)} <pre style="white-space:pre-wrap;word-break:break-all">${esc(q.method + ' ' + q.url + '\n\nbody: ' + q.body + '\nbody_md5: ' + q.body_md5 + '\n\nstring to sign:\n' + q.string_to_sign + '\n\nauth_signature: ' + q.auth_signature)}</pre>` : `<pre>${esc(r.body)}</pre>`;
  document.getElementById('del').innerHTML = `<span class="badge ${r.ok ? 'ok' : 'bad'}">HTTP ${r.status}</span> <span class="ms">${d.ms ? d.ms.toFixed(1) : '?'} ms</span><pre>${esc(JSON.stringify(d.delivery || d.response || d.error || r.body, null, 2))}</pre>`;
};
</script>@endpush
