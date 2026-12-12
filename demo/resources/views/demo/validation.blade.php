@extends('layout')
@section('title','Validation')
@section('content')
<x-pb.page eyebrow="Forms" title="Validation" :lanes="['go','php']" mod="pb-forms" docs="/docs/features/validation" docs-label="Validation" next="/demo/validation-rust" next-label="Validation (Rust)"
  :terms="['validation rules' => 'A list like <code>required|string|min:2</code> that says what a form field must look like.', '422' => 'The answer for &ldquo;I understood you, but your data is not acceptable&rdquo;. It carries one message per broken field.', 'unique' => 'A rule that checks the database, so a value (like the slug) cannot be used twice.']">
<x-slot:promise>The same rules run in Laravel and in Go. Send bad data, watch each broken field pop up as a red chip, and see that both lanes say the same thing.</x-slot:promise>

<x-steps>
<li><b>Submit the bad form</b>Every field is wrong on purpose. The slug <code>brass-lamp</code> is already taken.</li>
<li><b>Read the chips</b>One chip per broken field, in Laravel&rsquo;s own wording.</li>
<li><b>Fix it</b>Press &ldquo;Fill valid data&rdquo; and submit again: the chips disappear.</li>
</x-steps>

<h2>Try it</h2>
<p class="sec-sub">Go produces Laravel&rsquo;s messages and 422 body, rules like <code>alpha_dash|unique:products,slug</code>, <code>between</code>, <code>confirmed</code> and <code>tags.*</code>.</p>
<form id="f" class="card">
 <div class="row"><label>Name <input name="name" value="A"></label> <label>Email <input name="email" value="nobody"></label> <label>Slug <input name="slug" value="brass-lamp"></label> <label>Age <input name="age" value="12"></label></div>
 <div class="row"><label>Website <input name="website" value="not a url"></label> <label>Password <input name="password" type="password" value="short"></label> <label>Confirm <input name="password_confirmation" type="password" value="different"></label></div>
 <div class="row"><label>Tags (comma separated) <input name="tags" value="ok, bad tag"></label> <button>Validate in both lanes</button> <button type="button" id="good" class="alt">Fill valid data</button></div>
</form>
<div class="lanecols"><div id="vg" class="card out"></div><div id="vp" class="card out"></div></div>
<x-what>
<p>The browser sent the same JSON to the Go lane and to PHP. Each lane ran the rule list and answered <code>422</code> with an <code>errors</code> object. The badge says whether Go&rsquo;s answer matches Laravel&rsquo;s exactly.</p>
</x-what>
</x-pb.page>
@endsection
@push('scripts')<script>
const f=document.getElementById('f');
function body(){const d=Object.fromEntries(new FormData(f));
 const o={name:d.name,email:d.email,slug:d.slug,age:/^\d+$/.test(d.age)?+d.age:d.age,password:d.password,password_confirmation:d.password_confirmation,tags:d.tags.split(',').map(s=>s.trim()).filter(Boolean)};
 if(d.website!=='') o.website=d.website; return o;}
document.getElementById('good').onclick=()=>{const s=(n,v)=>f.elements[n].value=v;s('name','Ada Lovelace');s('email','ada@example.com');s('slug','ada-'+Math.floor(Math.random()*1e4));s('age','36');s('website','https://example.com');s('password','analytical-engine');s('password_confirmation','analytical-engine');s('tags','math, poetry');};
f.onsubmit=async e=>{e.preventDefault();const j=body();
 const [g,p]=await Promise.all([lane('/lane/go/validate',{method:'POST',json:j}),lane('/demo/r3/validate',{method:'POST',json:j})]);
 show('#vg',g);show('#vp',p);
 const same=JSON.stringify(g.data&&(g.data.errors||g.data.validated))===JSON.stringify(p.data&&(p.data.errors||p.data.validated));
 document.querySelector('#vg .who').insertAdjacentHTML('beforeend',`<span class="badge ${same?'ok':'bad'}">${same?'identical to Laravel':'differs from Laravel'}</span>`);};
</script>@endpush
