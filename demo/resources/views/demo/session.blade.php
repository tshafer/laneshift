@extends('layout')
@section('title','Shared session')
@section('content')
<h1>Shared login, session and CSRF</h1>
<p class="lead">All three lanes read the same encrypted Laravel cookie and the same session in Redis. Log in and add something to the cart, then ask each lane who you are.
@guest <a href="/login">Log in →</a> @else Logged in in PHP as <strong>{{ auth()->user()->email }}</strong>. @endguest</p>
<div class="lanecols">
@foreach (['php','rust','go'] as $l)
<div class="card"><h2 style="margin-top:0"><span class="badge {{ $l }}">{{ $l }}</span> GET /lane/{{ $l }}/session</h2><div id="s-{{ $l }}" class="out"></div>
<div class="row"><button class="alt" data-csrf="{{ $l }}" data-ok="1">POST with valid CSRF</button><button class="alt" data-csrf="{{ $l }}" data-ok="0">POST with wrong token</button></div><div id="c-{{ $l }}" class="out"></div></div>
@endforeach
</div>
<div class="row"><form method="post" action="/cart/add">@csrf <input type="hidden" name="product_id" value="1"><button>Add product #1 to cart</button></form></div>
@endsection
@push('scripts')<script>
for(const l of ['php','rust','go']) lane(`/lane/${l}/session`).then(r=>show('#s-'+l,r));
document.querySelectorAll('[data-csrf]').forEach(b=>b.onclick=async()=>{const l=b.dataset.csrf;
 show('#c-'+l,await lane(`/lane/${l}/csrf`,{method:'POST',json:{},csrf:b.dataset.ok==='1'}));});
</script>@endpush
