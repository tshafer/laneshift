/** The `request` capability (ARCHITECTURE.md §13): what this lane echoes on its response. */
import { randomBytes, randomUUID } from 'node:crypto'

export function requestHeaders(headers) {
  const inbound = headers['x-laneshift-request-id']
  const id = /^[A-Za-z0-9._:-]{1,128}$/.test(inbound ?? '') ? inbound : randomUUID()
  const m = /^([0-9a-f]{2})-([0-9a-f]{32})-([0-9a-f]{16})-([0-9a-f]{2})(-.*)?$/.exec(
    headers.traceparent ?? ''
  )
  const valid =
    m && m[1] !== 'ff' && (m[1] !== '00' || !m[5]) && /[^0]/.test(m[2]) && /[^0]/.test(m[3])
  const [trace, flags] = valid ? [m[2], m[4]] : [randomBytes(16).toString('hex'), '01']
  return {
    'x-laneshift-request-id': id,
    'traceparent': `00-${trace}-${randomBytes(8).toString('hex')}-${flags}`,
  }
}
