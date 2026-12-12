// PHP serialize() for JSON-ish values (what Laravel's cache stores). Numeric values are stored raw by the Redis cache store.
import { utf8 } from './util'
export function phpSerialize(v: any): string {
  if (v === null || v === undefined) return 'N;'
  if (typeof v === 'boolean') return `b:${v ? 1 : 0};`
  if (typeof v === 'number') return Number.isInteger(v) ? `i:${v};` : `d:${v};`
  if (typeof v === 'string') return `s:${utf8(v).length}:"${v}";`
  if (Array.isArray(v)) return `a:${v.length}:{${v.map((x, i) => `i:${i};${phpSerialize(x)}`).join('')}}`
  const k = Object.keys(v)
  return `a:${k.length}:{${k.map((x) => phpSerialize(x) + phpSerialize(v[x])).join('')}}`
}
/** what lands in Redis: raw for integers/floats (RedisStore::serialize), serialize() otherwise */
export const cacheValue = (v: any) => (typeof v === 'number' && Number.isFinite(v) ? String(v) : phpSerialize(v))
