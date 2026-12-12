// canary pages: the traffic split bar (slice slides when it changes or rolls back) and request dots that land on the lane that answered
(() => {
  const PB = window.PB, $ = PB.$, host = $('#pb-split'); if (!host) return;
  PB.quiet(/canary-live\/state$/);
  host.innerHTML = '<div class="pb-split"><div class="pb-split-bar" role="img" aria-label="traffic split"><i class="php"><span></span></i><i class="go"><span></span></i></div>' +
    '<div class="pb-split-field"><span class="pb-split-px">proxy</span><div class="pb-bay php"><b>php</b><span>stable</span></div><div class="pb-bay go"><b>go</b><span>canary</span></div></div></div>';
  const bar = $('.pb-split-bar', host), php = $('i.php', bar), go = $('i.go', bar), field = $('.pb-split-field', host), px = $('.pb-split-px', host);
  let pct = +host.dataset.pct || 0;
  const set = (p, why) => { pct = Math.max(0, Math.min(100, +p || 0)); go.style.width = pct + '%'; php.style.width = (100 - pct) + '%';
    php.firstChild.textContent = `php ${100 - pct}%`; go.firstChild.textContent = pct ? `go ${pct}%` : ''; bar.classList.toggle('zero', !pct); if (why) bar.title = why; };
  set(pct);
  // live page: the slider, the value badge and the polled state keep the bar honest
  const sl = $('#pct'); if (sl) { sl.addEventListener('input', () => set(sl.value)); const v = $('#pctv'); if (v) new MutationObserver(() => set(parseInt(v.textContent))).observe(v, { childList: true, characterData: true, subtree: true }); }
  const toast = $('#toast');
  if (toast) new MutationObserver(() => { if (!toast.hidden) { PB.play(bar, 'pb-rollback'); set(0, 'rolled back'); } }).observe(toast, { attributes: ['hidden'] });
  // canary page: the answer to set/promote/rollback says the effective percent
  document.addEventListener('ls:shown', (e) => { const r = e.detail.r; if (e.detail.el.id === 'state' && r.data && 'effective' in r.data) { set(r.data.effective); PB.play(bar, 'pb-flash'); } });
  const bays = { php: $('.pb-bay.php', host), go: $('.pb-bay.go', host) };
  document.addEventListener('ls:call', (e) => {
    const d = e.detail; if (!d.canary) return; // only responses that carry X-Laneshift-Canary
    const to = d.lane === 'go' || d.canary === 'canary' ? 'go' : 'php', bay = bays[to];
    if (PB.RM.matches) { bay.classList.add('on'); setTimeout(() => bay.classList.remove('on'), 250); return; }
    const f = field.getBoundingClientRect(), a = px.getBoundingClientRect(), b = bay.getBoundingClientRect();
    const dot = document.createElement('i'); dot.className = 'pb-sdot ' + (d.ok ? to : 'bad'); field.appendChild(dot);
    const x0 = a.right - f.left + 4, y0 = a.top - f.top + a.height / 2, x1 = b.left - f.left + 10 + Math.random() * 20, y1 = b.top - f.top + 8 + Math.random() * (b.height - 16);
    dot.animate([{ transform: `translate(${x0}px,${y0}px)` }, { transform: `translate(${x1}px,${y1}px)` }], { duration: 520 + Math.random() * 160, easing: 'cubic-bezier(.3,.7,.3,1)', fill: 'forwards' }).finished.then(() => {
      bay.classList.add('on'); setTimeout(() => bay.classList.remove('on'), 160); if (!d.ok) PB.play(bay, 'pb-shake'); setTimeout(() => dot.remove(), 900); }).catch(() => dot.remove());
  });
  PB.explain(/canary/, (d) => d.canary ? (d.canary === 'canary' ? 'This visitor was in the canary slice, so the proxy sent them to Go instead of PHP.' : 'This visitor was in the stable group, so PHP answered as usual.') : d.path.includes('failing') ? 'Told the Go lane to answer 500 on purpose, so we can see the rollback.' : d.path.includes('percent') ? 'PHP wrote the new slice size to Redis. The proxy reads it again within 2 seconds.' : '');
})();
