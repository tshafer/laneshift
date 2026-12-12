@extends('layout')
@section('title','Shop')
@section('content')
<h1>Shop <span class="badge php">php</span></h1>
<p class="lead">Rendered by Laravel. Add things to the cart, then see the same cart from the Rust and Go lanes on the <a href="/demo/session">session page</a>.</p>
<div class="grid">
@foreach ($products as $p)
<div class="card"><a href="/shop/{{ $p->slug }}"><strong>{{ $p->name }}</strong></a><br>
<span class="mut">${{ $p->price }} · {{ $p->stock }} in stock</span><br>
@foreach ($p->tags as $t)<a class="badge" href="/shop?tag={{ $t }}">{{ $t }}</a> @endforeach
<form method="post" action="/cart/add" class="row">@csrf<input type="hidden" name="product_id" value="{{ $p->id }}"><button>Add to cart</button></form></div>
@endforeach
</div>
{{ $products->links() }}
@endsection
