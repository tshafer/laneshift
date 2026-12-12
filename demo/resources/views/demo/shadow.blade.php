@extends('layout')
@section('title','Shadow requests')
@section('content')
<h1>Shadow requests</h1>
<p class="lead"><code>/api/v2/*</code> is served by Rust. Because the route has <code>shadow: true</code>, the proxy also replays each GET to PHP in the background and records whether status and body match, and the latency of each side. The report is <code>{{ $path }}</code>.</p>
<div class="row"><button id="gen">Send 10 requests to /api/v2/products</button><span id="gstat" class="mut"></span><button class="alt" id="refresh">Refresh report</button></div>
<div id="shadow-data" aria-live="polite"><p class="mut">Loading the report…</p></div>
@endsection
@push('scripts')<script>
const loadData=()=>fetch('/demo/shadow/data',{credentials:'same-origin'}).then(r=>r.text()).then(h=>{document.getElementById('shadow-data').innerHTML=h;});
document.getElementById('refresh').onclick=loadData;loadData();
document.getElementById('gen').onclick=async()=>{const s=document.getElementById('gstat');let lanes=new Set();
 for(let i=0;i<10;i++){const r=await lane('/api/v2/products?q='+['lamp','mug','clock','tray','wool','brass','maple','slate','bottle','stool'][i]);lanes.add(r.lane);s.textContent=`sent ${i+1}/10, answered by ${[...lanes]}`;}

 setTimeout(loadData,800);};
</script>@endpush
