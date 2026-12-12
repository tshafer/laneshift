// Real WebSocket handshake + framing (RFC 6455) and the proxy's tunnel() decision order (proxy/stream.go).
import { b64, sha1, unb64, utf8 } from './hash.ts'
export const WS_GUID = '258EAFA5-E914-47DA-95CA-C5AB0DC85B11'
export const wsAccept = async (key: string) => b64(await sha1(key + WS_GUID))
export const wsKey = () => b64(globalThis.crypto.getRandomValues(new Uint8Array(16)))

/** One FIN frame. Clients MUST mask (mask != null); servers must not. */
export function encodeFrame(opcode: number, payload: Uint8Array, mask: Uint8Array | null): Uint8Array {
  const n = payload.length
  const head: number[] = [0x80 | opcode]
  const mbit = mask ? 0x80 : 0
  if (n < 126) head.push(mbit | n)
  else if (n < 65536) head.push(mbit | 126, n >> 8, n & 255)
  else { head.push(mbit | 127, 0, 0, 0, 0, (n >>> 24) & 255, (n >>> 16) & 255, (n >>> 8) & 255, n & 255) }
  const body = mask ? payload.map((b, i) => b ^ mask[i % 4]) : payload
  return new Uint8Array([...head, ...(mask ?? []), ...body])
}
export function describeFrame(f: Uint8Array) {
  const op = f[0] & 15, masked = !!(f[1] & 0x80)
  let n = f[1] & 127, o = 2
  if (n === 126) { n = (f[2] << 8) | f[3]; o = 4 } else if (n === 127) { n = (f[6] << 24) | (f[7] << 16) | (f[8] << 8) | f[9]; o = 10 }
  const mask = masked ? f.slice(o, o + 4) : null; if (masked) o += 4
  const raw = f.slice(o, o + n), payload = mask ? raw.map((b, i) => b ^ mask[i % 4]) : raw
  return { fin: !!(f[0] & 0x80), opcode: op, masked, length: n, mask, payload }
}
export const OPCODES: Record<number, string> = { 0: 'continuation', 1: 'text', 2: 'binary', 8: 'close', 9: 'ping', 10: 'pong' }

export interface UpgradeReq { upgrade: string[]; connectionHasUpgrade: boolean; bodyBytes: number }
export type LaneAnswer = 'ok' | 'wrong-protocol' | 'refuse-401' | 'slow' | 'down'
export interface Step { id: string; label: string; detail: string; ok: boolean; stop?: boolean }
/** Mirrors Proxy.tunnel() decision order. Returns the steps taken and the client-visible status. */
export function tunnelDecision(r: UpgradeReq, lane: LaneAnswer): { status: number; steps: Step[]; established: boolean } {
  const steps: Step[] = []
  const isUp = r.upgrade.length > 0 && r.connectionHasUpgrade
  if (!isUp) return { status: 200, established: false, steps: [{ id: 'detect', label: 'not an upgrade', detail: 'no Upgrade header with Connection: upgrade → handled as a normal HTTP request', ok: true, stop: true }] }
  steps.push({ id: 'detect', label: 'upgrade request', detail: 'Upgrade + Connection: upgrade → tunnel()', ok: true })
  if (r.upgrade.length !== 1 || r.upgrade[0].trim().toLowerCase() !== 'websocket') { steps.push({ id: 'proto', label: 'only websocket', detail: `Upgrade: ${r.upgrade.join(', ')} → 400 "laneshift: unsupported Upgrade protocol"`, ok: false, stop: true }); return { status: 400, steps, established: false } }
  steps.push({ id: 'proto', label: 'Upgrade: websocket', detail: 'exactly one Upgrade header, value websocket', ok: true })
  if (r.bodyBytes > 0) { steps.push({ id: 'body', label: 'no body allowed', detail: 'handshake has a body → 400 "upgrade request must not have a body"', ok: false, stop: true }); return { status: 400, steps, established: false } }
  steps.push({ id: 'body', label: 'no body', detail: 'Content-Length 0, no Transfer-Encoding', ok: true })
  steps.push({ id: 'replay', label: 'replay to lane', detail: 'hop-by-hop headers stripped, Connection: Upgrade + Upgrade: websocket re-stated, X-Laneshift-* + X-Forwarded-* added', ok: true })
  if (lane === 'down') { steps.push({ id: 'dial', label: 'dial lane (5s)', detail: 'connection refused → 502 "laneshift: lane unavailable"', ok: false, stop: true }); return { status: 502, steps, established: false } }
  if (lane === 'slow') { steps.push({ id: 'hs', label: 'handshake timeout (10s)', detail: 'lane did not answer in time → 504 "lane did not complete the upgrade"', ok: false, stop: true }); return { status: 504, steps, established: false } }
  if (lane === 'refuse-401') { steps.push({ id: 'answer', label: 'lane answered 401', detail: 'not 101 → relayed to the client as a normal response (headers + body)', ok: false, stop: true }); return { status: 401, steps, established: false } }
  if (lane === 'wrong-protocol') { steps.push({ id: 'answer', label: '101 without websocket', detail: 'lane 101 lacks Upgrade: websocket → 502 "unexpected protocol"', ok: false, stop: true }); return { status: 502, steps, established: false } }
  steps.push({ id: 'answer', label: '101 Switching Protocols', detail: 'Upgrade: websocket + Connection: Upgrade verified', ok: true })
  steps.push({ id: 'hijack', label: 'hijack + pipe', detail: 'client conn hijacked, 101 written, bytes piped both ways (never parsed; ping/pong/close pass as-is), idle timeout 5m', ok: true })
  return { status: 101, steps, established: true }
}
export { unb64, utf8 }
