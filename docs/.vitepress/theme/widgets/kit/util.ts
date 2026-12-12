// Shared helpers for the widgets. Real crypto (WebCrypto) where the lanes use it; hand-rolled md5/crc32 (WebCrypto has neither).
const te = new TextEncoder(), td = new TextDecoder()
export const utf8 = (s: string) => te.encode(s)
export const unutf8 = (b: Uint8Array) => td.decode(b)
export const hex = (b: ArrayBuffer | Uint8Array) => [...new Uint8Array(b as ArrayBuffer)].map((x) => x.toString(16).padStart(2, '0')).join('')
export const unhex = (h: string) => new Uint8Array((h.match(/../g) || []).map((x) => parseInt(x, 16)))
export const b64 = (b: ArrayBuffer | Uint8Array) => { let s = ''; new Uint8Array(b as ArrayBuffer).forEach((x) => (s += String.fromCharCode(x))); return btoa(s) }
export const unb64 = (s: string) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0))
export const rand = (n: number) => crypto.getRandomValues(new Uint8Array(n))
export const randHex = (n: number) => hex(rand(n))
export const randStr = (n: number, al = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789') => [...rand(n)].map((x) => al[x % al.length]).join('')
export const uuid = () => crypto.randomUUID()
const bs = (x: string | Uint8Array): BufferSource => (typeof x === 'string' ? utf8(x) : x) as BufferSource
export const sha256 = async (x: string | Uint8Array) => new Uint8Array(await crypto.subtle.digest('SHA-256', bs(x)))
export const sha1 = async (x: string | Uint8Array) => new Uint8Array(await crypto.subtle.digest('SHA-1', bs(x)))
export const sha256hex = async (x: string | Uint8Array) => hex(await sha256(x))
export const sha1hex = async (x: string | Uint8Array) => hex(await sha1(x))
export async function hmacSha256(key: string | Uint8Array, data: string | Uint8Array) {
  const k = await crypto.subtle.importKey('raw', bs(key), { name: 'HMAC', hash: 'SHA-256' }, false, ['sign'])
  return new Uint8Array(await crypto.subtle.sign('HMAC', k, bs(data)))
}
export const hmacHex = async (key: string | Uint8Array, data: string | Uint8Array) => hex(await hmacSha256(key, data))
export async function aes(mode: 'AES-CBC' | 'AES-GCM', key: Uint8Array, iv: Uint8Array, data: Uint8Array, dir: 'enc' | 'dec') {
  const k = await crypto.subtle.importKey('raw', key as BufferSource, mode, false, [dir === 'enc' ? 'encrypt' : 'decrypt'])
  const p = { name: mode, iv: iv as BufferSource }
  return new Uint8Array(await (dir === 'enc' ? crypto.subtle.encrypt(p, k, data as BufferSource) : crypto.subtle.decrypt(p, k, data as BufferSource)))
}
/** constant-ish time compare (hash_equals) */
export const hashEquals = (a: string, b: string) => { if (a.length !== b.length) return false; let d = 0; for (let i = 0; i < a.length; i++) d |= a.charCodeAt(i) ^ b.charCodeAt(i); return d === 0 }

// crc32 (zlib / PHP crc32(), unsigned)
let T: Uint32Array | undefined
export function crc32(s: string | Uint8Array): number {
  if (!T) { T = new Uint32Array(256); for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; T[n] = c >>> 0 } }
  const b = typeof s === 'string' ? utf8(s) : s
  let c = 0xffffffff
  for (let i = 0; i < b.length; i++) c = T[(c ^ b[i]) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}

// md5 (RFC 1321), returns lowercase hex
export function md5(s: string | Uint8Array): string {
  const m = typeof s === 'string' ? utf8(s) : s
  const K = Array.from({ length: 64 }, (_, i) => Math.floor(Math.abs(Math.sin(i + 1)) * 2 ** 32) >>> 0)
  const R = [7, 12, 17, 22, 5, 9, 14, 20, 4, 11, 16, 23, 6, 10, 15, 21]
  const n = ((m.length + 8) >> 6) + 1, w = new Uint32Array(n * 16)
  for (let i = 0; i < m.length; i++) w[i >> 2] |= m[i] << ((i % 4) * 8)
  w[m.length >> 2] |= 0x80 << ((m.length % 4) * 8)
  w[n * 16 - 2] = (m.length * 8) >>> 0; w[n * 16 - 1] = Math.floor((m.length * 8) / 2 ** 32)
  let a0 = 0x67452301, b0 = 0xefcdab89, c0 = 0x98badcfe, d0 = 0x10325476
  for (let o = 0; o < w.length; o += 16) {
    let A = a0, B = b0, C = c0, D = d0
    for (let i = 0; i < 64; i++) {
      let F: number, g: number
      if (i < 16) { F = (B & C) | (~B & D); g = i } else if (i < 32) { F = (D & B) | (~D & C); g = (5 * i + 1) % 16 } else if (i < 48) { F = B ^ C ^ D; g = (3 * i + 5) % 16 } else { F = C ^ (B | ~D); g = (7 * i) % 16 }
      F = (F + A + K[i] + w[o + g]) | 0
      A = D; D = C; C = B
      const r = R[(i >> 4) * 4 + (i % 4)]
      B = (B + ((F << r) | (F >>> (32 - r)))) | 0
    }
    a0 = (a0 + A) | 0; b0 = (b0 + B) | 0; c0 = (c0 + C) | 0; d0 = (d0 + D) | 0
  }
  return [a0, b0, c0, d0].map((v) => hex(new Uint8Array(new Uint32Array([v]).buffer))).join('')
}

/** the proxy's glob: `*` = any chars incl. `/`, all else literal (proxy/config.go globToRegexp, Laneshift\RouteMap) */
export const globRe = (g: string) => new RegExp('^' + g.split('*').map((p) => p.replace(/[.+?^${}()|[\]\\]/g, '\\$&')).join('.*') + '$')

export async function copy(text: string) { try { await navigator.clipboard.writeText(text); return true } catch { return false } }
export const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))
export const reducedMotion = () => typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches
export const pretty = (v: unknown) => JSON.stringify(v, null, 2)
