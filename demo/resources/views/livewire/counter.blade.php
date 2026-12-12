<div class="card" id="lw-counter">
  <h2 style="margin-top:0">Livewire counter <span class="badge php">php</span></h2>
  <p class="mut">Every click is <code>POST /livewire/update</code>. The proxy pins it to PHP, whatever the fallback lane is.</p>
  <div class="row"><button type="button" wire:click="increment" id="lw-inc">+1</button> <b id="lw-count">{{ $count }}</b></div>

  {{-- Not Livewire: a lane-served JSON endpoint called with Alpine (bundled with Livewire) and the same CSRF token. wire:ignore keeps Livewire's morphing off it. --}}
  <div wire:ignore x-data="{ q: 'lamp', rows: [], lane: '', ms: 0, csrf: '',
      to: document.getElementById('sb-lane').textContent,
      async go() { const r = await lane((this.to === 'rust' ? '/search' : '/lane/' + this.to + '/search') + '?q=' + encodeURIComponent(this.q)); this.lane = r.lane; this.ms = r.ms.toFixed(1); this.rows = r.data ? r.data.results : []; },
      async check() { const r = await lane('/lane/' + this.to + '/csrf', { method: 'POST', json: {} }); this.csrf = r.status + ' ' + (r.data ? r.data.csrf : ''); } }" x-init="go()">
    <h2>Product list <span class="badge" :class="lane || to" x-text="lane || '…'"></span> <span class="ms" x-text="ms + ' ms'">– ms</span></h2>
    <div class="row"><input x-model="q" @keyup.enter="go()" aria-label="Search"> <button type="button" @click="go()" x-text="'Search (' + { php: 'PHP', rust: 'Rust', go: 'Go' }[to] + ')'">Search</button>
      <button type="button" @click="check()" id="lw-csrf" x-text="'POST with CSRF (' + { php: 'PHP', rust: 'Rust', go: 'Go' }[to] + ')'">POST with CSRF</button> <span id="lw-csrf-out" x-text="csrf"></span></div>
    <ul id="lw-list" style="min-height:8rem"><template x-for="p in rows" :key="p.id"><li><span x-text="p.name"></span> <span class="mut" x-text="'$' + p.price"></span></li></template></ul>
  </div>
</div>
