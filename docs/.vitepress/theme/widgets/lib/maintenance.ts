// Port of Laneshift\Maintenance::decide() + §18 lane behaviour (secret bypass cookie, health always passes, fail closed).
import { b64, hmacSha256Hex, timingSafeEqual, unb64, fromUtf8, utf8 } from './hash.ts'
export const HEALTH = '/__laneshift/health'
export interface Payload { except?: string[]; redirect?: string; retry?: number; refresh?: number; secret?: string; status?: number; template?: string }
export type Decision = { pass: true; why: string } | { pass: false; status: number; headers: Record<string, string>; why: string; setCookie?: string }
const trimSlash = (s: string) => s.replace(/^\/+|\/+$/g, '') || '/'
const re = (g: string) => new RegExp('^' + g.split('*').map((p) => p.replace(/[.+?^${}()|[\]\\]/g, '\\$&')).join('.*') + '$')
/** the PHP decide(): null = let through */
export function decide(path: string, p: Payload | null): { status: number; headers: Record<string, string> } | null {
  if (p === null || path === HEALTH) return null
  const t = trimSlash(path)
  for (const e of p.except ?? []) if (re(trimSlash(e)).test(t)) return null
  if (p.redirect && trimSlash(p.redirect) !== t) return { status: 302, headers: { Location: p.redirect } }
  const headers: Record<string, string> = {}
  if (p.retry) headers['Retry-After'] = String(p.retry)
  if (p.refresh) headers['Refresh'] = String(p.refresh)
  return { status: p.status ?? 503, headers }
}
export async function bypassCookie(secret: string, now = Math.floor(Date.now() / 1000)) {
  const expires_at = now + 12 * 3600
  const mac = await hmacSha256Hex(utf8(secret), String(expires_at))
  const json = JSON.stringify({ expires_at, mac })
  return { value: b64(utf8(json)), json, expires_at, mac }
}
export async function cookieValid(value: string, secret: string, now = Math.floor(Date.now() / 1000)) {
  try { const o = JSON.parse(fromUtf8(unb64(value))); return o.expires_at > now && timingSafeEqual(await hmacSha256Hex(utf8(secret), String(o.expires_at)), String(o.mac)) } catch { return false }
}
export async function lane(path: string, p: Payload | null | 'unreadable', cookie: string | null, now = Math.floor(Date.now() / 1000)): Promise<Decision> {
  if (p === null) return { pass: true, why: 'not down (no down file)' }
  if (path === HEALTH) return { pass: true, why: 'health path always passes' }
  if (p === 'unreadable') return { pass: false, status: 503, headers: {}, why: 'payload unreadable: fails closed' }
  const t = trimSlash(path)
  for (const e of p.except ?? []) if (re(trimSlash(e)).test(t)) return { pass: true, why: `except "${e}" matches` }
  if (p.secret && t === p.secret) {
    const c = await bypassCookie(p.secret, now)
    return { pass: false, status: 302, headers: { Location: '/' }, why: 'secret path: set bypass cookie (12 h), redirect to /', setCookie: `laravel_maintenance=${c.value}` }
  }
  if (p.secret && cookie && (await cookieValid(cookie, p.secret, now))) return { pass: true, why: 'valid laravel_maintenance cookie' }
  const d = decide(path, p)!
  return { pass: false, status: d.status, headers: d.headers, why: d.status === 302 ? 'redirect from payload' : p.template ? 'template rendered' : 'down: ' + d.status }
}
