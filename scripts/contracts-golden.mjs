// Proves the browser generator (docs/.vitepress/theme/widgets/lib/contractgen.mjs) is the real one:
// it must reproduce, byte for byte, what `php artisan laneshift:contracts:generate` committed for the demo contracts.
// Run: node scripts/contracts-golden.mjs   (no dependencies)
import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { go, openApiJson, readModel, rust } from '../docs/.vitepress/theme/widgets/lib/contractgen.mjs'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const read = (p) => readFileSync(join(root, p), 'utf8')
const dir = 'demo/app/Contracts/Billing'
// Handlers.php / Store.php hold no contract types; the parser skips classes it has no use for.
const src = readdirSync(join(root, dir)).filter((f) => f.endsWith('.php')).sort().map((f) => read(`${dir}/${f}`).replace(/^<\?php/, '')).join('\n')
const model = readModel(src)

const goStub = read('stubs/contracts/go-prelude.go')
const checks = {
  'demo/contracts/openapi.json': openApiJson(model),
  'demo/lanes/rust/src/contracts.rs': rust(model, { prelude: read('stubs/contracts/rust-prelude.rs') }),
  'demo/lanes/go/contracts/contracts.go': go(model, { prelude: goStub.split('//--prelude--\n')[1] }),
}
let bad = 0
for (const [file, got] of Object.entries(checks)) {
  const want = read(file)
  if (got === want) { console.log('ok  ', file); continue }
  bad++
  const a = got.split('\n'), b = want.split('\n'); let i = 0
  while (i < a.length && a[i] === b[i]) i++
  console.log('FAIL', file, `first difference at line ${i + 1}\n  js : ${a[i]}\n  php: ${b[i]}`)
}
process.exit(bad ? 1 : 0)
