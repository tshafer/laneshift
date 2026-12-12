// Demo-stack plumbing shared by the live widgets: POSTs need the session's CSRF token (PHP) and `X-Laneshift-Demo: 1` (the Go lane's guard).
// The token comes from GET /lane/php/session, which starts the shared Laravel session cookie that rust and go read too.
import type { Hit } from './live'
type Call = (path: string, init?: any) => Promise<Hit | null>
export type Lane = 'php' | 'rust' | 'go'
let tok: Promise<string> | undefined
export const csrf = (call: Call, force = false) => (!tok || force ? (tok = call('/lane/php/session').then((h) => h?.json?.csrf_token ?? '')) : tok)
/** POST json to /lane/<lane><path>; null = stack offline */
export async function post(call: Call, lane: Lane, path: string, json: unknown = {}, extra: Record<string, string> = {}): Promise<Hit | null> {
  const t = await csrf(call)
  const go = (t: string) => call(`/lane/${lane}${path}`, { method: 'POST', json, headers: { 'X-CSRF-TOKEN': t, 'X-Laneshift-Demo': '1', ...extra } })
  const h = await go(t)
  return h && (h.status === 419 || h.status === 403) ? go(await csrf(call, true)) : h  // session expired: fetch a fresh token once
}
/** log in as the seeded demo user through php (POST /login), then refresh the cached CSRF token */
export async function login(call: Call): Promise<Hit | null> {
  const t = await csrf(call, true)
  const h = await call('/login', { method: 'POST', redirect: 'follow', form: { _token: t, email: 'demo@example.com', password: 'password' }, headers: { 'X-CSRF-TOKEN': t } })
  await csrf(call, true)
  return h
}
