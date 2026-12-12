@if (!$cli['available'])<div class="card err">{{ $cli['output'] }}</div>
@else<p><span class="badge {{ $cli['code'] === 0 ? 'ok' : 'bad' }}">exit code {{ $cli['code'] }}</span> <span class="mut">{{ $cli['code'] === 0 ? 'all checks passed' : 'something needs attention, see the lines below' }}</span></p><pre data-hl="log">{{ $cli['output'] }}</pre>@endif
