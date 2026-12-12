import assert from 'node:assert/strict'
import { test } from 'node:test'
import { requestHeaders } from '../trace.js'

test('adopts or mints the request id and trace', () => {
  const trace = 'a'.repeat(32)
  const out = requestHeaders({
    'x-laneshift-request-id': 'req-1',
    'traceparent': `00-${trace}-00f067aa0ba902b7-00`,
  })
  assert.equal(out['x-laneshift-request-id'], 'req-1')
  assert.match(out.traceparent, new RegExp(`^00-${trace}-[0-9a-f]{16}-00$`))
  assert.ok(!out.traceparent.includes('00f067aa0ba902b7'))

  for (const bad of [`ff-${trace}-00f067aa0ba902b7-01`, `00-${'0'.repeat(32)}-00f067aa0ba902b7-01`]) {
    const minted = requestHeaders({ 'x-laneshift-request-id': 'a b', 'traceparent': bad })
    assert.match(minted['x-laneshift-request-id'], /^[0-9a-f-]{36}$/)
    assert.ok(!minted.traceparent.includes(trace) && !minted.traceparent.includes('0'.repeat(32)))
  }
})
