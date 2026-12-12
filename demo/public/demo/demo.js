// Calls a URL on the real origin and reports which lane answered (X-Served-By header set by the lane itself).
window.lane = async function (url, opts = {}) {
  const csrf = document.querySelector('meta[name=csrf-token]').content;
  const init = { method: 'GET', credentials: 'same-origin', ...opts, headers: { Accept: 'application/json', ...(opts.headers || {}) } };
  if (init.method !== 'GET' && init.method !== 'HEAD') {
    init.headers['X-CSRF-TOKEN'] = opts.csrf === false ? 'wrong-token' : csrf;
    if (opts.json !== undefined) { init.headers['Content-Type'] = 'application/json'; init.body = JSON.stringify(opts.json); }
  }
  const t = performance.now();
  let res, text, out;
  try { res = await fetch(url, init); text = await res.text(); }
  catch (e) { out = { ok: false, lane: 'unreachable', status: 0, ms: performance.now() - t, body: String(e), data: null }; lastCall(out, init.method, url); return out; }
  let data = null; try { data = JSON.parse(text); } catch (_) {}
  out = { ok: res.ok, status: res.status, lane: res.headers.get('X-Served-By') || (data && data.lane) || 'unknown', ms: performance.now() - t, body: text, data };
  lastCall(out, init.method, url);
  return out;
};
window.badge = (lane) => `<span class="badge ${esc(lane)}">answered by ${esc(lane)}</span>`;
window.show = function (el, r, extra = '') {
  if (typeof el === 'string') el = document.querySelector(el);
  let pretty = r.body; try { pretty = JSON.stringify(JSON.parse(r.body), null, 2); } catch (_) {}
  el.innerHTML = `<div class="who">${badge(r.lane)} <span class="badge ${r.ok ? 'ok' : 'bad'}">HTTP ${r.status}</span> <span class="ms">${r.ms.toFixed(1)} ms</span><span class="mut">round trip</span> ${extra}</div><pre></pre>`;
  el.querySelector('pre').textContent = pretty.length > 6000 ? pretty.slice(0, 6000) + '\n…' : pretty;
};
window.esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

// status bar: the most recent lane call, live
function lastCall(r, method, url) {
  const el = document.getElementById('sb-last'); if (!el) return;
  el.innerHTML = `<span class="mut">last call</span> <span class="badge ${esc(r.lane)}">${esc(r.lane)}</span> <b>${esc(method)} ${esc(String(url).split('?')[0])}</b> <span class="ms">${r.ms.toFixed(1)} ms</span>`;
}

// status bar: how this page itself was delivered (Navigation Timing)
addEventListener('load', () => setTimeout(() => {
  const n = performance.getEntriesByType('navigation')[0]; if (!n) return;
  const f = (v) => v.toFixed(0) + ' ms';
  document.getElementById('sb-ttfb').textContent = f(n.responseStart - n.requestStart);
  document.getElementById('sb-load').textContent = f(n.loadEventStart > 0 ? n.loadEventStart : performance.now());
}, 0));

// theme toggle (dark by default, follows the OS until you pick)
function toggleTheme() {
  const cur = document.documentElement.dataset.theme || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark');
  const next = cur === 'dark' ? 'light' : 'dark';
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem('ls-theme', next); } catch (_) {}
}
document.getElementById('theme').onclick = toggleTheme;
addEventListener('keydown', (e) => {
  if (e.key !== 't' || e.metaKey || e.ctrlKey || e.altKey || /^(INPUT|SELECT|TEXTAREA)$/.test(document.activeElement.tagName)) return;
  toggleTheme();
});

// scroll reveals
const rv = document.querySelectorAll('.rv');
if ('IntersectionObserver' in window) {
  const io = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) { e.target.classList.add('in'); io.unobserve(e.target); } }), { threshold: .1 });
  rv.forEach((el) => io.observe(el));
} else rv.forEach((el) => el.classList.add('in'));
