@include('demo.partials.pin-note', ['why' => 'needs artisan (the report below runs php artisan laneshift:shadow:report)'])
<h2>Score so far</h2>
<div class="grid">
<div class="card"><strong style="font:700 40px/1 var(--font-mono)" data-n="{{ $total }}">{{ $total }}</strong><br><span class="mut">shadowed requests</span></div>
<div class="card"><strong style="font:700 40px/1 var(--font-mono)">{{ $status_ok }}/{{ $total }}</strong><br><span class="mut">same status code</span></div>
<div class="card"><strong style="font:700 40px/1 var(--font-mono)">{{ $body_ok }}/{{ $total }}</strong><br><span class="mut">same response body</span></div></div>

<h2>Latest comparisons</h2>
<div class="card" style="overflow:auto"><table><tr><th>When</th><th>Request</th><th>Primary (seen by visitor)</th><th>Shadow (silent copy)</th><th>Status</th><th>Body</th><th>Δ ms</th></tr>
@forelse ($rows as $r)<tr><td>{{ $r['ts'] ?? '' }}</td><td><code>{{ $r['method'] ?? '' }} {{ $r['path'] ?? '' }}{{ !empty($r['query']) ? '?'.$r['query'] : '' }}</code></td>
<td><span class="badge {{ $r['primary']['lane'] ?? '' }}">{{ $r['primary']['lane'] ?? '?' }}</span> {{ $r['primary']['status'] ?? '' }} · {{ $r['primary']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ $r['shadow']['lane'] ?? '' }}">{{ $r['shadow']['lane'] ?? '?' }}</span> {{ $r['shadow']['status'] ?? '' }} · {{ $r['shadow']['ms'] ?? '' }}ms</td>
<td><span class="badge {{ ($r['status_match'] ?? false) ? 'ok' : 'bad' }}">{{ ($r['status_match'] ?? false) ? 'match' : 'differs' }}</span></td>
<td>@php($bm = $r['body_match'] ?? null)<span class="badge {{ $bm === true ? 'ok' : ($bm === false ? 'bad' : '') }}">{{ $bm === true ? 'match' : ($bm === false ? 'differs' : 'n/a') }}</span></td><td>{{ $r['latency_delta_ms'] ?? '' }}</td></tr>
@empty<tr><td colspan="7" class="mut">No shadow traffic yet. Use the button above (needs the proxy: see run.sh).</td></tr>@endforelse</table></div>

<h2>The same report on the command line</h2>
<p class="sec-sub"><code>php artisan laneshift:shadow:report</code></p>
@if (!$cli['available'])<p class="err">{{ $cli['output'] }}</p>@else<details class="raw" open><summary>command output</summary><pre data-hl="log">{{ $cli['output'] }}</pre></details>@endif
