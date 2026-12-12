// §22 response cache: entry key, eligibility, tags.
import { sha1Hex } from './hash.ts'
export interface Req { method: string; host: string; path: string; query: string; headers: Record<string, string> }
export function canonQuery(q: string) { return q.replace(/^\?/, '').split('&').filter(Boolean).sort().join('&') }
export const varyValues = (r: Req, vary: string[]) => vary.map((h) => r.headers[h.toLowerCase()] ?? '').join(',')
export const keyInput = (r: Req, vary: string[]) => [r.method, r.host, r.path, canonQuery(r.query), varyValues(r, vary)].join('|')
export async function entryKey(r: Req, vary: string[], prefix = '') { return `${prefix}laneshift:rcache:${await sha1Hex(keyInput(r, vary))}` }
export function eligible(r: Req, vary: string[], resp: { status: number; setCookie?: boolean }): { ok: boolean; why: string } {
  if (!['GET', 'HEAD'].includes(r.method)) return { ok: false, why: `${r.method} is not GET/HEAD` }
  if (r.headers['authorization'] !== undefined && !vary.map((v) => v.toLowerCase()).includes('authorization')) return { ok: false, why: 'Authorization header and not in vary' }
  if (resp.status !== 200) return { ok: false, why: `status ${resp.status} is not 200` }
  if (resp.setCookie) return { ok: false, why: 'response sets a cookie' }
  return { ok: true, why: 'GET/HEAD, 200, no Set-Cookie' }
}
