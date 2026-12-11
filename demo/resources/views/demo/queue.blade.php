@extends('layout')
@section('title','Queue bridge')
@section('content')
<h1>Queue bridge</h1>
<p class="lead">Pick who pushes a job and who runs it. Every combination goes through the same Redis queue Laravel uses. A job “runs in php” when <code>php artisan queue:work</code> handles it, and “runs in rust/go” when that lane's worker does. The table below is read from the database the job handlers write to.</p>
<div class="card"><table><tr><th>pushed by ↓ / runs in →</th><th>php</th><th>rust</th><th>go</th></tr>
@foreach (['php','rust','go'] as $from)<tr><td><span class="badge {{ $from }}">{{ $from }}</span></td>
@foreach (['php','rust','go'] as $to)<td><button class="alt" data-from="{{ $from }}" data-to="{{ $to }}">push</button></td>@endforeach</tr>@endforeach</table>
<div id="push" class="out"></div></div>
<h2>Jobs that ran (newest first) <span class="mut" id="stamp"></span></h2>
<div class="card"><table id="ev"><tr><th>#</th><th>pushed by</th><th>ran in</th><th>kind</th><th>payload</th><th>at</th></tr></table></div>
@endsection
@push('scripts')<script>
const b=(l)=>`<span class="badge ${l}">${l}</span>`;
async function refresh(){const r=await lane('/demo/events');if(!r.data)return;
 document.getElementById('ev').innerHTML='<tr><th>#</th><th>pushed by</th><th>ran in</th><th>kind</th><th>payload</th><th>at</th></tr>'+
 r.data.map(e=>`<tr><td>${e.id}</td><td>${b(e.origin)}</td><td>${b(e.ran_in)}</td><td>${esc(e.kind)}</td><td><code>${esc(JSON.stringify(e.payload))}</code></td><td>${e.at}</td></tr>`).join('');
 document.getElementById('stamp').textContent='updated '+new Date().toLocaleTimeString();}
document.querySelectorAll('[data-from]').forEach(btn=>btn.onclick=async()=>{
 const r=await lane(`/lane/${btn.dataset.from}/queue`,{method:'POST',json:{target:btn.dataset.to,note:`${btn.dataset.from} → ${btn.dataset.to} at ${new Date().toLocaleTimeString()}`}});
 show('#push',r);setTimeout(refresh,800);});
refresh();setInterval(refresh,2000);
</script>@endpush
