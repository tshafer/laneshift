// §21 canary: bucket = crc32(sticky key) % 100 < percent; sliding-window rollback.
import { crc32 } from './hash.ts'
export const canaryBucket = (key: string) => crc32(key) % 100
export const isCanary = (key: string, percent: number) => canaryBucket(key) < percent
export interface Rollback { max_error_rate: number; min_requests: number; window_seconds: number }
export class Window {
  ev: { t: number; err: boolean }[] = []
  add(t: number, err: boolean, w: number) { this.ev.push({ t, err }); this.trim(t, w) }
  trim(t: number, w: number) { const c = t - w * 1000; while (this.ev.length && this.ev[0].t < c) this.ev.shift() }
  get n() { return this.ev.length } get errors() { return this.ev.filter((e) => e.err).length }
  get rate() { return this.n ? this.errors / this.n : 0 }
  breached(r: Rollback) { return this.n >= r.min_requests && this.rate > r.max_error_rate }
  clear() { this.ev = [] }
}
