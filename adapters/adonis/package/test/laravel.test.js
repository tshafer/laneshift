import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { createLaravel, serialize, unserialize, UndecodableSession } from '../laravel.js'

const f = JSON.parse(readFileSync(new URL('../../testdata/laravel-fixtures.json', import.meta.url)))
const plain = (v) => JSON.parse(JSON.stringify(v))

const redis = (entries) => ({
  store: new Map(Object.entries(entries)),
  async getBuffer(key) {
    return this.store.has(key) ? Buffer.from(this.store.get(key)) : null
  },
  async set(key, value) {
    this.store.set(key, value)
  },
  async del(key) {
    this.store.delete(key)
  },
})
const app = (options) =>
  createLaravel({ appKey: f.keys.current, previousKeys: [f.keys.old], prefix: '', ...options })
const header = (name) => `laravel_session=${f.cookies[name]}`

test('reads real Laravel sessions from redis and database, php and json', async () => {
  for (const [serialization, stored] of Object.entries(f.stored)) {
    for (const lane of [
      app({ redis: redis({ [f.sessionId]: stored.redis }) }),
      app({ readRow: async () => ({ ...stored.row, last_activity: Date.now() / 1000 }) }),
    ]) {
      for (const cookie of ['cbc', 'gcm', 'oldKey']) {
        const session = await lane.session(header(cookie))
        assert.equal(session.userId, '42', `${serialization} ${cookie}`)
        assert.equal(session.csrfToken, f.token)
        assert.equal(session.data.name, 'Zoë 🚀')
        assert.deepEqual(plain(session.data.nested), f.data.nested)
        assert.equal(session.data.object.public, 'yes')
      }
    }
  }
})

test('guests: forged, foreign, expired or missing', async () => {
  const lane = app({ redis: redis({ [f.sessionId]: f.stored.php.redis }) })
  const tampered = f.cookies.cbc.slice(0, 40) + 'AAAA' + f.cookies.cbc.slice(44)
  for (const cookie of [
    '',
    `laravel_session=${tampered}`,
    header('unknownKey'),
    header('otherName'),
  ]) {
    assert.equal(await lane.session(cookie), null, cookie.slice(0, 40))
  }
  assert.equal(await app({ redis: redis({}) }).session(header('cbc')), null)
  const old = app({ readRow: async () => ({ ...f.stored.php.row, last_activity: 1 }) })
  assert.equal(await old.session(header('cbc')), null)
})

test('never guesses: a stored session it cannot read is an error', async () => {
  for (const value of ['garbage', 's:5:"abcde";', 'i:1;', 's:999:"x";']) {
    const lane = app({ redis: redis({ [f.sessionId]: value }) })
    await assert.rejects(lane.session(header('cbc')), UndecodableSession, value)
  }
})

test('the redis prefix is never guessed', () => {
  assert.throws(() => createLaravel({ appKey: f.keys.current, redis: redis({}) }), /cache prefix/)
})

test('CSRF like VerifyCsrfToken', async () => {
  const lane = app({ redis: redis({ [f.sessionId]: f.stored.php.redis }) })
  const session = await lane.session(header('cbc'))
  const check = (headers, body, current = session) =>
    lane.verifyCsrf({ method: 'POST', headers, body }, current)
  assert.ok(check({ 'x-csrf-token': f.token }))
  assert.ok(check({}, { _token: f.token }))
  assert.ok(check({ 'x-xsrf-token': f.cookies.xsrf }))
  assert.ok(!check({}))
  assert.ok(!check({ 'x-csrf-token': f.token.replace('t', 'u') }))
  assert.ok(!check({ 'x-xsrf-token': f.cookies.cbc }))
  assert.ok(!check({ 'x-csrf-token': f.token }, {}, null))
  assert.ok(lane.verifyCsrf({ method: 'GET', headers: {} }, null))
})

test('cache values round-trip like Laravel’s redis store', async () => {
  const client = redis({})
  const { cache } = app({ redis: client, prefix: 'p:' })
  for (const [name, { value, raw }] of Object.entries(f.cache)) {
    client.store.set(`p:${name}`, raw)
    assert.deepEqual(plain(await cache.get(name)), value, name)
    await cache.put(name, value, 60)
    assert.deepEqual(plain(unserialize(serialize(value))), value, name)
    if (name !== 'map') assert.equal(client.store.get(`p:${name}`), raw, name)
  }
  await cache.forget('int')
  assert.equal(await cache.get('int'), null)
})
