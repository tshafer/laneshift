@extends('layout')
@section('title','Response cache')
@section('content')
<x-pb.page title="Response cache" dio="response-cache" :lanes="['php']" mod="pb-cache" eyebrow="demo / caching" :badges="['php']"
  :terms="['cache' => 'A saved copy of an answer, so the same question is not worked out twice.', 'HIT / MISS' => 'HIT: the proxy answered from its saved copy. MISS: it had none, so PHP did the work.', 'TTL' => 'Time to live: how long a saved copy is kept. Here, 60 seconds.', 'tag' => 'A label on saved copies (here <code>products</code>) so you can throw away a whole group at once.']">
  <x-slot:promise>The proxy remembers the product catalog for 60 seconds, so PHP is only asked once. Change a price and the memory is wiped on purpose: the next request is fresh again.</x-slot:promise>

  <x-pb.step title="Ask for the catalog" say="The first request is a <code>MISS</code>: nobody has asked yet, so PHP builds the answer. Watch the rail: the dot goes all the way to the PHP block.">
    <div class="row"><button id="get">GET catalog</button></div>
    <div class="pb-cachecard" aria-live="polite"><div id="pb-flip" class="pb-flipcard" data-s="none"><b>—</b><span>not asked yet</span></div>
      <div class="pb-ttl" title="time left on the saved copy"><i id="pb-ttl"></i><span id="pb-ttl-t">no saved copy</span></div></div>
    <div id="cat" class="card out"><span class="mut">not fetched yet</span></div>
  </x-pb.step>
  <x-pb.step title="Ask again" say="Press the same button. This time it is a <code>HIT</code>: the proxy answers by itself and the dot turns around at the proxy. The <code>generated_at</code> time in the body does not change, which proves PHP did nothing.">
    <div class="row"><button class="alt" onclick="get.click()">GET catalog again</button><span class="pb-hint">same request as step 1: watch the card above flip</span></div>
  </x-pb.step>
  <x-pb.step title="Change a price, and the cache forgets" say="This button runs a PHP action: it changes one price, then calls <code>Laneshift\Cache::forgetTag('products')</code>. Every saved copy with that tag is thrown away. Now go back to step 1: it is a <code>MISS</code> again, with the new price.">
    <div class="row"><button id="upd" class="alt">Update a product price (PHP calls forgetTag)</button></div>
    <div id="upd-out" class="card out"></div>
    <p class="pb-hint">Terminal version: <code>php artisan laneshift:cache:forget --tag=products</code> or <code>--all</code>.</p>
  </x-pb.step>
</x-pb.page>
@endsection
@push('scripts')<script>
get.onclick=async()=>{const t=performance.now();const res=await fetch('/demo/rcache/catalog',{headers:{Accept:'application/json'}});const body=await res.text();const ms=performance.now()-t;
 const c=res.headers.get('X-Laneshift-Cache')||'(none: proxy cache not active)';
 cat.innerHTML=`<div class="who"><span class="badge ${c==='HIT'?'ok':'bad'}">${esc(c)}</span> ${c==='HIT'?'<span class="badge go">served by the proxy</span>':badge(res.headers.get('X-Served-By')||'php')} <span class="ms">${ms.toFixed(1)} ms</span></div><pre></pre>`;
 cat.querySelector('pre').textContent=JSON.stringify(JSON.parse(body),null,2);};
upd.onclick=async()=>show('#upd-out',await lane('/demo/rcache/product',{method:'POST',json:{}}),'<span class="mut">tag products forgotten</span>');
</script>@endpush
