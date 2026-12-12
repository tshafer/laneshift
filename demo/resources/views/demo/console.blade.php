@extends('layout')
@section('title','Live console')
@section('content')
<h1>Live console</h1>
<p class="lead">The proxy serves its own console at <a href="/__laneshift/console">/__laneshift/console</a> (loopback only, or a bearer token) and the JSON behind it at <code>/__laneshift/stats</code>. <code>php artisan laneshift:top</code> prints the same numbers as a terminal table. Generate some traffic on the other pages, then refresh.</p>
<div class="row"><button id="topbtn">Run <code>laneshift:top --once</code></button><button id="jsonbtn" class="alt">GET /__laneshift/stats</button></div>
<div id="top-out" class="card out"><span class="mut">not run yet</span></div>
<div id="json-out" class="card out"></div>
@endsection
@push('scripts')<script>
topbtn.onclick=async()=>{const r=await lane('/demo/console/top');show('#top-out',r,'');document.querySelector('#top-out pre').textContent=r.data.output;};
jsonbtn.onclick=async()=>show('#json-out',await lane('/__laneshift/stats'));
</script>@endpush
