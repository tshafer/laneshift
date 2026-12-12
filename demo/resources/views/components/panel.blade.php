{{-- Output panel: title bar + body that show() fills. $id is the body's id (what show('#id', r) targets). --}}
@props(['id', 'title' => '', 'hint' => 'press a button to call it'])
<section class="panel" {{ $attributes->only('data-lane') }}>
  <div class="panel-h"><span class="t">{{ $title }}</span></div>
  <div class="panel-b"><div id="{{ $id }}" class="out"><span class="mut">{{ $hint }}</span></div></div>
</section>
