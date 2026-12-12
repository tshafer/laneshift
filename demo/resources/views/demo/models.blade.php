@extends('layout')
@section('title','Model import')
@section('content')
<h1>Model import</h1>
<p class="lead"><code>php artisan laneshift:models</code> reads the Eloquent models and the database schema and writes typed structs for each lane. These are the generated files, followed by live queries that use them.</p>
<div class="lanecols">
@foreach (['php'=>'Eloquent (PHP)','rust'=>'Rust, generated sqlx structs','go'=>'Go, generated structs'] as $l=>$t)
<div class="card"><h2 style="margin-top:0"><span class="badge {{ $l }}">{{ $l }}</span> {{ $t }}</h2><div id="p-{{ $l }}" class="out"></div></div>
@endforeach
</div>
@foreach ($generated as $name=>$code)
<h2>{{ $name }}</h2>
@if ($code)<pre>{{ $code }}</pre>@else<p class="err">Not generated yet: run <code>php artisan laneshift:models</code> (run.sh does this).</p>@endif
@endforeach
@endsection
@push('scripts')<script>for(const l of ['php','rust','go']) lane(`/lane/${l}/products?limit=3`).then(r=>show('#p-'+l,r));</script>@endpush
