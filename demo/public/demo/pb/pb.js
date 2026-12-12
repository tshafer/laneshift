// laneshift demo, polish B: motion helpers + an event bus on top of the shared UI kit (/demo/ui/ui.js).
//   ls:call  { method, url, path, status, ok, ms, lane, cache, canary, viaLane }   every same-origin API call
//   ls:shown { el, r }                                                           an output panel was painted by show()
// Calls made with raw fetch() (not lane()) are handed to the kit's hero diorama so they animate too.
(() => {
  const RM = matchMedia('(prefers-reduced-motion: reduce)');
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const PB = (window.PB = { RM, $, $$ });
  const quiet = []; PB.quiet = (re) => quiet.push(re);
  const emit = (name, detail) => document.dispatchEvent(new CustomEvent(name, { detail }));
  const SKIP = /\.(js|css|svg|png|webp|jpe?g|gif|woff2?|ico|map)$|^\/(shared|art|assets)\/|^\/__laneshift\/fallback$/;
  let inLane = 0, flying = 0;

  const of = window.fetch;
  window.fetch = async function (input, init) {
    let u; try { u = new URL(typeof input === 'string' ? input : input.url, location.href); } catch (_) { return of.apply(this, arguments); }
    if (u.origin !== location.origin || SKIP.test(u.pathname) || quiet.some((q) => q.test(u.pathname))) return of.apply(this, arguments);
    const method = ((init && init.method) || (typeof input !== 'string' && input.method) || 'GET').toUpperCase(), t0 = performance.now(), via = inLane > 0;
    let res;
    try { res = await of.apply(this, arguments); }
    catch (e) { emit('ls:call', { method, url: u.pathname + u.search, path: u.pathname, status: 0, ok: false, ms: performance.now() - t0, lane: 'unreachable', viaLane: via }); throw e; }
    const g = (k) => res.headers.get(k) || '';
    const d = { method, url: u.pathname + u.search, path: u.pathname, status: res.status, ok: res.ok, ms: performance.now() - t0, viaLane: via,
      lane: (g('x-laneshift-lane') || 'unknown').replace(/[^a-z0-9_-]/gi, '').toLowerCase() || 'unknown', cache: g('x-laneshift-cache'), canary: g('x-laneshift-canary') };
    emit('ls:call', d);
    return res;
  };

  // lane() calls already animate in the kit; raw fetch() calls are bridged to the same diorama (at most 5 dots at once)
  document.addEventListener('ls:call', (e) => {
    const d = e.detail, LS = window.LS;
    if (d.viaLane || !LS || !LS.trip || flying >= 5) return;
    flying++; const t = LS.trip(); t.end({ lane: d.lane, status: d.status, ok: d.ok, ms: d.ms }); setTimeout(() => flying--, 1500);
  });

  const ol = window.lane, os = window.show;
  if (ol) window.lane = async (u, o) => { inLane++; try { return await ol(u, o); } finally { inLane--; } };
  if (os) window.show = function (el, r, extra) { os(el, r, extra); try { emit('ls:shown', { el: typeof el === 'string' ? $(el) : el, r }); } catch (_) {} };

  PB.ready = (fn) => (document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', fn) : fn());
  PB.play = (el, cls) => { if (RM.matches || !el) return; el.classList.remove(cls); void el.offsetWidth; el.classList.add(cls); };
  PB.sleep = (ms) => new Promise((r) => setTimeout(r, RM.matches ? Math.min(ms, 30) : ms));
  // text settles from random glyphs into `to`
  PB.scramble = (el, to, ms = 700) => {
    if (RM.matches) { el.textContent = to; return Promise.resolve(); }
    const G = 'abcdefghijklmnopqrstuvwxyz0123456789+/=ABCDEF', t0 = performance.now();
    return new Promise((done) => { (function f(now) {
      const k = Math.min(1, (now - t0) / ms), n = Math.floor(to.length * k);
      el.textContent = to.slice(0, n) + Array.from({ length: to.length - n }, () => G[(Math.random() * G.length) | 0]).join('');
      k < 1 ? requestAnimationFrame(f) : (el.textContent = to, done());
    })(t0); });
  };
})();
