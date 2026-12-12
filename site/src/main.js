import './style.css'

const features = [
  ['Route map', 'One PHP config assigns paths and methods to lanes. First match wins.'],
  ['Shared sessions', 'Decrypts Laravel cookies; reads Redis and database sessions.'],
  ['Auth', 'Resolves the logged-in user id from the session in any lane.'],
  ['CSRF checks', 'Validates X-CSRF-TOKEN, X-XSRF-TOKEN or _token like Laravel does.'],
  ['Cache', 'Same keys and serialization as Laravel, so lanes and PHP share hits.'],
  ['Locks', 'Redis locks with owner tokens and safe release, compatible with RedisLock.'],
  ['Queue bridge', 'Push and consume Laravel-format jobs from Rust or Go.'],
  ['Model import', 'laneshift:models emits Rust and Go structs from your Eloquent schema.'],
  ['Shadow requests', 'Replay sampled traffic against PHP and diff the results.'],
  ['Doctor and proxy', 'laneshift:doctor audits setup; proxy binary or Caddy/Nginx/Traefik rules.'],
]
document.getElementById('feat').innerHTML = features
  .map(([t, d], i) => `<li><span class="n">${String(i + 1).padStart(2, '0')}</span><h3>${t}</h3><p>${d}</p></li>`).join('')

// tabs
const tabs = document.querySelectorAll('[role=tab]')
tabs.forEach(b => b.addEventListener('click', () => {
  tabs.forEach(t => t.setAttribute('aria-selected', t === b))
  document.querySelectorAll('[data-pane]').forEach(p => (p.hidden = p.dataset.pane !== b.dataset.tab))
}))

// copy buttons
document.querySelectorAll('.copy').forEach(b => b.addEventListener('click', async () => {
  try { await navigator.clipboard.writeText(b.previousElementSibling.textContent); b.textContent = 'Copied' }
  catch { b.textContent = 'Press ⌘C' }
  setTimeout(() => (b.textContent = 'Copy'), 1500)
}))

// theme
document.getElementById('theme').addEventListener('click', () => {
  const el = document.documentElement
  const dark = (el.dataset.theme || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')) === 'dark'
  el.dataset.theme = dark ? 'light' : 'dark'
  try { localStorage.setItem('theme', el.dataset.theme) } catch {}
})
