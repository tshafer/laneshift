@extends('layout')
@section('title','Export lane')
@section('content')
<h1>Export → Go lane</h1>
<p class="lead"><code>/export/*</code> is served by the Go lane. Download the files or preview them here. <code>/lane/go/*</code> is a second Go route (see the session, cache and queue pages).</p>
<div class="row"><a class="btn" href="/export/products.csv" download>Download products.csv</a> <a class="btn alt" href="/export/products.json" target="_blank">Open products.json</a>
<button id="prev">Preview CSV here</button></div>
<div id="out" class="out card"></div>
@endsection
@push('scripts')<script>
document.getElementById('prev').onclick=async()=>{const r=await lane('/export/products.csv');
 r.body=r.body.split('\n').slice(0,8).join('\n')+'\n…'; show('#out',r,`<span class="mut">${r.ok?'':'failed'}</span>`);};
</script>@endpush
