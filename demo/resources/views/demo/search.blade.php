@extends('layout')
@section('title','Search lane')
@section('content')
<h1>Search in three lanes</h1>
<p class="lead"><code>/search</code> is routed to the Rust service by the route map; it queries the same database through the structs <code>laneshift:models</code> generated. The Go lane (<code>/lane/go/search</code>) and Eloquent (<code>/lane/php/search</code>) answer the same query for comparison.</p>
<div class="row"><input id="q" value="lamp" aria-label="Query"> <button id="go">Search</button></div>
<div class="lanecols"><div class="card"><h2 style="margin-top:0">GET /search?q=…</h2><div id="rust" class="out"></div></div>
<div class="card"><h2 style="margin-top:0">GET /lane/go/search?q=…</h2><div id="golane" class="out"></div></div>
<div class="card"><h2 style="margin-top:0">GET /lane/php/search?q=…</h2><div id="php" class="out"></div></div></div>
@endsection
@push('scripts')<script>
async function run(){const q=encodeURIComponent(document.getElementById('q').value);
 const [r,g,p]=await Promise.all([lane('/search?q='+q),lane('/lane/go/search?q='+q),lane('/lane/php/search?q='+q)]);
 show('#rust',r); show('#golane',g); show('#php',p);}
document.getElementById('go').onclick=run; run();
</script>@endpush
