// Calls a URL on the real origin and reports which lane answered (X-Served-By header set by the lane itself).
window.lane = async function (url, opts = {}) {
  const csrf = document.querySelector('meta[name=csrf-token]').content;
  const init = { method: 'GET', credentials: 'same-origin', ...opts, headers: { Accept: 'application/json', ...(opts.headers || {}) } };
  if (init.method !== 'GET' && init.method !== 'HEAD') {
    init.headers['X-CSRF-TOKEN'] = opts.csrf === false ? 'wrong-token' : csrf;
    if (opts.json !== undefined) { init.headers['Content-Type'] = 'application/json'; init.body = JSON.stringify(opts.json); }
  }
  const t = performance.now();
  let res, text;
  try { res = await fetch(url, init); text = await res.text(); }
  catch (e) { return { ok: false, lane: 'unreachable', status: 0, ms: performance.now() - t, body: String(e), data: null }; }
  let data = null; try { data = JSON.parse(text); } catch (_) {}
  return { ok: res.ok, status: res.status, lane: res.headers.get('X-Served-By') || (data && data.lane) || 'unknown', ms: performance.now() - t, body: text, data };
};
window.badge = (lane) => `<span class="badge ${lane}">answered by: ${lane}</span>`;
window.show = function (el, r, extra = '') {
  if (typeof el === 'string') el = document.querySelector(el);
  let pretty = r.body; try { pretty = JSON.stringify(JSON.parse(r.body), null, 2); } catch (_) {}
  el.innerHTML = `<div class="who">${badge(r.lane)} <span class="badge ${r.ok ? 'ok' : 'bad'}">HTTP ${r.status}</span> <span class="mut">${r.ms.toFixed(1)} ms round trip</span> ${extra}</div><pre></pre>`;
  el.querySelector('pre').textContent = pretty.length > 6000 ? pretty.slice(0, 6000) + '\n…' : pretty;
};
window.esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
