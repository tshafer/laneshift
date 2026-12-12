/* laneshift demo UI kit (vanilla, no deps). Loaded after demo.js. Wraps window.lane()/show() so EVERY demo call animates:
   request packet browser -> proxy -> lane block (lit in its material) -> back, counters tick, status dots, toasts.
   Public: LS.toast(msg, kind) LS.count(el, n) LS.flash(el) LS.diff(a, b) LS.busy(btn, promise). Reduced-motion safe. */
(() => {
  const RM = matchMedia('(prefers-reduced-motion: reduce)');
  const COL = { rust: 'var(--lane-rust)', go: 'var(--lane-go)', php: 'var(--lane-php)' };
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const LS = window.LS = {};

  /* ---- toasts ---- */
  const tbox = Object.assign(document.createElement('div'), { className: 'toasts', role: 'status' });
  tbox.setAttribute('aria-live', 'polite'); document.body.append(tbox);
  LS.toast = (msg, kind = 'ok', ms = 3200) => {
    const t = Object.assign(document.createElement('div'), { className: 'toast ' + kind, textContent: msg });
    tbox.append(t); while (tbox.children.length > 3) tbox.firstChild.remove();
    setTimeout(() => { t.classList.add('out-t'); setTimeout(() => t.remove(), 320); }, ms);
  };

  /* ---- counters ---- */
  LS.count = (el, to, dec = 1, suffix = ' ms') => {
    if (RM.matches) return void (el.textContent = to.toFixed(dec) + suffix);
    const t0 = performance.now(), d = 450;
    (function step(t) { const k = Math.min(1, (t - t0) / d); el.textContent = (to * (1 - Math.pow(1 - k, 3))).toFixed(dec) + suffix; if (k < 1) requestAnimationFrame(step); })(t0);
  };
  LS.flash = (el) => { el.classList.remove('flash-in'); void el.offsetWidth; el.classList.add('flash-in'); };
  LS.diff = (a, b) => { // word diff, small and honest: common prefix/suffix, changed middle
    a = String(a); b = String(b); let i = 0; while (i < a.length && a[i] === b[i]) i++;
    let j = 0; while (j < a.length - i && j < b.length - i && a[a.length - 1 - j] === b[b.length - 1 - j]) j++;
    const e = (s) => s.replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]));
    return e(a.slice(0, i)) + (a.length - i - j ? `<del class="d">${e(a.slice(i, a.length - j))}</del>` : '') + (b.length - i - j ? `<ins class="d">${e(b.slice(i, b.length - j))}</ins>` : '') + e(a.slice(a.length - j));
  };
  LS.busy = async (btn, p) => { btn.classList.add('busy'); try { return await p; } finally { btn.classList.remove('busy'); } };

  /* ---- isometric diorama: browser -> proxy -> lane blocks (art tiles from iso.js) ---- */
  let D = null;
  const NS = 'http://www.w3.org/2000/svg';
  async function buildDiorama(fig) {
    const { scene, platform, proj, HEIGHT } = await import('/demo/ui/iso.js');
    const lanes = (fig.dataset.diorama || 'php').split(',').filter(Boolean), s = 24, n = lanes.length;
    const cols = 7.6, rows = Math.max(2.4, n * 1.35 + .6), pad = 14, head = 36;
    const ox = rows * .866 * s + pad, oy = head, W = (cols + rows) * .866 * s + pad * 2, H = (cols + rows) * .5 * s + head + 22;
    const mid = (rows - 1) / 2 - .1, ctr = (t) => { const p = proj(t.gx + t.w / 2, t.gy + t.d / 2, s, ox, oy); return [p[0], p[1] - (HEIGHT[t.lane] * s / 40) - 1]; };
    const T = { client: { gx: .3, gy: mid, w: 1.5, d: 1, lane: 'none', label: 'browser', port: false }, proxy: { gx: 2.9, gy: mid, w: 1.5, d: 1, lane: 'none', label: 'proxy', cls: 'sig', on: true, port: false } };
    lanes.forEach((l, i) => { T[l] = { gx: 5.4, gy: .3 + i * 1.35, w: 1.9, d: 1, lane: l, label: l, on: false, attrs: ` data-l="${l}"` }; });
    const P = Object.fromEntries(Object.entries(T).map(([k, t]) => [k, ctr(t)]));
    const rails = lanes.map((l) => `<path class="rail ${l}" d="M${P.proxy.map((v) => v.toFixed(1)).join(' ')}L${P[l].map((v) => v.toFixed(1)).join(' ')}"/>`).join('') + `<path class="rail" d="M${P.client.join(' ')}L${P.proxy.join(' ')}"/>`;
    fig.innerHTML = `<svg class="iso lh dio" viewBox="0 0 ${W.toFixed(0)} ${H.toFixed(0)}" role="img" aria-label="Isometric diagram: browser, proxy and the ${lanes.join(', ')} lane block${n > 1 ? 's' : ''}"><g>${platform({ cols, rows, s, ox, oy, thick: 10 })}</g><g>${rails}</g><g class="tiles">${scene(Object.values(T).map((t) => ({ ...t, s, ox, oy })))}</g><g class="pk"></g></svg><figcaption><span>request <b>→ proxy → lane</b></span><b class="dio-st">idle · press a button</b></figcaption>`;
    D = { svg: $('svg', fig), P, lanes, st: $('.dio-st', fig), pk: $('.pk', fig) };
  }
  const lerp = (a, b, k) => [a[0] + (b[0] - a[0]) * k, a[1] + (b[1] - a[1]) * k];
  const move = (c, a, b, ms) => new Promise((ok) => {
    if (RM.matches) return ok();
    const t0 = performance.now();
    (function f(t) { const k = Math.min(1, (t - t0) / ms), e = k < .5 ? 2 * k * k : 1 - Math.pow(-2 * k + 2, 2) / 2, p = lerp(a, b, e); c.setAttribute('cx', p[0]); c.setAttribute('cy', p[1]); k < 1 ? requestAnimationFrame(f) : ok(); })(t0);
  });
  function trip() {
    if (!D) return { end() {} };
    let fin; const done = new Promise((r) => (fin = r)), { P, pk, st, svg } = D;
    (async () => {
      const c = document.createElementNS(NS, 'circle'); c.setAttribute('r', 3.2); c.setAttribute('class', 'pkt-d'); c.setAttribute('cx', P.client[0]); c.setAttribute('cy', P.client[1]);
      if (!RM.matches) pk.append(c);
      st.textContent = 'request → proxy…';
      await move(c, P.client, P.proxy, 380);
      const r = await done, l = P[r.lane] ? r.lane : null, tile = l && $(`.tile[data-l="${l}"]`, svg);
      st.textContent = l ? `proxy → ${l} lane…` : `answered by ${r.lane}`;
      if (l) { c.style.setProperty('--c', COL[l]); await move(c, P.proxy, P[l], 380); }
      if (tile) { tile.style.setProperty('--hc', COL[l]); tile.classList.add('hit'); setTimeout(() => tile.classList.remove('hit'), 900); }
      st.textContent = `${l || r.lane} lane answered · HTTP ${r.status}${r.ok ? '' : ' (error)'}`;
      c.classList.add('back'); if (l) await move(c, P[l], P.proxy, 300); await move(c, P.proxy, P.client, 380);
      c.remove(); setTimeout(() => { if (!pk.childElementCount) st.textContent = `last: ${l || r.lane} · ${r.ms.toFixed(1)} ms`; }, 200);
    })();
    return { end: (r) => fin(r) };
  }
  LS.trip = trip; // exposed so pages that use raw fetch() can animate the diorama too

  /* ---- wrap lane(): animate every call, toast failures and writes ---- */
  const orig = window.lane; let inflight = 0, lastBtn = null;
  addEventListener('click', (e) => { lastBtn = e.target.closest('button'); }, true);
  window.lane = async (url, opts = {}) => {
    const q = opts.quiet, t = q ? { end() {} } : trip(), btn = q ? null : lastBtn; if (!q) inflight++; if (btn && !btn.classList.contains('busy')) { btn.classList.add('busy'); setTimeout(() => btn.classList.remove('busy'), 6000); }
    try {
      const r = await orig(url, opts); t.end(r);
      const m = opts.method || 'GET';
      if (q) return r;
      if (!r.ok) LS.toast(`${m} ${String(url).split('?')[0]} → ${r.status || 'unreachable'}${r.status === 419 ? ' (CSRF rejected: that is the point)' : ''}`, 'bad');
      else if (m !== 'GET') LS.toast(`${m} ${String(url).split('?')[0]} → ${r.lane} lane, ${r.ms.toFixed(0)} ms`);
      return r;
    } finally { if (!q && --inflight === 0) $$('button.busy').forEach((b) => b.classList.remove('busy')); }
  };

  /* ---- show(): lane badge, status, ticking ms, key headers, collapsible raw body ---- */
  window.show = function (el, r, extra = '') {
    if (typeof el === 'string') el = $(el); if (!el) return;
    let pretty = r.body; try { pretty = JSON.stringify(JSON.parse(r.body), null, 2); } catch (_) {}
    if (pretty.length > 6000) pretty = pretty.slice(0, 6000) + '\n…';
    const h = r.headers || {}, chips = [['x-served-by', 'served-by'], ['server-timing', 'server-timing'], ['x-laneshift-request-id', 'request-id'], ['retry-after', 'retry-after'], ['content-type', 'type']]
      .filter(([k]) => h[k]).map(([k, n]) => `<span>${n}: <b>${esc(h[k].slice(0, 44))}</b></span>`).join('');
    el.innerHTML = `<div class="who">${badge(r.lane)} <span class="badge ${r.ok ? 'ok' : 'bad'}">HTTP ${r.status}</span> <span class="ms">${r.ms.toFixed(1)} ms</span><span class="mut">round trip</span> ${extra}</div>${chips ? `<div class="hdrs">${chips}</div>` : ''}<details class="raw"${pretty.length < 700 ? ' open' : ''}><summary>raw response</summary><pre></pre></details>`;
    $('pre', el).textContent = pretty; LS.count($('.ms', el), r.ms);
    const pan = el.closest('.panel') || el; pan.dataset.lane = r.lane; LS.flash(pan);
  };

  const hero = $('[data-diorama]'); if (hero) buildDiorama(hero).catch(() => {});
})();
