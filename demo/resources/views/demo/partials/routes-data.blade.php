@if (!$snippets['available'])<p class="err">{{ $snippets['output'] }}</p>@else<details class="raw"><summary>show generated rules</summary><pre data-hl>{{ $snippets['output'] }}</pre></details>@endif
@if ($exported)<h3>Exported for the lanes and proxy</h3><details class="raw"><summary>show exported JSON</summary><pre data-hl="json">{{ $exported }}</pre></details>@endif
