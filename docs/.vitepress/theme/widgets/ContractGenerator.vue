<script setup lang="ts">
// Feature 31. Runs the real generation rules in the browser: lib/contractgen.mjs is a line-for-line port of
// src/Contracts/{Reader,Rules,OpenApi,Differ}.php and Emit/{Rust,Go}.php, checked byte-for-byte against the committed
// demo output by scripts/contracts-golden.mjs. Only the runtime prelude of the Rust/Go files is left out here.
import { computed, ref } from 'vue'
// @ts-ignore plain ES module shared with the node golden test
import { diff, go, isBreaking, openApi, openApiJson, readModel, rust } from './lib/contractgen.mjs'

const DEFAULT = String.raw`#[Doc('Lifecycle of an invoice.')]
enum InvoiceStatus: string
{
    case Draft = 'draft';
    case Open = 'open';
    case Paid = 'paid';
    case Void = 'void';
}

final class LineItem
{
    public string $sku;
    public int $qty;
    #[Doc('Price of one unit in cents.')]
    public int $unit_cents;
}

#[Contract('billing.invoice.find', method: 'GET', path: '/api/billing/invoices/{id}', response: FindResponse::class,
    name: 'FindInvoice', sideEffects: 'none', shadowSafe: true, timeoutMs: 2000)]
#[MapError(ModelNotFoundException::class, 404, 'invoice.not_found', 'Invoice :id was not found.')]
#[Doc('Fetch one invoice with its lines.')]
final class FindRequest
{
    #[Field(rules: 'required|integer|min:1', example: 1)]
    public int $id;
}

final class FindResponse
{
    public int $id;
    public string $number;
    public InvoiceStatus $status;
    public int $total_cents;
    #[Doc('Free text, null when none.')]
    public ?string $note;
    #[Field(items: LineItem::class)]
    public array $lines;
}
`
const rep = (a: string, b: string) => (s: string) => s.replace(a, b)
const presets = [
  { id: 'pristine', label: 'unchanged', f: (s: string) => s },
  { id: 'remove', label: 'remove a response field', f: rep('    public string $number;\n', '') },
  { id: 'rename', label: 'rename a response field', f: rep('public int $total_cents;', 'public int $total;') },
  { id: 'type', label: 'change a type', f: rep('public int $total_cents;', 'public string $total_cents;') },
  { id: 'req', label: 'add a required request field', f: rep('    public int $id;\n', '    public int $id;\n    public string $tenant;\n') },
  { id: 'opt', label: 'add an optional field (safe)', f: rep('    public int $total_cents;\n', '    public int $total_cents;\n    public ?string $currency;\n') },
  { id: 'status', label: 'change the 404 to 410', f: rep("404, 'invoice.not_found'", "410, 'invoice.not_found'") },
]
const text = ref(DEFAULT), tab = ref('schema'), preset = ref('')

const PRELUDE_RS = '// ... runtime prelude omitted in this playground: input merge, coercion, validation, error shapes\n//     (stubs/contracts/rust-prelude.rs, embedded in the real file)'
const PRELUDE_GO = '// ... runtime prelude omitted in this playground: serve(), coercion, validation, error shapes\n//     (stubs/contracts/go-prelude.go, embedded in the real file)'

const base = readModel(DEFAULT)
const baseDoc = JSON.parse(openApiJson(base))
const gen = computed(() => {
  try {
    const m = readModel(text.value)
    const json = openApiJson(m)
    return { m, json, doc: JSON.parse(json), error: '' }
  } catch (e: any) {
    return { m: null, json: '', doc: null, error: String(e.message || e) }
  }
})
const findings = computed(() => (gen.value.doc ? diff(baseDoc, gen.value.doc) : []))
const report = computed(() => {
  if (!gen.value.doc) return ''
  const f = findings.value as { level: string; op: string; message: string }[]
  const lines = f.map((x) => `${x.level.toUpperCase().padEnd(8)} ${x.op}: ${x.message}`)
  const b = f.filter((x) => x.level === 'breaking').length
  return `$ php artisan laneshift:contracts:diff --git=main\n${lines.join('\n')}${lines.length ? '\n' : ''}${b ? `${b} breaking change(s)  (exit code 1)` : 'No breaking changes  (exit code 0)'}\n`
})
const breaking = computed(() => isBreaking(findings.value))
const tabs = computed(() => [
  { id: 'schema', label: 'OpenAPI 3.1 / JSON Schema', code: gen.value.json || '// fix the contract on the left' },
  { id: 'rust', label: 'Rust', lane: 'rust', code: gen.value.m ? rust(gen.value.m, { prelude: PRELUDE_RS }) : '// fix the contract on the left' },
  { id: 'go', label: 'Go', lane: 'go', code: gen.value.m ? go(gen.value.m, { prelude: PRELUDE_GO }) : '// fix the contract on the left' },
  { id: 'diff', label: breaking.value ? 'breaking changes !' : 'breaking changes', code: report.value || '// fix the contract on the left' },
])
const reset = () => { text.value = DEFAULT; tab.value = 'schema'; preset.value = '' }
const ann = computed(() => (gen.value.error ? 'contract has errors' : breaking.value ? 'breaking change detected' : 'generated'))
</script>

<template>
  <WidgetFrame generator="laneshift:contracts:generate" title="php artisan laneshift:contracts:generate" :announce="ann" @reset="reset">
    <Presets v-model="preset" :items="presets" label="edit" @pick="(p: any) => (text = presets.find((x) => x.id === p.id)!.f(DEFAULT))" />
    <div class="wg-two">
      <div>
        <label class="wg-label" for="cg-src">contract (PHP, attributes + typed classes)</label>
        <textarea id="cg-src" v-model="text" class="wg-text" rows="34" spellcheck="false" />
        <p v-if="gen.error" class="wg-bad wg-hint" style="white-space:pre-wrap">{{ gen.error }}</p>
        <p v-else-if="breaking" class="wg-bad wg-hint">Breaking against the committed schema: see the last tab. CI would fail here.</p>
        <p v-else class="wg-hint">Compared with the committed schema above: nothing that breaks a client.</p>
      </div>
      <CodeOut v-model="tab" :tabs="tabs" copy-label="copy output" />
    </div>
  </WidgetFrame>
</template>
