<script setup lang="ts">
// Feature 26. Runs a port of Laravel 11's validator with the English validation.php messages.
import { computed, reactive, ref } from 'vue'
import { validate, DEMO_DB, type Rules } from './lib/validator.ts'

const PRESETS: Record<string, { label: string; rules: string; input: string }> = {
  signup: { label: 'signup form', rules: "name => required|string|max:20\nemail => required|email|unique:users,email\npassword => required|string|min:8|confirmed\nage => nullable|integer|between:13,120\nplan => required|in:free,pro", input: '{\n  "name": "Ada",\n  "email": "ada@example.com",\n  "password": "short",\n  "password_confirmation": "short!",\n  "age": 9,\n  "plan": "gold"\n}' },
  order: { label: 'order items (wildcards)', rules: "customer_id => required|exists:users,id\nitems => required|array|min:1\nitems.*.sku => required|string|size:6\nitems.*.qty => required|integer|min:1", input: '{\n  "customer_id": 99,\n  "items": [\n    { "sku": "ABC123", "qty": 2 },\n    { "sku": "XY", "qty": 0 },\n    { "qty": "many" }\n  ]\n}' },
  ok: { label: 'all passing', rules: "email => required|email\nplan => required|in:free,pro", input: '{ "email": "new@example.com", "plan": "pro" }' },
}
const preset = ref('signup')
const rulesText = ref(PRESETS.signup.rules)
const inputText = ref(PRESETS.signup.input)
const db = reactive<Record<string, string>>({ users: JSON.stringify(DEMO_DB.users), plans: JSON.stringify(DEMO_DB.plans) })
const tab = ref('json')
const items = Object.entries(PRESETS).map(([id, p]) => ({ id, label: p.label }))
function pick(p: { id: string }) { const x = PRESETS[p.id]; preset.value = p.id; rulesText.value = x.rules; inputText.value = x.input }
function reset() { pick({ id: 'signup' }); db.users = JSON.stringify(DEMO_DB.users); db.plans = JSON.stringify(DEMO_DB.plans); tab.value = 'json' }

const parsedRules = computed(() => {
  const r: Rules = {}; const bad: string[] = []
  rulesText.value.split('\n').forEach((line, i) => {
    if (!line.trim()) return
    const m = line.match(/^\s*([^=\s][^=]*?)\s*=>\s*(.+?)\s*$/)
    if (!m) bad.push(`line ${i + 1}: expected "field => rule|rule:arg"`); else r[m[1]] = r[m[1]] ? r[m[1]] + '|' + m[2] : m[2]
  })
  return { r, bad }
})
const parsedInput = computed(() => { try { return { v: JSON.parse(inputText.value), err: '' } } catch (e: any) { return { v: null, err: e.message } } })
const parsedDb = computed(() => {
  const o: any = {}; const bad: string[] = []
  for (const k of Object.keys(db)) { try { const v = JSON.parse(db[k]); if (!Array.isArray(v)) throw new Error('not an array'); o[k] = v } catch (e: any) { bad.push(`${k}: ${e.message}`) } }
  return { o, bad }
})
const out = computed(() => (parsedInput.value.err || parsedRules.value.bad.length || parsedDb.value.bad.length) ? null : validate(parsedInput.value.v, parsedRules.value.r, parsedDb.value.o))
const problems = computed(() => [parsedInput.value.err && 'JSON: ' + parsedInput.value.err, ...parsedRules.value.bad, ...parsedDb.value.bad.map((b) => 'table ' + b), out.value?.error].filter(Boolean) as string[])
const ann = computed(() => problems.value.length ? `${problems.value.length} problem in the editors` : out.value?.valid ? 'validation passed' : `422, ${Object.keys(out.value?.errors ?? {}).length} fields failed`)

const rustRules = computed(() => Object.entries(parsedRules.value.r).map(([k, v]) => `        ("${k}", "${v}"),`).join('\n'))
const snippets = computed(() => [
  { id: 'json', label: '422 body', code: out.value ? (out.value.valid ? '// 200: validator passed, request continues' : JSON.stringify(out.value.body, null, 2)) : '// fix the editor errors above' },
  { id: 'rust', label: 'Rust', lane: 'rust', code: `// ARCHITECTURE.md §26\nlet v = Validator::make(&input, [\n${rustRules.value}\n]);\nif let Err(e) = v.validate() {\n    return e.into_response(); // 422 {message, errors}\n}` },
  { id: 'go', label: 'Go', lane: 'go', code: `v := laneshift.ValidatorMake(input, map[string]string{\n${Object.entries(parsedRules.value.r).map(([k, r]) => `\t"${k}": "${r}",`).join('\n')}\n})\nif err := v.Validate(); err != nil {\n\terr.Write(w) // 422 {message, errors}\n}` },
  { id: 'php', label: 'PHP', lane: 'php', code: `$validated = $request->validate([\n${Object.entries(parsedRules.value.r).map(([k, r]) => `    '${k}' => '${r}',`).join('\n')}\n]);` },
])
</script>

<template>
  <WidgetFrame title="Validator::make($input, $rules)" :announce="ann" @reset="reset">
    <Presets v-model="preset" :items="items" label="preset" @pick="pick" />
    <div class="wg-two">
      <div>
        <label class="wg-label" for="vp-rules">rules (field =&gt; rule|rule:arg)</label>
        <textarea id="vp-rules" v-model="rulesText" class="wg-text" rows="7" spellcheck="false" />
      </div>
      <div>
        <label class="wg-label" for="vp-in">input (JSON)</label>
        <textarea id="vp-in" v-model="inputText" class="wg-text" rows="7" spellcheck="false" :aria-invalid="!!parsedInput.err" />
      </div>
    </div>
    <details>
      <summary class="wg-label">simulated tables for exists / unique (editable JSON rows)</summary>
      <div class="wg-two">
        <div v-for="t in ['users', 'plans']" :key="t"><label class="wg-label" :for="'vp-db-' + t">{{ t }}</label><textarea :id="'vp-db-' + t" v-model="db[t]" class="wg-text" rows="3" spellcheck="false" /></div>
      </div>
    </details>
    <ul v-if="problems.length" class="wg-log" role="alert"><li v-for="p in problems" :key="p" class="wg-bad">{{ p }}</li></ul>
    <template v-else-if="out">
      <p :class="out.valid ? 'wg-ok' : 'wg-bad'"><b>{{ out.valid ? '✓ passes: request continues' : '✗ 422 Unprocessable Content' }}</b><span v-if="out.body" class="wg-dim"> · {{ out.body.message }}</span></p>
      <ul class="wg-log" aria-label="per-field rule results">
        <li v-for="f in out.fields" :key="f.field">
          <code>{{ f.field }}</code>
          <span v-for="c in f.checks" :key="c.rule" :class="c.skipped ? 'wg-dim' : c.ok ? 'wg-ok' : 'wg-bad'" :title="c.message" style="margin-left:.8em">{{ c.skipped ? '–' : c.ok ? '✓' : '✗' }}{{ c.rule }}</span>
          <div v-for="m in out.errors[f.field] ?? []" :key="m" class="wg-bad" style="padding-left:1em">{{ m }}</div>
        </li>
      </ul>
    </template>
    <CodeOut v-model="tab" :tabs="snippets" copy-label="copy" />
  </WidgetFrame>
</template>
