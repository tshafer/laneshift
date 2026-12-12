@extends('layout')
@section('title','Resources and pagination')
@section('content')
<h1>API resources and pagination</h1>
<p class="lead">The products API, paginated. <strong>Rust</strong> and <strong>Go</strong> build Laravel's <code>JsonResource::collection($paginator)</code> body (<code>data</code>, <code>links</code>, <code>meta</code>) by hand; <strong>PHP</strong> returns the real thing from Eloquent. Pick a paginator, page through, and watch the two stay identical.</p>
<div class="row">paginator: <select id="kind"><option value="length">paginate (length aware)</option><option value="simple">simplePaginate</option><option value="cursor">cursorPaginate</option></select>
 per page <input id="per" type="number" value="4" min="1" max="50" style="width:4.5em" aria-label="Per page">
 <button id="go">Load page 1 from all three</button> <button id="prev" class="alt" disabled>Previous</button> <button id="next" class="alt" disabled>Next</button>
 <span id="same" class="badge"></span></div>
<div class="lanecols"><div id="rust" class="card out"></div><div id="golane" class="card out"></div><div id="php" class="card out"></div></div>
<p class="mut">Compared after swapping <code>/lane/rust/</code> and <code>/lane/go/</code> for <code>/lane/php/</code> in the URLs, the only thing that is allowed to differ. Cursors are Laravel's own base64 JSON, so a cursor minted by one lane works in the other.</p>
@endsection
@push('scripts')<script>
const v = (id) => document.getElementById(id).value;
let links = {};
const url = (l, extra) => `/lane/${l}/products/page?kind=${v('kind')}&per_page=${v('per')}${extra || ''}`;
// Paging follows the Rust lane's links; the same page is then requested from Go and PHP by swapping the lane in the path.
const as = (u, l) => u.replace(/\/lane\/(php|rust|go)\//, `/lane/${l}/`);
async function load(rustUrl) {
  const [r, g, p] = await Promise.all(['rust', 'go', 'php'].map((l) => lane(rustUrl ? as(rustUrl, l) : url(l))));
  const meta = (x) => x.data && x.data.meta ? `<span class="badge ok">${x.data.data.length} rows</span> <span class="mut">${'current_page' in x.data.meta ? 'page ' + x.data.meta.current_page : 'cursor'}${'total' in x.data.meta ? ' of ' + x.data.meta.last_page + ' (' + x.data.meta.total + ' products)' : ''}</span>` : '';
  show('#rust', r, meta(r)); show('#golane', g, meta(g)); show('#php', p, meta(p));
  const norm = (x) => JSON.stringify(x.data).replace(/\/lane\/(rust|go)\//g, '/lane/php/');
  const same = r.ok && g.ok && p.ok && norm(r) === norm(p) && norm(g) === norm(p);
  const s = document.getElementById('same'); s.className = 'badge ' + (same ? 'ok' : 'bad'); s.textContent = same ? 'identical' : 'different';
  links = (r.data && r.data.links) || {};
  document.getElementById('prev').disabled = !links.prev; document.getElementById('next').disabled = !links.next;
}
document.getElementById('go').onclick = () => load();
document.getElementById('next').onclick = () => load(links.next.replace(location.origin, ''));
document.getElementById('prev').onclick = () => load(links.prev.replace(location.origin, ''));
</script>@endpush
