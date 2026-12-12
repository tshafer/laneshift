@extends('layout')
@section('title','Benchmarks')
@section('content')
<h1>Benchmarks</h1>
@if (!$data)
<p class="lead">No results yet. This page only shows numbers measured by <code>laneshift-bench</code>; it has none of its own.</p>
@if ($error)<p class="err">{{ $path }} is not valid JSON: {{ $error }}</p>@endif
<div class="card"><p>Start the stack, then run the harness from the repository root:</p>
<pre>./demo/run.sh            # in one terminal
cd proxy && go run ./cmd/bench \
  --base http://127.0.0.1:8080 \
  --config ../demo/storage/laneshift/config.json \
  --direct --out ../docs/bench/results.json</pre>
<p class="mut">Expected file: <code>{{ $path }}</code></p></div>
@else
@php
  $m = $data['machine'] ?? []; $meth = $data['methodology'] ?? []; $res = $data['results'] ?? [];
  $maxRps = max(1, ...array_map(fn ($r) => $r['rps'] ?? 0, $res ?: [[]]));
  $maxP99 = max(0.001, ...array_map(fn ($r) => $r['latency_ms']['p99'] ?? 0, $res ?: [[]]));
  $concs = collect($res)->pluck('concurrency')->unique()->sort()->values();
@endphp
<p class="lead">Measured {{ $data['generated_at'] ?? '' }} on the machine below, by <code>{{ $data['tool'] ?? 'laneshift-bench' }}</code>. Read from <code>docs/bench/results.json</code>; nothing on this page is typed in by hand.</p>
@php $phpServer = collect($res)->first(fn ($r) => ($r['lane'] ?? '') === 'php' && ! empty($r['php_server']))['php_server'] ?? null; @endphp
<p class="mut">PHP server measured: <strong>{{ $phpServer ?? 'not recorded (this run predates the X-Laneshift-Php-Server header)' }}</strong>. <code>artisan serve</code> is a development server; the PHP numbers are only as good as the server behind them.</p>
@foreach ($concs as $c)
<h2>{{ $c }} concurrent {{ $c == 1 ? 'client' : 'clients' }}</h2>
<div class="card" style="overflow:auto"><table>
<tr><th>Lane</th><th>Path</th><th>req/s</th><th></th><th>p50 ms</th><th>p95 ms</th><th>p99 ms</th><th></th><th>Requests</th><th>Errors</th></tr>
@foreach (collect($res)->where('concurrency', $c) as $r)
<tr><td><span class="badge {{ $r['lane'] }}">{{ $r['lane'] }}</span></td><td>{{ ($r['via'] ?? '') === 'direct' ? 'direct to lane' : 'via proxy' }}</td>
<td><strong>{{ number_format($r['rps'] ?? 0, 0) }}</strong></td>
<td style="width:14em"><div style="background:currentColor;opacity:.55;height:.7em;width:{{ round(100 * ($r['rps'] ?? 0) / $maxRps) }}%"></div></td>
<td>{{ number_format($r['latency_ms']['p50'] ?? 0, 2) }}</td><td>{{ number_format($r['latency_ms']['p95'] ?? 0, 2) }}</td><td>{{ number_format($r['latency_ms']['p99'] ?? 0, 2) }}</td>
<td style="width:14em"><div style="background:currentColor;opacity:.35;height:.7em;width:{{ round(100 * ($r['latency_ms']['p99'] ?? 0) / $maxP99) }}%"></div></td>
<td>{{ number_format($r['requests'] ?? 0) }}</td><td>{{ $r['errors'] ?? 0 }}</td></tr>
@endforeach
</table></div>
@endforeach
<p class="mut">Bars are scaled to the largest value in the file (req/s left, p99 right).</p>

<h2>Machine</h2>
<div class="card"><table>@foreach ($m as $k => $v)<tr><th>{{ $k }}</th><td>{{ is_array($v) ? json_encode($v) : $v }}</td></tr>@endforeach</table></div>
<h2>Methodology</h2>
<div class="card">
@foreach ($meth as $k => $v)
@if (is_array($v))<strong>{{ $k }}</strong><ul>@foreach ($v as $item)<li>{{ is_array($item) ? json_encode($item) : $item }}</li>@endforeach</ul>
@else<p><strong>{{ $k }}</strong>: {{ $v }}</p>@endif
@endforeach
@if (!empty($data['notes']))<p><strong>notes</strong>: {{ $data['notes'] }}</p>@endif
</div>
@endif
@endsection
