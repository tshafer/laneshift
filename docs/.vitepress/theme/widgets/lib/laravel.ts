// Laravel's own formulas, in the browser. Each function mirrors the PHP/Rust/Go implementation named in ARCHITECTURE.md.
import { b64, fromUtf8, hex, hmacSha1Hex, hmacSha256, hmacSha256Hex, md5, sha256, sha256Hex, timingSafeEqual, unb64, utf8 } from './hash.ts'

const subtle = () => globalThis.crypto.subtle
const rand = (n: number) => globalThis.crypto.getRandomValues(new Uint8Array(n))

/* ------------------------------------------------------------------ PHP serialize (just enough for Crypt) */
export function phpSerialize(v: unknown): string {
  if (v === null || v === undefined) return 'N;'
  if (typeof v === 'boolean') return `b:${v ? 1 : 0};`
  if (typeof v === 'number') return Number.isInteger(v) ? `i:${v};` : `d:${v};`
  if (typeof v === 'string') return `s:${utf8(v).length}:"${v}";`
  if (Array.isArray(v)) return `a:${v.length}:{${v.map((x, i) => phpSerialize(i) + phpSerialize(x)).join('')}}`
  const e = Object.entries(v as object)
  return `a:${e.length}:{${e.map(([k, x]) => phpSerialize(/^(0|[1-9]\d*)$/.test(k) ? Number(k) : k) + phpSerialize(x)).join('')}}`
}
export function phpUnserialize(s: string): unknown {
  let i = 0
  const bytes = utf8(s)
  const readUntil = (c: string) => { const j = s.indexOf(c, i); const r = s.slice(i, j); i = j + 1; return r }
  function val(): unknown {
    const t = s[i]; i += 2
    if (t === 'N') return null
    if (t === 'b') return readUntil(';') === '1'
    if (t === 'i') return Number(readUntil(';'))
    if (t === 'd') return Number(readUntil(';'))
    if (t === 's') { const n = Number(readUntil(':')); i += 1; let out = ''; let used = 0; while (used < n) { const ch = String.fromCodePoint(s.codePointAt(i)!); used += utf8(ch).length; out += ch; i += ch.length } i += 2; return out }
    if (t === 'a') { const n = Number(readUntil(':')); i += 1; const o: Record<string, unknown> = {}; for (let k = 0; k < n; k++) { const key = String(val()); o[key] = val() } i += 1; const keys = Object.keys(o); return keys.every((k, j) => k === String(j)) ? keys.map((k) => o[k]) : o }
    throw new Error('unsupported serialized type ' + t)
  }
  void bytes
  return val()
}

/* ------------------------------------------------------------------ Illuminate\Encryption\Encrypter */
export type Cipher = 'AES-256-CBC' | 'AES-128-CBC' | 'AES-256-GCM' | 'AES-128-GCM'
export const keyBytes = (key: string) => unb64(key.replace(/^base64:/, ''))
export const randomAppKey = (cipher: Cipher = 'AES-256-CBC') => 'base64:' + b64(rand(cipher.includes('256') ? 32 : 16))
export interface Payload { iv: string; value: string; mac: string; tag: string }

export async function encrypt(plain: string, key: string, cipher: Cipher = 'AES-256-CBC', serialize = true, iv?: Uint8Array) {
  const kb = keyBytes(key)
  const data = utf8(serialize ? phpSerialize(plain) : plain)
  const gcm = cipher.endsWith('GCM')
  const ivb = iv ?? rand(gcm ? 12 : 16)
  const k = await subtle().importKey('raw', kb, gcm ? 'AES-GCM' : 'AES-CBC', false, ['encrypt'])
  const out = new Uint8Array(await subtle().encrypt(gcm ? { name: 'AES-GCM', iv: ivb, tagLength: 128 } : { name: 'AES-CBC', iv: ivb }, k, data))
  const ct = gcm ? out.slice(0, out.length - 16) : out
  const tag = gcm ? b64(out.slice(out.length - 16)) : ''
  const ivS = b64(ivb), value = b64(ct)
  const mac = gcm ? '' : await hmacSha256Hex(kb, ivS + value)
  const payload: Payload = { iv: ivS, value, mac, tag }
  const json = JSON.stringify(payload)
  return { payload, json, token: b64(utf8(json)), plaintext: fromUtf8(data) }
}

export type DecryptResult = { ok: true; payload: Payload; plaintext: string; value: unknown; macOk: boolean } | { ok: false; error: string; payload?: Payload }
export async function decrypt(token: string, keys: string | string[], cipher: Cipher = 'AES-256-CBC', unserialize = true): Promise<DecryptResult> {
  let payload: Payload
  try { payload = JSON.parse(fromUtf8(unb64(token.trim()))) } catch { return { ok: false, error: 'The payload is invalid.' } }
  if (!payload || typeof payload.iv !== 'string' || typeof payload.value !== 'string' || typeof payload.mac !== 'string' || (cipher.endsWith('GCM') && typeof payload.tag !== 'string')) return { ok: false, error: 'The payload is invalid.' }
  const gcm = cipher.endsWith('GCM')
  let ivb: Uint8Array
  try { ivb = unb64(payload.iv) } catch { return { ok: false, error: 'The payload is invalid.' } }
  if (ivb.length !== (gcm ? 12 : 16)) return { ok: false, error: 'The payload is invalid.' }
  for (const key of Array.isArray(keys) ? keys : [keys]) {
    const kb = keyBytes(key)
    let macOk = true
    if (!gcm) {
      macOk = timingSafeEqual(await hmacSha256Hex(kb, payload.iv + payload.value), payload.mac)
      if (!macOk) continue
    }
    try {
      const ct = unb64(payload.value)
      const k = await subtle().importKey('raw', kb, gcm ? 'AES-GCM' : 'AES-CBC', false, ['decrypt'])
      const input = gcm ? new Uint8Array([...ct, ...unb64(payload.tag)]) : ct
      const out = new Uint8Array(await subtle().decrypt(gcm ? { name: 'AES-GCM', iv: ivb, tagLength: 128 } : { name: 'AES-CBC', iv: ivb }, k, input))
      const plaintext = fromUtf8(out)
      let value: unknown = plaintext
      if (unserialize) { try { value = phpUnserialize(plaintext) } catch { /* keep raw */ } }
      return { ok: true, payload, plaintext, value, macOk }
    } catch { if (gcm) continue; return { ok: false, error: 'Could not decrypt the data.', payload } }
  }
  return { ok: false, error: !gcm ? 'The MAC is invalid.' : 'Could not decrypt the data.', payload }
}

/** CookieValuePrefix::create (Laravel 11/12): hmac_sha1(name . 'v2', key) . '|' */
export const cookieValuePrefix = async (name: string, key: string) => (await hmacSha1Hex(keyBytes(key), name + 'v2')) + '|'

/* ------------------------------------------------------------------ Signed URLs (UrlGenerator::signedRoute / hasValidSignature) */
export async function signUrl(url: string, appKey: string, expiresAt?: number): Promise<{ signed: string; toSign: string; signature: string }> {
  const u = new URL(url)
  if (expiresAt !== undefined) u.searchParams.set('expires', String(expiresAt))
  const toSign = u.toString()
  const signature = await hmacSha256Hex(keyBytes(appKey), toSign)
  return { toSign, signature, signed: toSign + (u.search ? '&' : '?') + 'signature=' + signature }
}
export interface VerifyStep { name: string; ok: boolean; detail: string }
export interface VerifyResult { valid: boolean; error?: 'Invalid' | 'Expired'; original: string; expected: string; given: string; steps: VerifyStep[] }
/** Mirrors hasCorrectSignature + signatureHasNotExpired: the signed string is the url with the raw query minus `signature=` (and ignored keys), original order kept. */
export async function verifyUrl(requestUrl: string, keys: string[], now = Math.floor(Date.now() / 1000), ignore: string[] = []): Promise<VerifyResult> {
  const qi = requestUrl.indexOf('?')
  const base = qi < 0 ? requestUrl : requestUrl.slice(0, qi)
  const qs = qi < 0 ? '' : requestUrl.slice(qi + 1)
  const parts = qs.split('&').filter((p) => p !== '')
  const kept = parts.filter((p) => !ignore.includes(p.split('=')[0]) && !p.startsWith('signature='))
  const original = kept.length ? base + '?' + kept.join('&') : base
  const given = (parts.find((p) => p.startsWith('signature=')) || '').slice('signature='.length)
  let expected = '', matched = false
  for (const k of keys) { const e = await hmacSha256Hex(keyBytes(k), original); expected ||= e; if (given && timingSafeEqual(e, given)) { matched = true; expected = e; break } }
  const exp = parts.find((p) => p.startsWith('expires='))
  const expires = exp ? Number(exp.slice(8)) : undefined
  const fresh = !(expires !== undefined && now > expires)
  const steps: VerifyStep[] = [
    { name: 'strip signature', ok: !!given, detail: given ? 'removed signature= from the query, order of the other keys kept' : 'no signature= in the query' },
    { name: 'hmac_sha256', ok: matched, detail: matched ? 'matches ' + (keys.length > 1 ? 'one of the keys' : 'APP_KEY') : 'does not match any key' },
    { name: 'expires', ok: matched && fresh, detail: !matched ? 'not trusted: the signature failed first' : expires === undefined ? 'no expires param (permanent link)' : fresh ? `valid for ${expires - now}s more` : `expired ${now - expires}s ago` },
  ]
  const valid = matched && fresh
  return { valid, error: valid ? undefined : matched ? 'Expired' : 'Invalid', original, expected, given, steps }
}

/* ------------------------------------------------------------------ S3 SigV4 presign (GET, query auth) */
export interface PresignInput { method?: string; bucket: string; key: string; region: string; accessKey: string; secret: string; expires: number; date: Date; endpoint?: string; pathStyle?: boolean; sessionToken?: string }
const rfc3986 = (s: string) => encodeURIComponent(s).replace(/[!'()*]/g, (c) => '%' + c.charCodeAt(0).toString(16).toUpperCase())
export const encodePath = (p: string) => p.split('/').map(rfc3986).join('/')
export const amzDate = (d: Date) => d.toISOString().replace(/[-:]|\.\d{3}/g, '')
export async function presignS3(i: PresignInput) {
  const method = i.method || 'GET'
  const stamp = amzDate(i.date), day = stamp.slice(0, 8)
  const scope = `${day}/${i.region}/s3/aws4_request`
  let host: string, path: string, scheme = 'https'
  if (i.endpoint) { const e = new URL(i.endpoint); scheme = e.protocol.replace(':', ''); host = e.host; path = i.pathStyle ? `/${i.bucket}/${i.key}` : `/${i.key}`; if (!i.pathStyle) host = `${i.bucket}.${host}` }
  else if (i.pathStyle) { host = `s3.${i.region}.amazonaws.com`; path = `/${i.bucket}/${i.key}` }
  else { host = `${i.bucket}.s3.${i.region}.amazonaws.com`; path = '/' + i.key }
  const canonicalUri = encodePath(path)
  const q: [string, string][] = [['X-Amz-Algorithm', 'AWS4-HMAC-SHA256'], ['X-Amz-Credential', `${i.accessKey}/${scope}`], ['X-Amz-Date', stamp], ['X-Amz-Expires', String(i.expires)], ['X-Amz-SignedHeaders', 'host']]
  if (i.sessionToken) q.push(['X-Amz-Security-Token', i.sessionToken])
  const canonicalQuery = q.map(([k, v]) => [rfc3986(k), rfc3986(v)] as const).sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0)).map(([k, v]) => `${k}=${v}`).join('&')
  const canonicalRequest = [method, canonicalUri, canonicalQuery, `host:${host}\n`, 'host', 'UNSIGNED-PAYLOAD'].join('\n')
  const crHash = await sha256Hex(canonicalRequest)
  const stringToSign = ['AWS4-HMAC-SHA256', stamp, scope, crHash].join('\n')
  const kDate = await hmacSha256(utf8('AWS4' + i.secret), day)
  const kRegion = await hmacSha256(kDate, i.region)
  const kService = await hmacSha256(kRegion, 's3')
  const kSigning = await hmacSha256(kService, 'aws4_request')
  const signature = hex(await hmacSha256(kSigning, stringToSign))
  return { host, canonicalUri, canonicalQuery, canonicalRequest, crHash, stringToSign, scope, kDate: hex(kDate), kRegion: hex(kRegion), kService: hex(kService), kSigning: hex(kSigning), signature, url: `${scheme}://${host}${canonicalUri}?${canonicalQuery}&X-Amz-Signature=${signature}` }
}

/* ------------------------------------------------------------------ Pusher / Reverb (Laravel PusherBroadcaster) */
export async function pusherEvent(o: { appId: string; key: string; secret: string; body: string; timestamp: number }) {
  const body_md5 = md5(o.body)
  const params: [string, string][] = [['auth_key', o.key], ['auth_timestamp', String(o.timestamp)], ['auth_version', '1.0'], ['body_md5', body_md5]]
  const path = `/apps/${o.appId}/events`
  const query = params.map(([k, v]) => `${k}=${v}`).join('&')
  const stringToSign = `POST\n${path}\n${query}`
  const auth_signature = await hmacSha256Hex(utf8(o.secret), stringToSign)
  return { body_md5, path, query, stringToSign, auth_signature, url: `${path}?${query}&auth_signature=${auth_signature}` }
}
export type ChannelKind = 'public' | 'private' | 'presence' | 'private-encrypted'
export const channelKind = (c: string): ChannelKind => (c.startsWith('private-encrypted-') ? 'private-encrypted' : c.startsWith('presence-') ? 'presence' : c.startsWith('private-') ? 'private' : 'public')
/** Laravel strips the prefix before matching routes/channels.php patterns like `orders.{id}`. */
export const channelBare = (c: string) => c.replace(/^(private-encrypted-|private-|presence-)/, '')
export function channelPatternMatch(pattern: string, channel: string): string[] | null {
  const re = new RegExp('^' + pattern.replace(/[.+?^$()|[\]\\]/g, '\\$&').replace(/\{(.*?)\}/g, '([^\\.]+)') + '$')
  const m = re.exec(channelBare(channel)); return m ? m.slice(1) : null
}
export async function pusherAuth(o: { key: string; secret: string; socketId: string; channel: string; user?: { id: string | number; info?: unknown } }) {
  const kind = channelKind(o.channel)
  if (kind === 'public') return { kind, error: 'Public channels need no authorization: clients subscribe without calling /broadcasting/auth.' } as const
  let toSign = `${o.socketId}:${o.channel}`, channelData: string | undefined
  if (kind === 'presence') {
    if (!o.user) return { kind, error: 'Presence channels need a user (id + info).' } as const
    channelData = JSON.stringify({ user_id: o.user.id, user_info: o.user.info ?? {} })
    toSign += ':' + channelData
  }
  const sig = await hmacSha256Hex(utf8(o.secret), toSign)
  return { kind, toSign, signature: sig, auth: `${o.key}:${sig}`, channelData, body: channelData ? { auth: `${o.key}:${sig}`, channel_data: channelData } : { auth: `${o.key}:${sig}` } } as const
}
export { md5, sha256 }
