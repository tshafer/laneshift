@extends('layout')
@section('title','Order')
@section('content')
@php $lane = App\Support\Lane::current(); @endphp
<h1>Order #{{ $id }} <span class="badge {{ $lane }}">{{ $lane }}</span></h1>
<p class="lead">Rendered by {{ ['php' => 'Laravel', 'rust' => 'Rust', 'go' => 'Go'][$lane] }}.</p>
<div id="order" data-id="{{ $id }}"><p class="mut">Loading what happened…</p></div>
<script src="/demo/checkout.js"></script>
@endsection
