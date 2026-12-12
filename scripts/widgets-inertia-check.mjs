// The "Inertia protocol" docs widget: the three lanes' /lane/{lane}/widgets/inertia must answer exactly what the widget predicts.
// node scripts/widgets-inertia-check.mjs <base url>
import { handle } from '../docs/.vitepress/theme/widgets/kit/inertiaEngine.ts'

const base = (process.argv[2] || 'http://localhost:8080').replace(/\/$/, '')
const VERSION = 'b2c1d4e5f60718293a4b5c6d7e8f9012'
const PROPS = {
  users: { $: 'lazy', value: [{ id: 1, name: 'Ann' }, { id: 2, name: 'Bo' }] }, title: 'Users', filters: { $: 'object', props: { q: '', page: 1 } },
  stats: { $: 'optional', value: { total: 2 } }, revenue: { $: 'defer', value: 1200, group: 'slow' }, notice: { $: 'always', value: 'always-on' },
  feed: { $: 'merge', value: [1, 2, 3] }, plans: { $: 'once', value: ['free', 'pro'], as: 'plans-key' },
}
const SHARED = { auth: { $: 'object', props: { user: { $: 'lazy', value: { id: 7, name: 'Demo' } } } } }
const X = { 'X-Inertia': 'true', 'X-Inertia-Version': VERSION }
const partial = (h) => ({ ...X, 'X-Inertia-Partial-Component': 'Users/Index', ...h })
const errors = { default: { name: ['The name field is required.', 'Too short.'], email: ['Bad email.'] } }
const CASES = {
  'first load': {}, visit: { headers: X }, stale: { headers: { ...X, 'X-Inertia-Version': 'old' } },
  'partial only': { headers: partial({ 'X-Inertia-Partial-Data': 'users,stats' }) }, deferred: { headers: partial({ 'X-Inertia-Partial-Data': 'revenue' }) },
  except: { headers: partial({ 'X-Inertia-Partial-Except': 'users,feed' }) }, once: { headers: { ...X, 'X-Inertia-Except-Once-Props': 'plans-key' } },
  'put redirect': { method: 'PUT', headers: X, respond: { redirect: '/users' } }, fragment: { method: 'POST', headers: X, respond: { redirect: '/users#top' } },
  location: { method: 'POST', headers: X, respond: { location: 'https://example.com/away' } }, empty: { headers: { ...X, Referer: 'http://localhost/users' }, respond: { empty: true } },
  errors: { headers: X, session: { errors } }, 'error bag': { headers: { ...X, 'X-Inertia-Error-Bag': 'createUser' }, session: { errors } },
  'flash + history': { headers: X, session: { flash: { toast: 'Saved' }, clear_history: true }, encrypt_history: true },
}
const canon = (v) => Array.isArray(v) ? `[${v.map(canon)}]` : v && typeof v === 'object' ? `{${Object.keys(v).sort().map((k) => `${k}:${canon(v[k])}`)}}` : JSON.stringify(v)
const pageOf = (body) => { try { const m = body.match(/type="application\/json">(.*?)<\/script>/s); return JSON.parse(m ? m[1] : body) } catch { return undefined } }
let bad = 0
for (const [name, c] of Object.entries(CASES)) {
  const q = { method: 'GET', uri: '/users?page=1', headers: {}, session: {}, respond: {}, encrypt_history: false, ...c }
  const want = handle({ component: 'Users/Index', version: VERSION, shared: SHARED, props: PROPS, encrypt_history: q.encrypt_history, respond: q.respond }, { method: q.method, uri: q.uri, headers: q.headers, session: q.session })
  for (const lane of ['php', 'rust', 'go']) {
    const res = await fetch(`${base}/lane/${lane}/widgets/inertia`, { method: 'POST', headers: { 'Content-Type': 'application/json', Accept: 'application/json' }, body: JSON.stringify(q) })
    const r = await res.json().catch(() => ({}))
    const diff = [r.status !== want.status && `status ${r.status} != ${want.status}`,
      r.status === 200 && want.headers['content-type'] !== r.headers?.['content-type'] && 'content-type', // lanes send no body, so no content-type, on 409s and redirects
      ...['x-inertia', 'x-inertia-location', 'x-inertia-redirect', 'x-inertia-version', 'location'].map((k) => r.headers?.[k] !== want.headers[k] && `${k}: ${r.headers?.[k]} != ${want.headers[k]}`),
      want.page && canon(pageOf(r.body)) !== canon(pageOf(want.body)) && `page\n  got  ${canon(pageOf(r.body))}\n  want ${canon(pageOf(want.body))}`].filter(Boolean)
    if (diff.length) { bad++; console.log(`${name} [${lane}] HTTP ${res.status}:`, diff.join('; ')) }
  }
}
console.log(`${Object.keys(CASES).length} cases x 3 lanes, ${bad} differ`)
process.exit(bad ? 1 : 0)
