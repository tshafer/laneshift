@extends('layout')
@section('title','Storage: uploads, signed URLs, S3')
@section('content')
<x-pb.page eyebrow="Files" title="Storage" :lanes="['rust','php']" mod="pb-files" docs="/docs/features/storage-broadcasting" docs-label="Storage in Rust" next="/demo/rust-broadcast" next-label="Broadcasting"
  :terms="['disk' => 'A place files are kept. <code>public</code> files can be opened by anyone; <code>private</code> ones need a signed link.', 'signed URL' => 'A link with an expiry and a signature, so only people you gave it to can open it, and only until it expires.', 'presign' => 'Building that signed link on your own server, without asking S3 to do it.']">
<x-slot:promise>Rust stores an upload, PHP lists and serves the very same file. Make a signed link, then change it and watch it refused.</x-slot:promise>

<x-steps>
<li><b>Log in, then upload</b>Use <code>demo@example.com</code> / <code>password</code>, then pick an image.</li>
<li><b>See both lists</b>Rust and PHP list the same disk.</li>
<li><b>Tamper</b>Open the signed link, then open it with a changed signature.</li>
</x-steps>

<h2>1. Upload an image through Rust</h2>
<div class="row"><input id="file" type="file" accept="image/png,image/jpeg,image/gif,image/webp" aria-label="Image"> <button id="up">Upload via Rust</button> <button id="phpput" class="alt">Write a text file from PHP</button></div>
<div id="upout" class="card out"><span class="mut">Pick a png, jpeg, gif or webp (max 2 MB). Anything else is refused by content sniffing.</span></div>

<h2>2. The same disk, seen by both lanes</h2>
<div class="row"><button id="refresh" class="alt">Refresh both lists</button></div>
<div class="lanecols">
  <div class="card"><span class="badge rust">listed by rust</span> <code>Storage::disk('public')-&gt;list('uploads')</code><div id="rustlist" class="out"><span class="mut">loading…</span></div></div>
  <div class="card"><span class="badge php">listed by php</span> <code>Storage::disk('public')-&gt;files('uploads')</code><div id="phplist" class="out">
    @forelse ($files as $f)<div>@if ($f['image'])<img src="{{ $f['php_view'] }}" alt="" width="64" height="64" style="object-fit:cover;vertical-align:middle;border-radius:4px"> @endif<code>{{ $f['path'] }}</code> <span class="mut">{{ $f['bytes'] }} B</span></div>
    @empty <span class="mut">no files yet</span>@endforelse</div></div>
</div>

<h2>3. Signed local URLs (feature 24 format)</h2>
<p class="mut"><code>Disk::temporary_url</code> on a local disk is byte-identical to Laravel's <code>temporarySignedRoute</code>: <code>hmac_sha256(url, APP_KEY)</code> over the URL including <code>expires</code>. Rust serves it and checks it.</p>
<div class="row"><select id="ttl" aria-label="Link lifetime"><option value="60">valid 60 s</option><option value="3">valid 3 s (then wait)</option></select> <button id="mk" class="alt">Make a link for the newest upload</button> <button id="openok">Open it</button> <button id="opentamper" class="alt">Open it with a changed signature</button> <button id="openlate" class="alt">Open it again in 4 s</button></div>
<div id="signout" class="card out"><span class="mut">no link yet</span></div>

<h2>4. S3 presigned URL (SigV4)</h2>
<div class="row"><input id="s3path" value="photos/summer holiday+1.jpg" aria-label="Object key" size="32"> <button id="s3">Presign GET</button></div>
<div id="s3out" class="card out"><span class="mut">Uses throwaway example credentials: the URL is a correctly signed SigV4 query, verified in the crate's tests against the AWS SDK that Laravel uses. Nothing is sent to AWS.</span></div>
<x-what>
<p>The upload uses your Laravel session and CSRF token, checked by Rust. The file name is chosen from the content, never from what the browser called it.</p>
</x-what>
</x-pb.page>
@endsection
@push('scripts')<script>
let links = [];
const card = (f, who) => `<div>${f.image ? `<img src="${esc(f.php_view)}" alt="" width="64" height="64" style="object-fit:cover;vertical-align:middle;border-radius:4px"> ` : ''}<code>${esc(f.path)}</code> <span class="mut">${f.bytes} B</span></div>`;
async function lists() {
  const ttl = document.getElementById('ttl').value;
  const r = await lane('/lane/rust/uploads?ttl=' + ttl); links = (r.data && r.data.files) || [];
  document.getElementById('rustlist').innerHTML = links.length ? links.map(f => card(f)).join('') + `<div class="mut">${r.ms.toFixed(1)} ms, answered by ${esc(r.lane)}</div>` : '<span class="mut">no files yet</span>';
  const p = await lane('/lane/php/storage/list'); const pf = (p.data && p.data.files) || [];
  document.getElementById('phplist').innerHTML = pf.length ? pf.map(f => card(f)).join('') + `<div class="mut">${p.ms.toFixed(1)} ms, answered by ${esc(p.lane)}</div>` : '<span class="mut">no files yet</span>';
}
document.getElementById('refresh').onclick = lists;
document.getElementById('up').onclick = async () => {
  const f = document.getElementById('file').files[0]; if (!f) { document.getElementById('upout').textContent = 'Choose an image first.'; return; }
  const fd = new FormData(); fd.append('file', f);
  const r = await lane('/lane/rust/upload', { method: 'POST', body: fd });
  show('#upout', r, r.data && r.data.stored_as ? `<span class="badge ok">stored as ${esc(r.data.stored_as)}</span>` : ''); await lists();
};
document.getElementById('phpput').onclick = async () => { show('#upout', await lane('/lane/php/storage/put', { method: 'POST', json: {} })); await lists(); };
let cur = null;
document.getElementById('mk').onclick = async () => { await lists(); const f = links.filter(x => x.signed_url).pop(); cur = f ? f.signed_url : null;
  document.getElementById('signout').innerHTML = cur ? `<code style="word-break:break-all">${esc(cur)}</code>` : '<span class="mut">upload something first</span>'; };
// signed URLs carry APP_URL's origin (not necessarily this page's); the signature is checked against APP_URL, so fetch the path only
const open_ = async (u, label) => { if (!u) return; const x = new URL(u, location.href); const r = await fetch(x.pathname + x.search); const ct = r.headers.get('content-type') || ''; const by = r.headers.get('x-served-by') || 'rust';
  document.getElementById('signout').insertAdjacentHTML('beforeend', `<div><span class="badge ${r.ok ? 'ok' : 'bad'}">${label}: HTTP ${r.status}</span> <span class="badge ${by}">answered by ${by}</span> <span class="mut">${esc(ct)}</span></div>`); };
document.getElementById('openok').onclick = () => open_(cur, 'valid');
document.getElementById('opentamper').onclick = () => open_(cur && cur.replace(/signature=./, 'signature=0'), 'tampered');
document.getElementById('openlate').onclick = () => setTimeout(() => open_(cur, 'after 4 s'), 4000);
document.getElementById('s3').onclick = async () => { const r = await lane('/lane/rust/s3/presign?path=' + encodeURIComponent(document.getElementById('s3path').value)); show('#s3out', r); };
lists();
</script>@endpush
