@extends('layout')
@section('title','Validation')
@section('content')
<h1>Validation, 422 included</h1>
<p class="lead">One set of rules, three lanes. <strong>Rust</strong> and <strong>Go</strong> run <code>Validator::make(input, rules).validate()</code> and answer with Laravel's 422 body; <strong>PHP</strong> runs the real <code>Validator</code> and lets Laravel render it. Submit something broken and compare the two bodies byte for byte.</p>
<form id="f" class="card" autocomplete="off">
 <div class="row"><label>name <input name="name" value="Al"></label> <label>email <input name="email" value="demo@example.com"></label> <label>age <input name="age" value="12"></label></div>
 <div class="row"><label>password <input name="password" value="short"></label> <label>confirm <input name="password_confirmation" value="different"></label>
  <label>role <select name="role"><option>buyer</option><option>seller</option><option>admin</option></select></label></div>
 <div class="row"><label>tags (comma separated) <input name="tags" value="ok,not ok!,this-one-is-far-too-long"></label> <label><input type="checkbox" name="tos"> accept the terms</label></div>
 <div class="row"><button type="submit">Validate in all three lanes</button> <button type="button" id="good" class="alt">Fill in a valid form</button>
  <span id="same" class="badge"></span></div>
</form>
<p class="mut"><code>email</code> uses <code>unique:users,email</code> through the lane's database connection (the demo user <code>demo@example.com</code> already exists). Rules: <code>name required|string|min:3|max:40</code>, <code>age integer|between:18,120</code>, <code>password min:8|confirmed</code>, <code>role in:buyer,seller</code>, <code>tos accepted</code>, <code>tags.* alpha_dash|max:10</code>.</p>
<div class="lanecols"><div id="rust" class="card out"></div><div id="golane" class="card out"></div><div id="php" class="card out"></div></div>
@endsection
@push('scripts')<script>
const form = document.getElementById('f');
const body = () => { const d = Object.fromEntries(new FormData(form)); d.tos = form.tos.checked ? 'on' : null;
  d.age = d.age; d.tags = d.tags.split(',').map(s => s.trim()).filter(Boolean); return d; };
form.onsubmit = async (e) => {
  e.preventDefault(); const json = body();
  const [r, g, p] = await Promise.all(['rust', 'go', 'php'].map(l => lane(`/lane/${l}/validate`, {method: 'POST', json})));
  const tag = (x) => `<span class="badge ${x.ok ? 'ok' : 'bad'}">${x.ok ? 'valid' : 'HTTP ' + x.status}</span>`;
  show('#rust', r, tag(r)); show('#golane', g, tag(g)); show('#php', p, tag(p));
  const same = [r, g].every(x => x.status === p.status && JSON.stringify(strip(x.data)) === JSON.stringify(strip(p.data)));
  const s = document.getElementById('same'); s.className = 'badge ' + (same ? 'ok' : 'bad'); s.textContent = same ? 'identical' : 'different';
};
const strip = (d) => { if (!d) return d; const c = {...d}; delete c.lane; return c; };
document.getElementById('good').onclick = () => { const set = (n, v) => form[n].value = v;
  set('name', 'Alice'); set('email', 'alice@new.test'); set('age', '31'); set('password', 'a long password'); set('password_confirmation', 'a long password');
  set('role', 'seller'); set('tags', 'red,blue'); form.tos.checked = true; };
</script>@endpush
