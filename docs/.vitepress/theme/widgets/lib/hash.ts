// Real primitives for the widgets. crc32 + md5 are hand-rolled (WebCrypto has no md5/crc32); sha/hmac/aes use WebCrypto.
const enc = new TextEncoder()
export const utf8 = (s: string) => enc.encode(s)
export const fromUtf8 = (b: Uint8Array) => new TextDecoder().decode(b)
export const hex = (b: ArrayBuffer | Uint8Array) => Array.from(b instanceof Uint8Array ? b : new Uint8Array(b), (x) => x.toString(16).padStart(2, '0')).join('')
export const unhex = (h: string) => new Uint8Array((h.match(/../g) || []).map((x) => parseInt(x, 16)))
export function b64(b: Uint8Array): string { let s = ''; b.forEach((x) => (s += String.fromCharCode(x))); return btoa(s) }
export function unb64(s: string): Uint8Array { const bin = atob(s); const o = new Uint8Array(bin.length); for (let i = 0; i < bin.length; i++) o[i] = bin.charCodeAt(i); return o }
export const b64url = (b: Uint8Array) => b64(b).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
const asBytes = (x: string | Uint8Array) => (typeof x === 'string' ? utf8(x) : x)
const sub = () => globalThis.crypto.subtle

// PHP crc32() (unsigned, IEEE)
let T: Uint32Array | undefined
export function crc32(input: string | Uint8Array): number {
  if (!T) { T = new Uint32Array(256); for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; T[n] = c >>> 0 } }
  let c = 0xffffffff; for (const x of asBytes(input)) c = T[(c ^ x) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}

export async function sha256(d: string | Uint8Array) { return new Uint8Array(await sub().digest('SHA-256', asBytes(d))) }
export async function sha1(d: string | Uint8Array) { return new Uint8Array(await sub().digest('SHA-1', asBytes(d))) }
export const sha256Hex = async (d: string | Uint8Array) => hex(await sha256(d))
export const sha1Hex = async (d: string | Uint8Array) => hex(await sha1(d))
export async function hmac(algo: 'SHA-256' | 'SHA-1', key: string | Uint8Array, data: string | Uint8Array) {
  const k = await sub().importKey('raw', asBytes(key), { name: 'HMAC', hash: algo }, false, ['sign'])
  return new Uint8Array(await sub().sign('HMAC', k, asBytes(data)))
}
export const hmacSha256 = (key: string | Uint8Array, data: string | Uint8Array) => hmac('SHA-256', key, data)
export const hmacSha256Hex = async (key: string | Uint8Array, data: string | Uint8Array) => hex(await hmacSha256(key, data))
export const hmacSha1Hex = async (key: string | Uint8Array, data: string | Uint8Array) => hex(await hmac('SHA-1', key, data))
export function timingSafeEqual(a: string, b: string) { if (a.length !== b.length) return false; let r = 0; for (let i = 0; i < a.length; i++) r |= a.charCodeAt(i) ^ b.charCodeAt(i); return r === 0 }

// md5 (RFC 1321), synchronous
export function md5(input: string | Uint8Array): string {
  const m = asBytes(input)
  const K = new Uint32Array(64).map((_, i) => Math.floor(Math.abs(Math.sin(i + 1)) * 2 ** 32))
  const S = [7, 12, 17, 22, 5, 9, 14, 20, 4, 11, 16, 23, 6, 10, 15, 21]
  const len = m.length, padded = new Uint8Array(((len + 8) >> 6 << 6) + 64)
  padded.set(m); padded[len] = 0x80
  const dv = new DataView(padded.buffer)
  dv.setUint32(padded.length - 8, (len * 8) >>> 0, true); dv.setUint32(padded.length - 4, Math.floor(len / 2 ** 29), true)
  let a0 = 0x67452301, b0 = 0xefcdab89, c0 = 0x98badcfe, d0 = 0x10325476
  for (let o = 0; o < padded.length; o += 64) {
    const M = Array.from({ length: 16 }, (_, i) => dv.getUint32(o + i * 4, true))
    let A = a0, B = b0, C = c0, D = d0
    for (let i = 0; i < 64; i++) {
      let F: number, g: number
      if (i < 16) { F = (B & C) | (~B & D); g = i } else if (i < 32) { F = (D & B) | (~D & C); g = (5 * i + 1) % 16 } else if (i < 48) { F = B ^ C ^ D; g = (3 * i + 5) % 16 } else { F = C ^ (B | ~D); g = (7 * i) % 16 }
      F = (F + A + K[i] + M[g]) >>> 0
      A = D; D = C; C = B
      const s = S[(i >> 4) * 4 + (i % 4)]
      B = (B + ((F << s) | (F >>> (32 - s)))) >>> 0
    }
    a0 = (a0 + A) >>> 0; b0 = (b0 + B) >>> 0; c0 = (c0 + C) >>> 0; d0 = (d0 + D) >>> 0
  }
  const out = new Uint8Array(16), ov = new DataView(out.buffer)
  ;[a0, b0, c0, d0].forEach((v, i) => ov.setUint32(i * 4, v, true))
  return hex(out)
}
