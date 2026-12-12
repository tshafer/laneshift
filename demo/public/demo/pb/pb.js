// laneshift demo, polish B core. Hooks every same-origin API call (fetch) and tells the page about it:
//   ls:call  { method, url, path, status, ok, ms, lane, cache, canary, headers }   (headers received)
//   ls:shown { el, r }                                                          (an output panel was painted by show())
// Draws the rail (browser -> proxy -> lane block), the "what just happened" feed, and adds raw headers to output panels.
(() => {
  const RM = matchMedia('(prefers-reduced-motion: reduce)');
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const PB = (window.PB = { RM, $, $$, explains: [] });
  const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  PB.esc = esc;
  const quiet = []; PB.quiet = (re) => quiet.push(re);
  PB.explain = (re, fn) => PB.explains.push([re, fn]);
  const emit = (name, detail) => document.dispatchEvent(new CustomEvent(name, { detail }));
  const hdrs = new Map(), SKIP = /\.(js|css|svg|png|webp|jpe?g|gif|woff2?|ico|map)$|^\/(shared|art|assets)\//;
  const norm = (u) => { try { const x = new URL(u, location.href); return x.pathname + x.search; } catch (_) { return String(u); } };

  // ---- fetch hook ----
  const of = window.fetch;
  window.fetch = async function (input, init) {
    let u; try { u = new URL(typeof input === 'string' ? input : input.url, location.href); } catch (_) { return of.apply(this, arguments); }
    if (u.origin !== location.origin || SKIP.test(u.pathname) || quiet.some((q) => q.test(u.pathname))) return of.apply(this, arguments);
    const method = ((init && init.method) || (typeof input !== 'string' && input.method) || 'GET').toUpperCase(), t0 = performance.now();
    let res;
    try { res = await of.apply(this, arguments); }
    catch (e) { emit('ls:call', { method, url: u.pathname + u.search, path: u.pathname, status: 0, ok: false, ms: performance.now() - t0, lane: 'unreachable', headers: [] }); throw e; }
    const h = [...res.headers.entries()], g = (k) => (res.headers.get(k) || '');
    const d = { method, url: u.pathname + u.search, path: u.pathname, status: res.status, ok: res.ok, ms: performance.now() - t0,
      lane: (g('x-served-by') || g('x-laneshift-lane') || 'php').replace(/[^a-z0-9_-]/gi, '').toLowerCase() || 'php', cache: g('x-laneshift-cache'), canary: g('x-laneshift-canary'), headers: h, timing: g('server-timing') };
    hdrs.set(method + ' ' + d.url, d); emit('ls:call', d);
    return res;
  };

  // ---- lane() / show() wrappers (defined by /demo/demo.js, which loads first) ----
  const ol = window.lane, os = window.show;
  if (ol) window.lane = async (u, o = {}) => {
    const r = await ol(u, o), m = (o.method || 'GET').toUpperCase();
    r.url = norm(u); r.method = m; r.hdr = hdrs.get(m + ' ' + r.url) || null; return r;
  };
  PB.rawText = (r) => {
    const d = r.hdr; if (!d) return '';
    return `${r.method} ${r.url}\n\nHTTP ${d.status}\n` + d.headers.map(([k, v]) => `${k}: ${v}`).join('\n');
  };
  if (os) window.show = function (el, r, extra) {
    os(el, r, extra);
    try {
      const e = typeof el === 'string' ? $(el) : el, raw = PB.rawText(r);
      if (raw) { const d = document.createElement('details'); d.className = 'pb-raw'; d.innerHTML = '<summary>raw request and response headers</summary><pre></pre>'; d.querySelector('pre').textContent = raw; e.appendChild(d); }
      emit('ls:shown', { el: e, r });
    } catch (_) {}
  };

  // ---- isometric blocks (same faces as art/iso.js: neutral slab, php slab, rust block, go block) ----
  const H = { none: 10, php: 13, rust: 30, go: 26 };
  PB.cube = (lane, sig) => {
    const h = H[lane] ?? 10, p = (a) => a.map((q) => q.join(' ')).join('L');
    return `<svg class="iso" viewBox="-20 -42 40 56" aria-hidden="true"><g class="${sig ? 'sig' : ''}"><g class="tile l-${lane}">` +
      `<path class="fl" d="M${p([[-16, -h], [0, 8 - h], [0, 8], [-16, 0]])}z"/><path class="fr" d="M${p([[0, 8 - h], [16, -h], [16, 0], [0, 8]])}z"/><path class="ft" d="M${p([[0, -8 - h], [16, -h], [0, 8 - h], [-16, -h]])}z"/>` +
      `<path class="ed" d="M${p([[-16, -h], [0, 8 - h], [16, -h], [0, -8 - h]])}zM0 ${8 - h}V8M-16 -${h}V0L0 8L16 0V-${h}"/></g></g></svg>`;
  };

  // ---- rail ----
  function rails() {
    $$('.pb-rail').forEach((el) => {
      const lanes = (el.dataset.lanes || 'php').split(',');
      el.innerHTML = '<svg class="pb-wire" aria-hidden="true"></svg>' +
        `<div class="pb-node" data-n="browser"><div class="tilebox">${PB.cube('none')}</div><b>browser</b><span class="pb-ms"></span></div>` +
        `<div class="pb-node sig" data-n="proxy"><div class="tilebox">${PB.cube('none', 1)}</div><b>proxy</b><span class="pb-ms"></span></div>` +
        '<div class="pb-lanecol"></div><i class="pb-dot"></i>';
      lanes.forEach((l) => addLane(el, l));
      el._nodes = { browser: el.children[1], proxy: el.children[2] };
      wires(el); new ResizeObserver(() => wires(el)).observe(el);
    });
  }
  function addLane(el, l) {
    const col = el.querySelector('.pb-lanecol'); if (col.querySelector(`[data-n=${l}]`)) return;
    const n = document.createElement('div'); n.className = 'pb-node ' + l; n.dataset.n = l;
    n.innerHTML = `<div class="tilebox">${PB.cube(l)}</div><b>${l}</b><span class="pb-ms"></span>`; col.appendChild(n); wires(el);
  }
  const ctr = (el, n) => { const b = n.querySelector('.tilebox').getBoundingClientRect(), r = el.getBoundingClientRect(); return [b.left - r.left + b.width / 2, b.top - r.top + b.height * .62]; };
  function wires(el) {
    const b = ctr(el, el.querySelector('[data-n=browser]')), p = ctr(el, el.querySelector('[data-n=proxy]'));
    let d = `M${b} L${p}`;
    $$('.pb-lanecol .pb-node', el).forEach((n) => { const c = ctr(el, n); d += ` M${p} C${p[0] + 40},${p[1]} ${c[0] - 40},${c[1]} ${c}`; });
    el.querySelector('.pb-wire').innerHTML = `<path d="${d}"/>`;
  }
  const move = (dot, a, b, ms) => RM.matches ? Promise.resolve() : dot.animate([{ transform: `translate(${a[0]}px,${a[1]}px)`, opacity: 1 }, { transform: `translate(${b[0]}px,${b[1]}px)`, opacity: 1 }], { duration: ms, easing: 'cubic-bezier(.4,0,.2,1)', fill: 'forwards' }).finished.catch(() => {});
  async function travel(el, d) {
    if (d.lane && d.lane !== 'unreachable' && d.lane !== 'unknown') addLane(el, d.lane);
    const lane = el.querySelector(`.pb-lanecol [data-n=${d.lane}]`) || el.querySelector('.pb-lanecol .pb-node');
    const hit = d.cache === 'HIT', dot = el.querySelector('.pb-dot'), B = el.querySelector('[data-n=browser]'), P = el.querySelector('[data-n=proxy]');
    const nb = ctr(el, B), np = ctr(el, P), nl = ctr(el, lane), c = getComputedStyle(lane).getPropertyValue('--c') || 'var(--signal)';
    const dd = dot.cloneNode(); dd.style.setProperty('--c', c); el.appendChild(dd);
    await move(dd, nb, np, 220); light(P, '', 500);
    if (hit) { light(P, d.ms.toFixed(0) + ' ms HIT', 1600); await move(dd, np, nb, 240); }
    else {
      await move(dd, np, nl, 260); light(lane, d.ms.toFixed(0) + ' ms', 1500, !d.ok);
      dd.style.setProperty('--c', d.ok ? c : 'var(--bad)'); await move(dd, nl, np, 200); await move(dd, np, nb, 200);
    }
    dd.remove(); light(B, d.status ? 'HTTP ' + d.status : 'no answer', 1200, !d.ok);
  }
  function light(n, txt, hold, bad) {
    n.classList.add('on'); n.classList.toggle('bad', !!bad); n.querySelector('.pb-ms').textContent = txt;
    clearTimeout(n._t); n._t = setTimeout(() => n.classList.remove('on', 'bad'), hold);
  }

  // ---- "what just happened" feed ----
  const KEY = ['x-served-by', 'x-laneshift-cache', 'x-laneshift-canary', 'content-type'];
  const say = (d) => {
    for (const [re, fn] of PB.explains) if (re.test(d.path)) { const s = fn(d); if (s) return s; }
    return d.ok ? 'The browser asked, the proxy picked a lane, and that lane answered.' : 'The lane answered with an error status: look at the body below to see why.';
  };
  function feed(d) {
    $$('.pb-hap').forEach((ul) => {
      const e = ul.querySelector('.pb-empty'); if (e) e.remove();
      const li = document.createElement('li'); li.className = (d.ok ? d.lane : 'bad');
      const t = (d.timing.match(/dur=([\d.]+)/) || [])[1];
      li.innerHTML = `<div class="l1"><b>${esc(d.method)} ${esc(d.path)}</b><span class="badge ${esc(d.lane)}">${esc(d.lane)}</span><span class="badge ${d.ok ? 'ok' : 'bad'}">HTTP ${d.status}</span><span class="ms">${d.ms.toFixed(1)} ms</span></div><p>${say(d)}</p>` +
        `<div class="chips">${d.headers.filter(([k]) => KEY.includes(k)).map(([k, v]) => `<span class="pb-chip">${esc(k)}: <b>${esc(v)}</b></span>`).join('')}${t ? `<span class="pb-chip">server render: <b>${t} ms</b></span>` : ''}</div>`;
      ul.prepend(li); while (ul.children.length > 4) ul.lastChild.remove();
    });
  }
  document.addEventListener('ls:call', (e) => { rails.done && $$('.pb-rail').forEach((r) => travel(r, e.detail)); feed(e.detail); });

  // ---- helpers for page modules ----
  PB.ready = (fn) => (document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', fn) : fn());
  PB.play = (el, cls) => { if (RM.matches) return; el.classList.remove(cls); void el.offsetWidth; el.classList.add(cls); };
  PB.sleep = (ms) => new Promise((r) => setTimeout(r, RM.matches ? Math.min(ms, 30) : ms));
  // scramble: text settles from random glyphs into `to` (or scrambles away when `to` is random)
  PB.scramble = (el, to, ms = 700) => {
    if (RM.matches) { el.textContent = to; return Promise.resolve(); }
    const G = 'abcdefghijklmnopqrstuvwxyz0123456789+/=ABCDEF', t0 = performance.now();
    return new Promise((done) => { (function f(now) {
      const k = Math.min(1, (now - t0) / ms), n = Math.floor(to.length * k);
      el.textContent = to.slice(0, n) + Array.from({ length: to.length - n }, () => G[(Math.random() * G.length) | 0]).join('');
      k < 1 ? requestAnimationFrame(f) : (el.textContent = to, done());
    })(t0); });
  };
  PB.ready(() => { rails(); rails.done = true; });
})();
