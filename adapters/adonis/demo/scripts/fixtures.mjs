// Regenerates ../testdata/fixtures.json with the real AdonisJS libraries, so the Go
// and Rust tests check against what AdonisJS produces, not against our reading of it.
//   node scripts/fixtures.mjs
import { writeFileSync } from 'node:fs'
import { Encryption } from '@boringnode/encryption'
import { aes256gcm } from '@boringnode/encryption/drivers/aes_256_gcm'
import { CookieClient } from '@adonisjs/core/http'
import { MessageBuilder } from '@adonisjs/core/helpers'
import { serialize } from 'cookie-es'
import Tokens from 'csrf'

const KEY = 'laneshift-fixture-key-new-0000000'
const OLD_KEY = 'laneshift-fixture-key-old-0000000'
const SID = '0b0f7c1e-8b6a-4a0e-9d1f-2f8f3c1c9a11'
const encryption = (...keys) => {
  const { driver } = aes256gcm({ id: 'gcm', keys })
  return new Encryption({ driver, keys })
}
const tokens = new Tokens()
const secret = tokens.secretSync()
const values = { 'auth_web': 7, 'csrf-secret': secret, 'name': 'Zoë </script>', 'nested': { a: [1] } }

/** The `name=value` pair a browser would send back */
const pair = (name, value) => serialize(name, value)

const set = (key) => {
  const enc = encryption(key)
  const client = new CookieClient(enc)
  return {
    idCookie: pair('adonis-session', client.sign('adonis-session', SID)),
    // The cookie store: a second cookie, named after the session id.
    dataCookie: pair(SID, client.encrypt(SID, values)),
    // The same session id signed as a different cookie must not be accepted.
    wrongPurposeCookie: pair('adonis-session', client.sign('other-cookie', SID)),
    encryptedStoreValue: enc.encrypt(values, undefined, SID),
    xsrfHeader: encodeURIComponent(client.encrypt('XSRF-TOKEN', tokens.create(secret))),
  }
}

const out = {
  key: KEY,
  oldKey: OLD_KEY,
  sessionId: SID,
  values,
  current: set(KEY),
  old: set(OLD_KEY),
  storeValue: new MessageBuilder().build(values, undefined, SID),
  expiredStoreValue: new MessageBuilder().build(values, -60_000, SID),
  wrongPurposeStoreValue: new MessageBuilder().build(values, undefined, 'other-session'),
  csrfToken: tokens.create(secret),
  wrongCsrfToken: tokens.create(tokens.secretSync()),
}
writeFileSync(new URL('../../testdata/fixtures.json', import.meta.url), JSON.stringify(out, null, 2) + '\n')
