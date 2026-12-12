@extends('layout')
@section('title','Storage, broadcasting, cache tags')
@section('content')
<x-pb.page eyebrow="Files" title="Storage, broadcasting and cache tags" :lanes="['go']" mod="pb-files" docs="/docs/features/storage" docs-label="Storage" next="/demo/rust-storage" next-label="Storage (Rust)"
  :terms="['disk' => 'A place files are kept. <code>public</code> files can be opened by anyone; <code>private</code> ones need a signed link.', 'signed URL' => 'A link with an expiry and a signature, so only people you gave it to can open it, and only until it expires.', 'presign' => 'Building that signed link on your own server, without asking S3 to do it.', 'broadcast' => 'Telling every open browser tab that something happened, over a WebSocket.']">
<x-slot:promise>Upload a file, open it with and without its signed link, and send a live message. Everything here is answered by the Go lane.</x-slot:promise>

<x-steps>
<li><b>Upload a file</b>Pick a disk and a file, then press Upload. A progress bar shows the steps.</li>
<li><b>Tamper with the link</b>Fetch the file unsigned or with a changed signature and watch it get refused.</li>
<li><b>Broadcast</b>Send an event and watch the ripple.</li>
</x-steps>

<h2>1. Storage: upload, list, signed URLs</h2>
<p class="mut"><code>Upload.FromMultipart</code> stores a file under a random 40-character name, like Laravel's <code>store()</code>. The <b>private</b> disk only serves requests carrying a valid <code>temporary_url</code> signature (HMAC with your <code>APP_KEY</code>, the same format Laravel signs).</p>
<div class="row">
  <select id="disk" aria-label="Disk"><option value="demo-public">demo-public (public)</option><option value="demo-private">demo-private (private)</option></select>
  <input type="file" id="file" aria-label="File to upload">
  <button id="up">Upload</button><button id="ls" class="alt">List</button>
</div>
<div id="st-out" class="out card"></div>
<div class="row"><button id="open-plain" class="alt" disabled>Fetch last file without a signature</button>
  <button id="open-signed" class="alt" disabled>Fetch with its temporary URL</button>
  <button id="open-bad" class="alt" disabled>Fetch with a tampered signature</button></div>
<div id="fetch-out" class="out card"></div>

<h2>2. S3 temporary URL (SigV4 presign)</h2>
<p class="mut">Pure computation, no S3 contacted. With no <code>s3</code> disk in your config it uses labelled <b>sample</b> credentials, so you see the shape, not a working link.</p>
<div class="row"><button id="s3">Presign GET (15 min)</button></div>
<div id="s3-out" class="out card"></div>

<h2>3. Broadcasting (Pusher / Reverb protocol)</h2>
<p class="mut" id="bc-mode">…</p>
<div class="row"><input id="ch" value="demo-orders" aria-label="Channel"> <input id="ev" value="OrderShipped" aria-label="Event">
  <button id="send">Broadcast::event</button><button id="rx" class="alt">What arrived</button></div>
<div id="bc-out" class="out card"></div>
<p class="mut">Authorisation is per channel, like <code>routes/channels.php</code>: <code>private-orders.{id}</code> only for the logged-in user with that id, <code>presence-room.*</code> for any logged-in user, everything else denied. The demo only publishes to <code>demo-…</code> channels.</p>
<div class="row"><input id="authch" value="private-orders.{{ auth()->id() ?? 1 }}" aria-label="Channel to authorise"> <button id="auth">Broadcast::auth (needs shop login)</button>
  <button id="authp" class="alt">presence-room.1</button></div>
<div id="auth-out" class="out card"></div>

<h2>4. Response-cache tags</h2>
<p class="mut">The Go lane tags <code>/lane/go/tagged</code> with <code>X-Laneshift-Cache-Tags: demo-tagged</code>; the proxy caches it (route option <code>cache</code>) and indexes the entry in <code>laneshift:rctag:demo-tagged</code>. <code>ForgetTag</code> deletes every entry under the tag atomically.</p>
<div class="row"><button id="tg">GET /lane/go/tagged</button><button id="fg" class="alt">ResponseCache.ForgetTag("demo-tagged")</button></div>
<div id="tg-out" class="out card"></div>
<x-what>
<p>Uploads go to <code>/lane/go/*</code>, are stored under a random name, and signatures are checked with your <code>APP_KEY</code>. Each panel shows the raw answer and which lane replied.</p>
</x-what>
</x-pb.page>
@endsection
@push('scripts')<script>
const $=id=>document.getElementById(id), D={'X-Laneshift-Demo':'1'};
let last=null;
const diskQ=()=>'?disk='+encodeURIComponent($('disk').value);
function fileLinks(r){ if(r.data&&r.data.files){const f=r.data.files[r.data.files.length-1]; last=f?{...f,disk:r.data.disk}:null;} else if(r.data&&r.data.stored_path){last={path:r.data.stored_path,url:r.data.url,temporary_url:r.data.temporary_url};}
  ['open-plain','open-signed','open-bad'].forEach(i=>$(i).disabled=!last); }
$('up').onclick=async()=>{const f=$('file').files[0]; if(!f){show('#st-out',{ok:false,status:0,lane:'—',ms:0,body:'{"error":"choose a file first"}'});return;}
  const fd=new FormData(); fd.append('file',f); const r=await lane('/lane/go/storage/upload'+diskQ(),{method:'POST',headers:D,body:fd}); show('#st-out',r); fileLinks(r);};
$('ls').onclick=async()=>{const r=await lane('/lane/go/storage/list'+diskQ()); show('#st-out',r); fileLinks(r);};
// signed URLs carry APP_URL's origin, not necessarily this page's: fetch the path only
async function probe(label,url){const x=new URL(url,location.href); const r=await lane(x.pathname+x.search); r.body=r.body.slice(0,300); show('#fetch-out',r,`<span class="mut">${esc(label)}</span>`);}
const base=u=>u.split('?')[0];
$('open-plain').onclick=()=>last&&probe('no signature',base(last.temporary_url));
$('open-signed').onclick=()=>last&&probe('valid signature',last.temporary_url);
$('open-bad').onclick=()=>last&&probe('tampered signature',last.temporary_url.slice(0,-1)+(last.temporary_url.endsWith('0')?'1':'0'));
$('s3').onclick=async()=>show('#s3-out',await lane('/lane/go/storage/s3'));

(async()=>{const r=await lane('/lane/go/round3'); const b=r.data&&r.data.broadcast; if(b) $('bc-mode').textContent=b.mode==='loopback'
  ? `No Reverb or Pusher is configured, so the Go lane receives its own events: it POSTs a signed request to http://${b.host}:${b.port}/apps/${b.app_id}/events and verifies the signature the way Reverb would. That is the real protocol, but the receiver is the demo's, not a websocket server.`
  : `Sending to ${b.scheme}://${b.host}:${b.port} (app ${b.app_id}, driver ${b.driver}).`;})();
$('send').onclick=async()=>{const r=await lane('/lane/go/broadcast/event',{method:'POST',headers:D,json:{channel:$('ch').value,event:$('ev').value,data:{id:7,at:new Date().toISOString()}}}); show('#bc-out',r);};
$('rx').onclick=async()=>show('#bc-out',await lane('/lane/go/broadcast/received'));
const auth=async ch=>show('#auth-out',await lane('/lane/go/broadcast/auth',{method:'POST',headers:{...D,'Content-Type':'application/x-www-form-urlencoded'},body:new URLSearchParams({channel_name:ch,socket_id:'1234.5678'}).toString()}),'<span class="mut">log in at /login first</span>');
$('auth').onclick=()=>auth($('authch').value); $('authp').onclick=()=>auth('presence-room.1');

$('tg').onclick=async()=>{const t=performance.now(); const res=await fetch('/lane/go/tagged',{credentials:'same-origin'}); const text=await res.text();
  const r={ok:res.ok,status:res.status,lane:res.headers.get('X-Served-By')||'unknown',ms:performance.now()-t,body:text};
  show('#tg-out',r,`<span class="mut">X-Laneshift-Cache: <b>${esc(res.headers.get('X-Laneshift-Cache')||'(absent: the proxy has no response cache for this route)')}</b></span>`);};
$('fg').onclick=async()=>show('#tg-out',await lane('/lane/go/tagged/forget',{method:'POST',headers:D}));
</script>@endpush
