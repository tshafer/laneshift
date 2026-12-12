@extends('layout')
@section('title','Cart')
@section('content')
@php $lane = App\Support\Lane::current(); @endphp
<h1>Cart <span class="badge {{ $lane }}">{{ $lane }}</span></h1>
@forelse ($lines as [$p,$qty])
<div class="card">{{ $qty }} × {{ $p->name }} — ${{ $p->price }}</div>
@empty <p class="mut">Empty. <a href="{{ App\Support\Lane::url('/shop') }}">Go shopping.</a></p>
@endforelse
@if (count($lines))
<div class="row"><form method="post" action="/checkout">@csrf<button>Check out (queues a Laravel job)</button></form>
<form method="post" action="/cart/clear">@csrf<button class="alt">Clear</button></form></div>
@endif
@endsection
