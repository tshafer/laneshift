@extends('layout')
@section('title','Search lane')
@section('content')
<h1>Search → Rust lane</h1>
<p class="lead"><code>/search</code> is routed to the Rust service, which queries the same database through the structs <code>laneshift:models</code> generated. The same query is also run through Eloquent at <code>/lane/php/search</code> for comparison.</p>
<div class="row"><input id="q" value="lamp" aria-label="Query"> <button id="go">Search</button></div>
<div class="lanecols"><div class="card"><h2 style="margin-top:0">GET /search?q=…</h2><div id="rust" class="out"></div></div>
<div class="card"><h2 style="margin-top:0">GET /lane/php/search?q=…</h2><div id="php" class="out"></div></div></div>
@endsection
@push('scripts')<script>
async function run(){const q=encodeURIComponent(document.getElementById('q').value);
 show('#rust',await lane('/search?q='+q)); show('#php',await lane('/lane/php/search?q='+q));}
document.getElementById('go').onclick=run; run();
</script>@endpush
