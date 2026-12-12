@props(['title', 'say' => ''])
<section class="pb-sect"><h2>{{ $title }}</h2>@if ($say)<p class="pb-say">{!! $say !!}</p>@endif{{ $slot }}</section>
