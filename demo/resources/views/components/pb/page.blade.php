@props(['title', 'dio' => null, 'lanes' => ['php'], 'terms' => [], 'mod' => null, 'eyebrow' => 'demo', 'badges' => [], 'caption' => 'Each call you make travels this rail. The block that answers lights up.'])
{{-- Polish B page frame: hero (plain-language promise + isometric diorama), words you will meet, numbered steps, rail + what just happened. --}}
<link rel="stylesheet" href="/demo/pb/iso.css"><link rel="stylesheet" href="/demo/pb/pb.css">
@push('scripts')<script src="/demo/pb/pb.js"></script>@if ($mod)<script src="/demo/pb/{{ $mod }}.js"></script>@endif @endpush
<div class="pb">
  <section class="pb-hero">
    <div>
      <div class="pb-eyebrow">{{ $eyebrow }}</div>
      <h1>{{ $title }}</h1>
      <p class="pb-promise">{{ $promise }}</p>
      @if ($badges)<div class="pb-lanes">@foreach ($badges as $l)<span class="badge {{ $l }}">{{ $l }}</span>@endforeach</div>@endif
    </div>
    @if ($dio)<div class="pb-dio" aria-hidden="true">{!! file_get_contents(resource_path('pb/dio/'.$dio.'.svg')) !!}</div>@endif
  </section>
  @if ($terms)
  <section class="pb-words" aria-labelledby="pb-words-h"><h2 id="pb-words-h">Words you will meet</h2>
    <dl>@foreach ($terms as $t => $d)<div><dt>{{ $t }}</dt><dd>{!! $d !!}</dd></div>@endforeach</dl></section>
  @endif
  <div class="pb-main">
    <ol class="pb-steps">{{ $slot }}</ol>
    <aside class="pb-side" aria-label="Live view of your requests">
      <div class="pb-box"><header><span class="dots"><i></i><i></i><i></i></span> the rail <span class="t">live</span></header>
        <div class="pb-rail" data-lanes="{{ implode(',', $lanes) }}" role="img" aria-label="Request path: browser, proxy, lane"></div>
        <div class="pb-rail-cap"><span>{{ $caption }}</span></div></div>
      <div class="pb-box"><header><span class="dots"><i></i><i></i><i></i></span> what just happened <span class="t">real headers</span></header>
        <div class="pb-bd"><ul class="pb-hap" aria-live="polite"><li class="pb-empty" style="border:0;padding:0;background:none"><p class="pb-empty">Nothing yet. Press a button in step 1.</p></li></ul></div></div>
    </aside>
  </div>
  @isset($after)<div class="pb-wide">{{ $after }}</div>@endisset
</div>
