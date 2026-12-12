@extends('layout')
@section('title','Export lane')
@section('content')
<x-demo-page eyebrow="Routing" title="Export, answered by Go" lanes="go" terms="lane,proxy" docs="/docs/features/route-map" docs-label="Mapping a path to Go" next="/demo/session" next-label="One session, three lanes">
<x-slot:promise>Download your product list as CSV or JSON. A Go lane builds the file and streams it, so large exports never tie up your PHP workers.</x-slot:promise>

<x-steps>
<li><b>Preview</b>Press “Preview CSV here” to fetch the first lines without leaving the page.</li>
<li><b>Download</b>“Download products.csv” saves the full file. “Open products.json” shows the JSON version.</li>
<li><b>Check the lane</b>The panel's <b>served-by</b> chip should say <code>go</code>.</li>
</x-steps>

<h2>Get the file</h2>
<p class="sec-sub"><code>/export/*</code> is mapped to the Go lane in the route map.</p>
<div class="row"><a class="btn" href="/export/products.csv" download>Download products.csv</a> <a class="btn alt" href="/export/products.json" target="_blank">Open products.json</a>
<button id="prev">Preview CSV here</button></div>
<x-panel id="out" title="GET /export/products.csv  (first 8 lines)" />

<x-what>
<p>The proxy sent <code>/export/products.csv</code> straight to Go. Go read the products table and wrote CSV rows as it went, instead of building the whole file in memory first.</p>
<p>The preview only shows the first lines so the page stays short; the download button gets everything.</p>
</x-what>
</x-demo-page>
@endsection
@push('scripts')<script>
document.getElementById('prev').onclick=async()=>{const r=await lane('/export/products.csv');
 r.body=r.body.split('\n').slice(0,8).join('\n')+'\n…'; show('#out',r,`<span class="mut">${r.ok?'':'failed'}</span>`);};
</script>@endpush
