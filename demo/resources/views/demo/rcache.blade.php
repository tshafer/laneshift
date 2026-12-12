@extends('layout')
@section('title','Response cache')
@section('content')
<h1>Response cache with tag invalidation</h1>
<p class="lead">The proxy caches <code>GET /demo/rcache/catalog</code> for 60 s (route option <code>cache: {ttl: 60, tags: ['products']}</code>). The first request is a <code>MISS</code> answered by PHP; repeats are a <code>HIT</code> served by the proxy with the same <code>generated_at</code>. The update button runs a PHP action that changes a price and calls <code>Laneshift\Cache::forgetTag('products')</code>; the next request is a <code>MISS</code> again.</p>
<div class="row"><button id="get">GET catalog</button><button id="upd" class="alt">Update a product price (PHP calls forgetTag)</button></div>
<div id="cat" class="card out"><span class="mut">not fetched yet</span></div>
<div id="upd-out" class="card out"></div>
<p class="mut">From a terminal: <code>php artisan laneshift:cache:forget --tag=products</code> or <code>--all</code>.</p>
@endsection
@push('scripts')<script>
get.onclick=async()=>{const t=performance.now();const res=await fetch('/demo/rcache/catalog',{headers:{Accept:'application/json'}});const body=await res.text();const ms=performance.now()-t;
 const c=res.headers.get('X-Laneshift-Cache')||'(none: proxy cache not active)';
 cat.innerHTML=`<div class="who"><span class="badge ${c==='HIT'?'ok':'bad'}">${esc(c)}</span> ${c==='HIT'?'<span class="badge">served from the proxy cache</span> ':''}${badge(res.headers.get('X-Laneshift-Lane')||'?')} <span class="ms">${ms.toFixed(1)} ms</span></div><pre></pre>`;
 cat.querySelector('pre').textContent=JSON.stringify(JSON.parse(body),null,2);};
upd.onclick=async()=>show('#upd-out',await lane('/demo/rcache/product',{method:'POST',json:{}}),'<span class="mut">tag products forgotten</span>');
</script>@endpush
