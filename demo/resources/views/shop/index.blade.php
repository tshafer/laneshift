@extends('layout')
@section('title','Shop')
@section('content')
@use('App\Support\Lane')
@php $lane = Lane::current(); $name = ['php' => 'Laravel', 'rust' => 'Rust', 'go' => 'Go'][$lane]; @endphp
<h1>Shop <span class="badge {{ $lane }}">{{ $lane }}</span></h1>
<p class="lead">Rendered by {{ $name }}. Add things to the cart, then see the same cart from the Rust and Go lanes on the <a href="/demo/session">session page</a>.</p>
@if ($tag !== '' || $q !== '')<p class="mut">Showing @if ($q !== '')“{{ $q }}”@endif @if ($tag !== '')tagged {{ $tag }}@endif · <a href="{{ Lane::url('/shop') }}">clear</a></p>@endif
<form method="get" action="{{ Lane::url('/shop') }}" class="row" role="search">@if ($tag !== '')<input type="hidden" name="tag" value="{{ $tag }}">@endif<input name="q" value="{{ $q }}" placeholder="Search products" aria-label="Search products"><button class="alt">Search</button></form>
<div class="grid">
@foreach ($products as $p)
<div class="card"><a href="{{ Lane::url('/shop/'.$p->slug) }}"><strong>{{ $p->name }}</strong></a><br>
<span class="mut">${{ $p->price }} · {{ $p->stock }} in stock</span><br>
@foreach ($p->tags as $t)<a class="badge" href="{{ Lane::url('/shop'.Lane::query(['tag' => $t])) }}">{{ $t }}</a> @endforeach
<form method="post" action="/cart/add" class="row">@csrf<input type="hidden" name="product_id" value="{{ $p->id }}"><button>Add to cart</button></form></div>
@endforeach
</div>
@if ($products->lastPage() > 1)
<nav class="pager row" aria-label="Pages">@if ($products->currentPage() > 1)<a class="btn alt" href="{{ Lane::url('/shop'.Lane::query(['tag' => $tag, 'q' => $q, 'page' => $products->currentPage() - 1])) }}">‹ prev</a>@endif<span class="mut">page {{ $products->currentPage() }} of {{ $products->lastPage() }}</span>@if ($products->hasMorePages())<a class="btn alt" href="{{ Lane::url('/shop'.Lane::query(['tag' => $tag, 'q' => $q, 'page' => $products->currentPage() + 1])) }}">next ›</a>@endif</nav>
@endif
@endsection
