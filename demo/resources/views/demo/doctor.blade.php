@extends('layout')
@section('title','Doctor')
@section('content')
@include('demo.partials.pin-note')
<h1>Doctor</h1>
<p class="lead">Live output of <code>php artisan laneshift:doctor</code>, run just now by this request <span class="badge php">php</span>. It checks config, APP_KEY, session driver, table columns, each lane's health endpoint, and proxy rules.</p>
@if (!$cli['available'])<div class="card err">{{ $cli['output'] }}</div>
@else<span class="badge {{ $cli['code'] === 0 ? 'ok' : 'bad' }}">exit code {{ $cli['code'] }}</span><pre>{{ $cli['output'] }}</pre>@endif
@endsection
