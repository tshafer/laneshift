@extends('layout')
@section('title','Files: uploads, signed URLs, S3')
@section('content')
<h1>Files</h1>
<p class="lead">Log in first (<code>demo@example.com</code> / <code>password</code>): uploads use your Laravel session and CSRF token, checked by the lane you pick. The <span class="badge rust">rust</span> or <span class="badge go">go</span> lane stores an upload on Laravel's <code>public</code> disk with <code>Upload::from_multipart</code> / <code>laneshift.Upload</code>. <span class="badge php">php</span> then lists and serves the very same file with <code>Storage::disk('public')</code>. The file name and extension are chosen from the content, never from what the browser called it.</p>

<h2>1. Upload an image through a lane</h2>
<div class="row">lane: <select id="lane" aria-label="Lane"><option>rust</option><option>go</option></select> <input id="file" type="file" accept="image/png,image/jpeg,image/gif,image/webp" aria-label="Image"> <button id="up">Upload</button> <button id="phpput" class="alt">Write a text file from PHP</button></div>
<div id="upout" class="card out"><span class="mut">Pick a png, jpeg, gif or webp (max 2 MB). Anything else is refused by content sniffing.</span></div>

<h2>2. The same disk, seen by both lanes</h2>
<div class="row"><button id="refresh" class="alt">Refresh both lists</button></div>
<div class="lanecols">
  <div class="card"><span id="lanelbl" class="badge rust">listed by rust</span> <code>Storage::disk('public')-&gt;list('uploads')</code><div id="rustlist" class="out"><span class="mut">loading…</span></div></div>
  <div class="card"><span class="badge php">listed by php</span> <code>Storage::disk('public')-&gt;files('uploads')</code><div id="phplist" class="out">
    @forelse ($files as $f)<div>@if ($f['image'])<img src="{{ $f['php_view'] }}" alt="" width="64" height="64" style="object-fit:cover;vertical-align:middle;border-radius:4px"> @endif<code>{{ $f['path'] }}</code> <span class="mut">{{ $f['bytes'] }} B</span></div>
    @empty <span class="mut">no files yet</span>@endforelse</div></div>
</div>

<h2>3. Signed local URLs (feature 24 format)</h2>
<p class="mut"><code>Disk::temporary_url</code> on a local disk is byte-identical to Laravel's <code>temporarySignedRoute</code>: <code>hmac_sha256(url, APP_KEY)</code> over the URL including <code>expires</code>. the selected lane serves it and checks it.</p>
<div class="row"><select id="ttl" aria-label="Link lifetime"><option value="60">valid 60 s</option><option value="3">valid 3 s (then wait)</option></select> <button id="mk" class="alt">Make a link for the newest upload</button> <button id="openok">Open it</button> <button id="opentamper" class="alt">Open it with a changed signature</button> <button id="openlate" class="alt">Open it again in 4 s</button></div>
<div id="signout" class="card out"><span class="mut">no link yet</span></div>

<h2>4. S3 presigned URL (SigV4)</h2>
<div class="row"><input id="s3path" value="photos/summer holiday+1.jpg" aria-label="Object key" size="32"> <button id="s3">Presign GET</button></div>
<div id="s3out" class="card out"><span class="mut">Uses throwaway example credentials: the URL is a correctly signed SigV4 query, verified in the crate's tests against the AWS SDK that Laravel uses. Nothing is sent to AWS.</span></div>
@endsection
@push('scripts')<script>
let links = []; const L = () => document.getElementById('lane').value;
document.getElementById('lane').onchange = () => lists();
const card = (f, who) => `<div>${f.image ? `<img src="${esc(f.php_view)}" alt="" width="64" height="64" style="object-fit:cover;vertical-align:middle;border-radius:4px"> ` : ''}<code>${esc(f.path)}</code> <span class="mut">${f.bytes} B</span></div>`;
async function lists() {
  const ttl = document.getElementById('ttl').value;
  const r = await lane(`/lane/${L()}/uploads?ttl=` + ttl); const lb = document.getElementById('lanelbl'); lb.className = 'badge ' + r.lane; lb.textContent = 'listed by ' + r.lane; links = (r.data && r.data.files) || [];
  document.getElementById('rustlist').innerHTML = links.length ? links.map(f => card(f)).join('') + `<div class="mut">${r.ms.toFixed(1)} ms, answered by ${esc(r.lane)}</div>` : '<span class="mut">no files yet</span>';
  const p = await lane('/lane/php/storage/list'); const pf = (p.data && p.data.files) || [];
  document.getElementById('phplist').innerHTML = pf.length ? pf.map(f => card(f)).join('') + `<div class="mut">${p.ms.toFixed(1)} ms, answered by ${esc(p.lane)}</div>` : '<span class="mut">no files yet</span>';
}
document.getElementById('refresh').onclick = lists;
document.getElementById('up').onclick = async () => {
  const f = document.getElementById('file').files[0]; if (!f) { document.getElementById('upout').textContent = 'Choose an image first.'; return; }
  const fd = new FormData(); fd.append('file', f);
  const r = await lane(`/lane/${L()}/upload`, { method: 'POST', body: fd });
  show('#upout', r, r.data && r.data.stored_as ? `<span class="badge ok">stored as ${esc(r.data.stored_as)}</span>` : ''); await lists();
};
document.getElementById('phpput').onclick = async () => { show('#upout', await lane('/lane/php/storage/put', { method: 'POST', json: {} })); await lists(); };
let cur = null;
document.getElementById('mk').onclick = async () => { await lists(); const f = links.filter(x => x.signed_url).pop(); cur = f ? f.signed_url : null;
  document.getElementById('signout').innerHTML = cur ? `<code style="word-break:break-all">${esc(cur)}</code>` : '<span class="mut">upload something first</span>'; };
const open_ = async (u, label) => { if (!u) return; const r = await fetch(u); const ct = r.headers.get('content-type') || ''; const by = r.headers.get('x-laneshift-lane') || 'unknown';
  document.getElementById('signout').insertAdjacentHTML('beforeend', `<div><span class="badge ${r.ok ? 'ok' : 'bad'}">${label}: HTTP ${r.status}</span> <span class="badge ${by}">answered by ${by}</span> <span class="mut">${esc(ct)}</span></div>`); };
document.getElementById('openok').onclick = () => open_(cur, 'valid');
document.getElementById('opentamper').onclick = () => open_(cur && cur.replace(/signature=./, 'signature=0'), 'tampered');
document.getElementById('openlate').onclick = () => setTimeout(() => open_(cur, 'after 4 s'), 4000);
document.getElementById('s3').onclick = async () => { const r = await lane(`/lane/${L()}/s3/presign?path=` + encodeURIComponent(document.getElementById('s3path').value)); show('#s3out', r); };
lists();
</script>@endpush
