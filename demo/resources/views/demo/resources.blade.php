@extends('layout')
@section('title','Resources and pagination')
@section('content')
<h1>Resources and pagination</h1>
<p class="lead">The Go lane answers with Laravel's JSON resource shape: <code>data</code>, <code>links</code>, <code>meta</code>, for <code>paginate()</code>, <code>simplePaginate()</code> and <code>cursorPaginate()</code>. The page links it hands out point back at the Go lane, so a client can follow them like any Laravel API.</p>
<div class="row">kind <select id="kind" aria-label="Paginator"><option value="length">paginate</option><option value="simple">simplePaginate</option><option value="cursor">cursorPaginate</option></select>
 per page <input id="pp" value="5" size="3" aria-label="Per page"> <button id="go">Fetch first page</button> <button id="prev" class="alt" disabled>Previous</button> <button id="next" class="alt" disabled>Next</button></div>
<div id="out" class="card out"></div>
<div id="rows" class="card"></div>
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
