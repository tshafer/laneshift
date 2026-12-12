// Home hero: the route table is the app's real config. Typing a path runs the same first-match-wins glob
// logic as Laneshift\RouteMap (client-side prediction), animates a packet to that lane, then fires a REAL
// request and shows which lane actually answered and how long it took. No canned output.
(() => {
  const routes = window.LANESHIFT_ROUTES || [];
  const glob = (g) => new RegExp('^' + g.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*') + '$');
  const match = (path, method) => {
    for (let i = 0; i < routes.length; i++) {
      const m = (routes[i].methods || []).map((x) => x.toUpperCase());
      if (m.length && !m.includes(method)) continue;
      if (glob(routes[i].path).test(path)) return i;
    }
    return -1;
  };
  const rows = [...document.querySelectorAll('#rt tr')], dests = [...document.querySelectorAll('.dest')];
  const pipe = document.getElementById('pipe'), svg = pipe.querySelector('svg');
  const input = document.getElementById('pg-path'), res = document.getElementById('pg-res');
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const x = { php: 1 / 6, rust: .5, go: 5 / 6 };

  function highlight(i) {
    rows.forEach((r) => r.classList.remove('hit'));
    const row = i < 0 ? rows[rows.length - 1] : rows[i]; row.classList.add('hit');
    const lane = i < 0 ? (window.laneshiftFallback || 'php') : routes[i].lane;
    dests.forEach((d) => d.classList.toggle('on', d.dataset.lane === lane));
    return lane;
  }
  function packet(lane) {
    if (reduce) return;
    const w = pipe.clientWidth, h = pipe.clientHeight, tx = w * x[lane];
    svg.setAttribute('viewBox', `0 0 ${w} ${h}`);
    svg.innerHTML = ['php', 'rust', 'go'].map((l) => `<path class="w" d="M${w * .12} 0 C ${w * .12} ${h * .7}, ${w * x[l]} ${h * .3}, ${w * x[l]} ${h}" ${l === lane ? `stroke="var(--${l})" stroke-width="1.5"` : ''}/>`).join('');
    const p = document.createElement('i'); p.className = 'pkt'; p.style.setProperty('--c', `var(--${lane})`); pipe.appendChild(p);
    const path = svg.children[['php', 'rust', 'go'].indexOf(lane)], len = path.getTotalLength(), t0 = performance.now(), dur = 650;
    (function step(now) {
      const t = Math.min(1, (now - t0) / dur), pt = path.getPointAtLength(len * (t * t * (3 - 2 * t)));
      p.style.transform = `translate(${pt.x - 4}px,${pt.y - 4}px)`;
      if (t < 1) requestAnimationFrame(step); else p.remove();
    })(t0);
  }
  function predict() {
    const path = (input.value.trim() || '/').split('?')[0];
    const i = match(path.startsWith('/') ? path : '/' + path, 'GET');
    const lane = highlight(i); return { lane, i };
  }
  // idle loop: sweep sample paths so the diagram is alive before you touch it
  const demo = ['/search?q=mug', '/shop', '/export/products.csv', '/lane/go/session', '/api/v2/products', '/cart', '/lane/rust/cache'];
  let k = 0, idle = true;
  const timer = setInterval(() => { if (!idle) return; const p = demo[k++ % demo.length]; const i = match(p.split('?')[0], 'GET'); const l = highlight(i); packet(l); res.textContent = `GET ${p}  →  ${l}`; }, 2200);
  input.addEventListener('input', () => { idle = false; predict(); });
  input.addEventListener('focus', () => { idle = false; });
  document.getElementById('pg').addEventListener('submit', async (e) => {
    e.preventDefault(); idle = false;
    let path = input.value.trim() || '/'; if (!path.startsWith('/')) path = '/' + path;
    const { lane: want } = predict(); packet(want);
    res.textContent = 'sending…';
    const r = await window.lane(path);
    const agree = r.lane === want;
    res.innerHTML = `route table said <span class="badge ${esc(want)}">${esc(want)}</span> · <span class="badge ${esc(r.lane)}">answered by ${esc(r.lane)}</span> <span class="badge ${r.ok ? 'ok' : 'bad'}">HTTP ${r.status}</span> <span class="ms">${r.ms.toFixed(1)} ms</span> ${agree ? '' : '<span class="err">(differs: is the proxy running? see run.sh)</span>'}`;
  });
  void timer;
})();
