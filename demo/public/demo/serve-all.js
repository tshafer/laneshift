// "Serve everything with: php | rust | go": flips fallback_lane live (ARCHITECTURE §29). The state comes from the proxy,
// the write goes to PHP (POST /demo/serve-all, Redis key <cache_prefix>laneshift:fallback). The markup is static so every lane renders identical HTML.
(() => {
  // a lane sent us through /lane/boot to get a session: drop the loop guard from the address bar
  if (/[?&]booted=1(&|$)/.test(location.search)) history.replaceState(null, '', location.pathname + location.search.replace(/([?&])booted=1&?/, '$1').replace(/[?&]$/, '') + location.hash);
  const box = document.getElementById('serve-all'); if (!box) return;
  const note = document.getElementById('sa-note'), pills = [...box.querySelectorAll('[data-lane]')];
  const paint = (s) => { window.laneshiftFallback = s.lane; const row = document.querySelector('#rt tr[data-i=fallback]'); // the home page's route table: its last row follows the live fallback
    if (row) { row.className = s.lane; const b = row.querySelector('.badge'); b.className = 'badge ' + s.lane; b.textContent = s.lane; } pills.forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.lane === s.lane)));
    note.textContent = `serving unmatched routes from ${s.lane} (${s.source})` + (s.failovers ? `, ${s.failovers} failover${s.failovers > 1 ? 's' : ''} to php` : ''); };
  const state = () => fetch('/__laneshift/fallback', { cache: 'no-store' }).then((r) => { if (!r.ok) throw 0; return r.json(); });
  // which PHP server is behind "php" (header set by demo/run.sh from PHP_SERVER): never assumed, always read
  fetch('/lane/php/ping', { cache: 'no-store', headers: { Accept: 'application/json' } }).then((r) => {
    const s = r.headers.get('X-Laneshift-Php-Server') || 'unknown php server';
    window.laneshiftPhpServer = s; document.getElementById('sa-php').textContent = 'php server: ' + s;
    const cmp = document.getElementById('cmp'); // the render-lane Compare panel, when present
    if (cmp && !cmp.querySelector('.php-server')) cmp.insertAdjacentHTML('beforeend', `<p class="mut php-server">PHP measured on: ${esc(s)}</p>`);
  }).catch(() => {});
  state().then(paint).catch(() => { note.textContent = 'needs the laneshift proxy (see demo/run.sh)'; pills.forEach((b) => (b.disabled = true)); });
  pills.forEach((b) => (b.onclick = async () => {
    pills.forEach((p) => (p.disabled = true)); note.textContent = `switching to ${b.dataset.lane}…`;
    const csrf = document.querySelector('meta[name=csrf-token]')?.content || '';
    try {
      const r = await fetch('/demo/serve-all', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': csrf }, body: JSON.stringify({ lane: b.dataset.lane }) });
      if (!r.ok) throw new Error('HTTP ' + r.status);
      for (let i = 0; i < 20; i++) { const s = await state(); if (s.lane === b.dataset.lane) { paint(s); break; } await new Promise((ok) => setTimeout(ok, 250)); } // the proxy polls Redis once a second
      location.reload();
    } catch (e) { note.textContent = 'could not switch: ' + e.message; pills.forEach((p) => (p.disabled = false)); }
  }));
})();
