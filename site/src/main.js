import './style.css'
import { initNav } from './nav.js'

const $ = (s, r = document) => r.querySelector(s)
const $$ = (s, r = document) => [...r.querySelectorAll(s)]
const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]))
const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches

initNav(Object.values(import.meta.glob('../../docs/bench/results.json', { eager: true, import: 'default' }))[0])

/* ---------- theme ---------- */
function toggleTheme() {
  const el = document.documentElement
  const dark = (el.dataset.theme || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark')) === 'dark'
  el.dataset.theme = dark ? 'light' : 'dark'
  try { localStorage.setItem('theme', el.dataset.theme) } catch {}
}
$$('#theme,#theme2').forEach(b => b.addEventListener('click', toggleTheme))

/* ---------- copy ---------- */
$$('[data-copy]').forEach(b => b.addEventListener('click', async () => {
  try { await navigator.clipboard.writeText($(b.dataset.copy).textContent); b.textContent = 'Copied' } catch { b.textContent = '⌘C' }
  setTimeout(() => (b.textContent = 'Copy'), 1500)
}))

/* ---------- features ---------- */
const FEATURES = [
  ['Route map', 'One PHP config assigns paths and methods to lanes. First match wins, PHP is the fallback.'],
  ['Shared sessions', 'Decrypts Laravel cookies; reads Redis and database sessions.'],
  ['Auth', 'Resolves the logged-in user id from the session in any lane.'],
  ['CSRF checks', 'Validates X-CSRF-TOKEN, X-XSRF-TOKEN or _token the way Laravel does.'],
  ['Cache', 'Same keys and serialization as Laravel, so lanes and PHP share hits.'],
  ['Locks', 'Redis locks with owner tokens and safe release, compatible with RedisLock.'],
  ['Queue bridge', 'Push and consume Laravel-format jobs from Rust or Go; failures land in failed_jobs.'],
  ['Model import', 'laneshift:models emits Rust and Go structs from your Eloquent schema.'],
  ['Shadow requests', 'Replay sampled GETs against PHP and diff status, body and latency.'],
  ['Doctor and proxy', 'laneshift:doctor audits setup; proxy binary or Caddy, Nginx and Traefik rules.'],
]
// Round-2 features 11-19, keyed by feature number (17 was never assigned, so it is simply absent).
const ROUND2 = {
  11: ['Sanctum tokens', 'Bearer id|secret checked against personal_access_tokens with Sanctum\'s expiry and ability rules; Go can mint tokens too.'],
  12: ['Shared rate limiting', 'Laravel RateLimiter keys, so PHP, lanes and the proxy spend one counter. Optional edge limit in the route map.'],
  13: ['Tracing and JSON logs', 'Request id, W3C traceparent, one JSON log line per request, optional OTLP export.'],
  14: ['Benchmarks', 'laneshift-bench writes machine, methodology and p50/p95/p99 to results.json. The docs render the file.'],
  15: ['make:lane and suggest', 'Scaffold a lane with health, maintenance and flags wired, and rank which routes to move first.'],
  16: ['SSE and WebSocket', 'The proxy flushes event streams per write and tunnels WebSocket upgrades. Lanes need no change.'],
  18: ['Flags and maintenance', 'php artisan down and shared feature flags with percentage rollouts, honoured by every lane.'],
  19: ['Docker compose', 'laneshift:compose writes a compose file and Dockerfiles for PHP, Rust, Go and the proxy.'],
}
const cell = (n, t, d, soon) => `<div class="cell${soon ? ' soon' : ''}"><div class="no"><span>${String(n).padStart(2, '0')}</span>${soon ? '<span class="dot off"></span>' : '<span class="dot"></span>'}</div><h3>${esc(t)}</h3><p>${esc(d)}</p></div>`
$('#feat').innerHTML = FEATURES.map((f, i) => cell(i + 1, ...f)).join('')
$('#feat2').innerHTML = Object.keys(ROUND2).map(Number).sort((a, b) => a - b).map(n => cell(n, ...ROUND2[n])).join('')
// Round-2 features 11-18 (ARCHITECTURE.md §11-§20), in order.
const ROUND2 = [
  ['Sanctum tokens', 'Bearer id|secret checked against personal_access_tokens, with abilities, expiry and 401/403 like Laravel.'],
  ['Shared rate limits', 'Same Redis keys as Illuminate RateLimiter, so PHP, Rust and Go count against one limit; optional at the proxy edge.'],
  ['Tracing', 'Request id and W3C traceparent from the proxy through every lane, echoed back; optional OTLP export.'],
  ['Maintenance mode', 'php artisan down also answers 503 in the lanes, with except paths and secret bypass as in Laravel.'],
  ['Feature flags', 'One flag entry in the Laravel cache, evaluated by percentage, user and lane in PHP and the lanes.'],
  ['Streaming', 'SSE flushed per write and WebSocket tunnelled through the proxy, no buffering.'],
  ['Access log', 'One JSON line per request: trace ids, lane, route, status, duration, rate-limit and shadow flags.'],
  ['Bench and tooling', 'laneshift-bench, plus make:lane, suggest and compose commands to add and pick lanes.'],
]
const cell = (n, t, d, soon) => `<div class="cell${soon ? ' soon' : ''}"><div class="no"><span>${String(n).padStart(2, '0')}</span>${soon ? '<span class="dot off"></span>' : '<span class="dot"></span>'}</div><h3>${esc(t)}</h3><p>${esc(d)}</p></div>`
$('#feat').innerHTML = FEATURES.map((f, i) => cell(i + 1, ...f)).join('')
$('#feat2').innerHTML = ROUND2.map((f, i) => cell(11 + i, ...f)).join('')

/* ---------- route matching (shared by hero + playground) ---------- */
const globRe = g => new RegExp('^' + g.split('*').map(s => s.replace(/[.+?^${}()|[\]\\]/g, '\\$&')).join('.*') + '$')
function parseMap(text) {
  const rules = [], errors = []
  text.split('\n').forEach((raw, i) => {
    const line = raw.replace(/#.*/, '').trim()
    if (!line) return
    const [path, lane, ...rest] = line.split(/\s+/)
    if (!path.startsWith('/')) return errors.push(`line ${i + 1}: path must start with /`)
    if (!['rust', 'go', 'php'].includes(lane)) return errors.push(`line ${i + 1}: lane must be rust, go or php`)
    const r = { path, lane, methods: null, shadow: false, line: i + 1, re: globRe(path) }
    for (const x of rest) x === 'shadow' ? (r.shadow = true) : (r.methods = x.toUpperCase().split(','))
    rules.push(r)
  })
  return { rules, errors }
}
function route(rules, method, path) {
  const p = path.split(/[?#]/)[0] || '/'
  const trace = []
  for (const r of rules) {
    const okPath = r.re.test(p), okM = !r.methods || r.methods.includes(method)
    trace.push({ r, okPath, okM, hit: okPath && okM })
    if (okPath && okM) return { hit: r, trace }
  }
  return { hit: null, trace }
}

/* ---------- hero router ---------- */
const DEMO_MAP = parseMap(`/search* rust
/export/* go GET,POST
/api/v2/* rust shadow`).rules
const STREAM = [['GET', '/search?q=lamp'], ['GET', '/shop'], ['GET', '/export/orders.csv'], ['POST', '/cart/add'], ['GET', '/api/v2/products'], ['GET', '/search?q=desk'], ['POST', '/export/orders'], ['GET', '/login'], ['GET', '/api/v2/products?page=2']]
const rtEl = $('#rt'), pk = $('#packets'), NS = 'http://www.w3.org/2000/svg'
const COLOR = { rust: 'var(--lane-rust)', go: 'var(--lane-go)', php: 'var(--lane-php)' }
let routed = 0
function fly(pathId, color, dash) {
  const path = $(pathId); if (!path) return
  const len = path.getTotalLength(), c = document.createElementNS(NS, 'circle')
  c.setAttribute('r', 4); c.setAttribute('class', 'packet'); c.style.fill = dash ? 'none' : color; c.style.color = color
  if (dash) { c.style.stroke = color; c.style.strokeWidth = 1.5 }
  pk.appendChild(c)
  const t0 = performance.now(), D = 560
  const step = t => { const k = Math.min(1, (t - t0) / D), pt = path.getPointAtLength(k * len); c.setAttribute('cx', pt.x); c.setAttribute('cy', pt.y); k < 1 ? requestAnimationFrame(step) : c.remove() }
  requestAnimationFrame(step)
}
function tick(i) {
  const [m, p] = STREAM[i % STREAM.length], { hit } = route(DEMO_MAP, m, p), lane = hit ? hit.lane : 'php'
  $$('.node', $('#router')).forEach(n => n.classList.remove('on'))
  $('#n-' + lane).classList.add('on')
  fly('#p-in', 'var(--signal)')
  setTimeout(() => { fly('#p-' + lane, COLOR[lane]); if (hit && hit.shadow && ['GET', 'HEAD'].includes(m)) fly('#p-php', COLOR.php, true) }, 520)
  const li = document.createElement('li'); li.className = 'new'
  li.innerHTML = `<span class="dot ${lane}"></span><span class="m">${m}</span><span>${esc(p)}</span><span class="tag ${lane}">${lane}</span><b>${hit && hit.shadow ? '<span class="tag shadow">+php</span>' : ''}</b>`
  rtEl.prepend(li); setTimeout(() => li.classList.remove('new'), 900)
  while (rtEl.children.length > 5) rtEl.lastChild.remove()
  $('#rt-count').textContent = `${++routed} routed`
}
if (reduced) { for (let i = 4; i >= 0; i--) tick(i) } else {
  let i = 0, timer, vis = true
  const loop = () => { if (vis && !document.hidden) tick(i++); timer = setTimeout(loop, 1500) }
  new IntersectionObserver(e => (vis = e[0].isIntersecting)).observe($('#router'))
  tick(i++); timer = setTimeout(loop, 1500)
}

/* ---------- playground ---------- */
const mapEl = $('#map'), pathEl = $('#path'), methEl = $('#meth')
mapEl.value = `# first match wins; PHP is the fallback
/search*     rust
/export/*    go    GET,POST
/api/v2/*    rust  shadow
/webhooks/*  go    POST`
const SAMPLES = [['GET', '/search?q=lamp'], ['GET', '/export/orders.csv'], ['PUT', '/export/orders'], ['POST', '/webhooks/stripe'], ['GET', '/api/v2/products'], ['GET', '/shop/desk-lamp'], ['POST', '/login']]
$('#chips').innerHTML = SAMPLES.map(([m, p], i) => `<button data-i="${i}">${m} ${esc(p)}</button>`).join('')
$('#chips').addEventListener('click', e => { const b = e.target.closest('button'); if (!b) return; const [m, p] = SAMPLES[b.dataset.i]; methEl.value = m; pathEl.value = p; render() })
function render() {
  const { rules, errors } = parseMap(mapEl.value), m = methEl.value, p = pathEl.value.trim() || '/'
  const err = $('#pg-err'); err.hidden = !errors.length; err.textContent = errors.join(' · ')
  $('#pg-rules').textContent = `${rules.length} rule${rules.length === 1 ? '' : 's'}`
  const { hit, trace } = route(rules, m, p), lane = hit ? hit.lane : 'php'
  $('#verdict').innerHTML = `<span class="dot ${lane}"></span><div><span class="big" style="color:var(--lane-${lane})">${lane}</span><small>${m} ${esc(p.split(/[?#]/)[0])} ${hit ? `· rule on line ${hit.line}` : '· no rule matched, PHP fallback'}${hit && hit.shadow ? (['GET', 'HEAD'].includes(m) ? ' · sampled replay to php, diffed' : ' · shadow skipped: only GET/HEAD are replayed') : ''}</small></div>`
  $('#trace').innerHTML = trace.map(t => `<li class="${t.hit ? 'hit' : ''}"><span>${t.hit ? '✓' : '·'}</span><span>${esc(t.r.path)}${t.r.methods ? ' [' + t.r.methods.join(',') + ']' : ''}</span><span class="tag ${t.r.lane}">${t.r.lane}</span></li>`).join('')
    + (hit ? '' : `<li class="hit"><span>✓</span><span>fallback</span><span class="tag php">php</span></li>`)
  + trace.filter(t => !t.hit && t.okPath && !t.okM).map(t => `<li class="skip2"><span></span><span>${esc(t.r.path)} matched path, not method ${m}</span><span></span></li>`).join('')
}
;[mapEl, pathEl, methEl].forEach(e => e.addEventListener('input', render)); render()

/* ---------- code tabs ---------- */
const tabs = $$('[role=tab]', $('#codebox'))
function pick(i) {
  tabs.forEach((t, j) => { t.setAttribute('aria-selected', i === j); t.tabIndex = i === j ? 0 : -1; $('#' + t.getAttribute('aria-controls')).hidden = i !== j })
  tabs[i].focus()
}
tabs.forEach((t, i) => { t.addEventListener('click', () => pick(i)); t.addEventListener('keydown', e => { const d = { ArrowRight: 1, ArrowLeft: -1 }[e.key]; if (d) { e.preventDefault(); pick((i + d + tabs.length) % tabs.length) } else if (e.key === 'Home') pick(0), e.preventDefault(); else if (e.key === 'End') pick(tabs.length - 1), e.preventDefault() }) })
$$('.pane', $('#codebox')).forEach((p, i) => { if (i) p.hidden = true })

/* ---------- bench: show real results if the harness wrote them, else the measure-it-yourself block ---------- */
const found = Object.values(import.meta.glob('../../docs/bench/results.json', { eager: true, import: 'default' }))[0]
if (found) {
  const rows = (Array.isArray(found) ? found : found.results || found.rows || []).filter(r => r && typeof r === 'object')
  const meta = Array.isArray(found) ? {} : Object.fromEntries(Object.entries(found).filter(([, v]) => v === null || typeof v !== 'object'))
  $('#bench-h').textContent = 'Measured'
  $('#bench-p').innerHTML = 'From <code>docs/bench/results.json</code>, written by the bench harness. ' + Object.entries(meta).map(([k, v]) => `<code>${esc(k)}=${esc(v)}</code>`).join(' ')
  const cols = [...new Set(rows.flatMap(r => Object.keys(r).filter(k => typeof r[k] !== 'object')))]
  $('#bench-body').className = ''
  $('#bench-body').innerHTML = rows.length
    ? `<div class="tablewrap"><table><thead><tr>${cols.map(c => `<th>${esc(c)}</th>`).join('')}</tr></thead><tbody>${rows.map(r => `<tr>${cols.map(c => `<td>${esc(r[c] ?? '')}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`
    : `<div class="frame"><pre class="jl">${esc(JSON.stringify(found, null, 2))}</pre></div>`
}

/* ---------- command bar ---------- */
const CMDS = [['Playground', '#playground'], ['How it works', '#how'], ['Code', '#code'], ['Features', '#features'], ['Shadow migration', '#shadow'], ['Numbers', '#bench'], ['Lane comparison', '#lanes'], ['FAQ', '#faq'], ['Docs', '../docs/'], ['Live demo', '../demo/home'], ['GitHub', 'https://github.com/dply-io/laneshift'], ['Toggle theme', null]]
const dlg = $('#palette'), pq = $('#pq'), pl = $('#plist'); let sel = 0, shown = CMDS
function drawPal() {
  const q = pq.value.toLowerCase(); shown = CMDS.filter(c => c[0].toLowerCase().includes(q)); sel = Math.min(sel, Math.max(0, shown.length - 1))
  pl.innerHTML = shown.map((c, i) => `<li role="option"><a href="${c[1] || '#'}" data-i="${i}" aria-selected="${i === sel}">${esc(c[0])}<span>${c[1] ? (c[1][0] === '#' ? c[1] : '↗') : '◐'}</span></a></li>`).join('')
}
function go(c) { dlg.close(); if (!c) return toggleTheme(); if (c[1][0] === '#') location.hash = c[1]; else location.href = c[1] }
function openPal() { pq.value = ''; sel = 0; drawPal(); dlg.showModal(); pq.focus() }
$('#cmd').addEventListener('click', openPal)
addEventListener('keydown', e => {
  if (((e.metaKey || e.ctrlKey) && e.key === 'k') || (e.key === '/' && !/input|textarea|select/i.test(document.activeElement.tagName) && !dlg.open)) { e.preventDefault(); dlg.open ? dlg.close() : openPal() }
})
pq.addEventListener('input', () => { sel = 0; drawPal() })
pq.addEventListener('keydown', e => {
  if (e.key === 'ArrowDown') { sel = Math.min(sel + 1, shown.length - 1); drawPal(); e.preventDefault() }
  else if (e.key === 'ArrowUp') { sel = Math.max(sel - 1, 0); drawPal(); e.preventDefault() }
  else if (e.key === 'Enter' && shown[sel]) { e.preventDefault(); go(shown[sel]) }
})
pl.addEventListener('click', e => { const a = e.target.closest('a'); if (a) { e.preventDefault(); go(shown[a.dataset.i]) } })
dlg.addEventListener('click', e => { if (e.target === dlg) dlg.close() })

/* ---------- scroll reveals ---------- */
const io = new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { e.target.classList.add('in'); io.unobserve(e.target) } }), { threshold: .12 })
$$('.reveal').forEach(el => io.observe(el))
