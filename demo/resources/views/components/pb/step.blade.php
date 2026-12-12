@props(['title', 'say' => ''])
<li class="pb-step"><h2>{{ $title }}</h2>@if ($say)<p class="pb-say">{!! $say !!}</p>@endif{{ $slot }}</li>
