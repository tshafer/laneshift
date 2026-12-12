@extends('layout')
@section('title','Resources and pagination')
@section('content')
<x-pb.page eyebrow="Lists" title="Resources and pagination" :lanes="['go']" mod="pb-forms" docs="/docs/features/resources" docs-label="Resources and pagination" next="/demo/resources-rust" next-label="Resources (Rust)"
  :terms="['resource' => 'Laravel&rsquo;s standard JSON shape for a list: <code>data</code> (the items), <code>links</code> (where next/previous are) and <code>meta</code> (counts).', 'pagination' => 'Splitting a long list into pages. <code>paginate</code> knows the total; <code>simplePaginate</code> only knows if there is a next page; <code>cursorPaginate</code> remembers a bookmark instead of a page number.', 'cursor' => 'A bookmark string that says &ldquo;continue after this item&rdquo;. It is more stable than page numbers when the list changes.']">
<x-slot:promise>The Go lane answers lists in Laravel&rsquo;s own JSON shape, and the next/previous links it hands out point back at Go. Page through and watch the pages flip.</x-slot:promise>

<x-steps>
<li><b>Fetch the first page</b>Pick a paginator and a page size, then press the first button.</li>
<li><b>Turn the page</b>Next and Previous follow the links Go gave you.</li>
<li><b>Try another kind</b>Switch to <code>cursorPaginate</code> and compare the links.</li>
</x-steps>

<h2>Try it</h2>
<div class="row">kind <select id="kind" aria-label="Paginator"><option value="length">paginate</option><option value="simple">simplePaginate</option><option value="cursor">cursorPaginate</option></select>
 per page <input id="pp" value="5" size="3" aria-label="Per page"> <button id="go">Fetch first page</button> <button id="prev" class="alt" disabled>Previous</button> <button id="next" class="alt" disabled>Next</button></div>
<div id="out" class="card out"></div>
<div id="rows" class="card"></div>
<x-what>
<p>Each answer has <code>data</code>, <code>links</code> and <code>meta</code>. The buttons do not build addresses themselves: they follow <code>links.next</code> and <code>links.prev</code> exactly as any API client would.</p>
</x-what>
</x-pb.page>
@endsection
@push('scripts')<script>
let cur=null;const q=id=>document.getElementById(id);
async function fetchUrl(u){const r=await lane(u);cur=r.data;show('#out',r);
 q('rows').innerHTML=r.data&&r.data.data?'<table>'+r.data.data.map(p=>`<tr><td>${esc(p.id)}</td><td>${esc(p.name)}</td><td>${esc(p.price)}</td></tr>`).join('')+'</table>':'';
 const l=(r.data&&r.data.links)||{},m=(r.data&&r.data.meta)||{};
 q('prev').disabled=!(l.prev||m.prev_page_url);q('next').disabled=!(l.next||m.next_page_url);}
q('go').onclick=()=>fetchUrl(`/lane/go/resources?kind=${q('kind').value}&per_page=${encodeURIComponent(q('pp').value)}`);
const follow=k=>()=>{const u=new URL(cur.links[k],location.href);fetchUrl(u.pathname+u.search);};
q('next').onclick=follow('next');q('prev').onclick=follow('prev');
</script>@endpush
