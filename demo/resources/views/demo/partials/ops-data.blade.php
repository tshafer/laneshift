<div id="suggest-part">
@if (!$suggest_raw['available'])<p class="err">{{ $suggest_raw['output'] }}</p>@else
<div class="card" style="overflow:auto"><table><tr><th>score</th><th>safe</th><th>value</th><th>route</th><th>why</th></tr>
@forelse ($suggest as $r)<tr><td><strong>{{ $r['score'] ?? '-' }}</strong></td><td>{{ $r['safe'] ?? '-' }}</td><td>{{ $r['value'] ?? '-' }}</td><td><code>{{ $r['methods'] }} {{ $r['route'] }}</code></td><td>{{ isset($r['pinned']) ? 'pinned: Livewire (served by php)' : implode(', ', $r['why'] ?? []) }}</td></tr>
@empty<tr><td colspan="5" class="mut">Nothing to suggest. {{ $suggest_raw['code'] ? $suggest_raw['output'] : '' }}</td></tr>@endforelse</table></div>@endif
</div>
<div id="compose-part">
<details class="card"><summary>docker-compose.laneshift.yml + Dockerfiles</summary>
@if (!$compose['available'])<p class="err">{{ $compose['output'] }}</p>@else<pre data-hl="yaml">{{ $compose['output'] }}</pre>@endif</details>
</div>
