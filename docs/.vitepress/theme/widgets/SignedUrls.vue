<script setup lang="ts">
// Feature 24. hmac_sha256(url without signature param, APP_KEY), hasValidSignature semantics (current + previous keys).
import { computed, onMounted, ref, watch } from 'vue'
import { randomAppKey, signUrl, verifyUrl, type VerifyResult } from './lib/laravel.ts'

const DEF = 'https://app.example.com/unsubscribe/42?list=news'
const key = ref(''), prevKey = ref(''), usePrev = ref(false)
const base = ref(DEF), mode = ref<'temporary' | 'permanent' | 'relative'>('temporary')
const ttl = ref(3600), clock = ref(0)
const issued = ref(Math.floor(Date.now() / 1000))
const request = ref(''), signature = ref(''), toSign = ref('')
const res = ref<VerifyResult | null>(null)
const fire = ref(0), preset = ref('')
const now = computed(() => issued.value + clock.value)

async function sign() {
  const rel = mode.value === 'relative'
  let u: URL
  try { u = new URL(rel ? new URL(base.value, 'https://x.invalid').pathname + new URL(base.value, 'https://x.invalid').search : base.value, 'https://x.invalid') } catch { return }
  const target = rel ? u.pathname + u.search : base.value
  const s = await signUrl(rel ? 'https://x.invalid' + target : target, key.value, mode.value === 'temporary' ? issued.value + ttl.value : undefined)
  const strip = (x: string) => (rel ? x.replace('https://x.invalid', '') : x)
  request.value = strip(s.signed); toSign.value = strip(s.toSign); signature.value = s.signature
  fire.value++
}
async function check() {
  if (!request.value) return
  const keys = [key.value, ...(usePrev.value && prevKey.value ? [prevKey.value] : [])]
  res.value = await verifyUrl(request.value, keys, now.value)
}
const ready = ref(false)
onMounted(async () => { key.value = randomAppKey(); prevKey.value = randomAppKey(); await sign(); ready.value = true })
watch([base, mode, ttl, key, issued], () => ready.value && sign())
watch([request, clock, usePrev, prevKey, key], () => ready.value && check(), { flush: 'post' })
watch(ready, check)

const tamper = {
  param: () => { const u = request.value; request.value = /user|list=/.test(u) ? u.replace(/list=\w+/, 'list=admin') : u.replace('?', '?x=1&') },
  path: () => { request.value = request.value.replace(/(\/[^/?]+)(\?)/, '$1-evil$2') },
  expires: () => { request.value = request.value.replace(/expires=(\d+)/, (_m, n) => 'expires=' + (Number(n) + 86400 * 365)) },
  sig: () => { request.value = request.value.replace(/signature=([0-9a-f])/, (_m, c) => 'signature=' + (c === '0' ? '1' : '0')) },
  drop: () => { request.value = request.value.replace(/[?&]signature=[0-9a-f]+/, '') },
  reorder: () => { const [b, q] = request.value.split('?'); const p = q.split('&'); const s = p.filter((x) => x.startsWith('signature=')); request.value = b + '?' + [...p.filter((x) => !x.startsWith('signature=')).reverse(), ...s].join('&') },
}
async function rotate() { const old = key.value; const signed = request.value; key.value = randomAppKey(); prevKey.value = old; usePrev.value = true; await new Promise((r) => setTimeout(r)); request.value = signed; await check() }
const presets = [
  { id: 'temp', label: 'temporary 1h' }, { id: 'perm', label: 'permanent' }, { id: 'rel', label: 'relative' },
  { id: 'expired', label: 'expired link' }, { id: 'tamper', label: 'tampered param' }, { id: 'rotate', label: 'APP_KEY rotated' },
]
async function pick(p: { id: string }) {
  preset.value = p.id; usePrev.value = false
  if (p.id === 'temp') { mode.value = 'temporary'; ttl.value = 3600; clock.value = 0 }
  if (p.id === 'perm') { mode.value = 'permanent'; clock.value = 0 }
  if (p.id === 'rel') { mode.value = 'relative'; ttl.value = 3600; clock.value = 0 }
  await sign(); await new Promise((r) => setTimeout(r, 20))
  if (p.id === 'expired') { mode.value = 'temporary'; ttl.value = 60; await sign(); clock.value = 120 }
  if (p.id === 'tamper') { clock.value = 0; tamper.param() }
  if (p.id === 'rotate') { clock.value = 0; await rotate() }
}
function reset() { base.value = DEF; mode.value = 'temporary'; ttl.value = 3600; clock.value = 0; usePrev.value = false; preset.value = ''; issued.value = Math.floor(Date.now() / 1000); key.value = randomAppKey(); prevKey.value = randomAppKey() }

const code = computed(() => {
  const exp = mode.value === 'temporary'
  const rel = mode.value === 'relative'
  return [
    { id: 'php', label: 'PHP', lane: 'php', code: `// Laravel (the lanes accept exactly this)\n${exp ? `URL::temporarySignedRoute('unsubscribe', now()->addSeconds(${ttl.value}), ['user' => 42, 'list' => 'news']${rel ? ', absolute: false' : ''});` : `URL::signedRoute('unsubscribe', ['user' => 42, 'list' => 'news']${rel ? ', absolute: false' : ''});`}\n\n// validate\nroute('unsubscribe')->middleware('signed${rel ? ':relative' : ''}');` },
    { id: 'rust', label: 'Rust', lane: 'rust', code: `use laneshift::Signed;\n\nlet signed = Signed::make("${base.value}", ${exp ? `Some(now + ${ttl.value})` : 'None'}${rel ? ' /* relative */' : ''})?;\nmatch Signed::verify(&request_url, &[]) {\n    Ok(()) => { /* serve */ }\n    Err(SignedError::Expired) => { /* 403 */ }\n    Err(SignedError::Invalid) => { /* 403 */ }\n}` },
    { id: 'go', label: 'Go', lane: 'go', code: `signed, err := laneshift.Signed.Make("${base.value}", ${exp ? `time.Now().Add(${ttl.value}*time.Second)` : 'nil'}${rel ? ' /* relative */' : ''})\nerr = laneshift.Signed.Verify(requestURL, nil)\nswitch {\ncase errors.Is(err, laneshift.ErrExpired): // 403\ncase err != nil: // ErrInvalid: 403\n}` },
  ]
})
const tab = ref('php')
const ann = computed(() => (res.value ? (res.value.valid ? 'Signature valid' : `Signature ${res.value.error}`) : ''))
const fmt = (t: number) => new Date(t * 1000).toISOString().replace('T', ' ').slice(0, 19) + 'Z'
</script>

<template>
  <WidgetFrame title="routes/web.php · signed" :announce="ann" @reset="reset">
    <Presets v-model="preset" :items="presets" label="try" @pick="pick" />
    <div class="wg-two">
      <div style="display:grid;gap:8px">
        <label class="wg-label" for="su-url">url to sign</label>
        <input id="su-url" v-model="base" class="wg-input" spellcheck="false" autocomplete="off" />
        <div class="wg-row">
          <label class="wg-check"><input v-model="mode" type="radio" value="temporary" /> temporary</label>
          <label class="wg-check"><input v-model="mode" type="radio" value="permanent" /> permanent</label>
          <label class="wg-check"><input v-model="mode" type="radio" value="relative" /> relative (path + query)</label>
        </div>
        <div v-if="mode === 'temporary'" class="wg-row"><label class="wg-label" for="su-ttl">valid for</label><input id="su-ttl" v-model.number="ttl" type="range" min="10" max="86400" step="10" class="wg-range" /><span>{{ ttl }}s</span></div>
        <div class="wg-row"><label class="wg-label" for="su-clk">clock</label><input id="su-clk" v-model.number="clock" type="range" min="0" max="90000" step="10" class="wg-range" /><span :class="res && res.steps[2] && !res.steps[2].ok && res.steps[1].ok ? 'wg-bad' : 'wg-dim'">now = issue +{{ clock }}s</span></div>
        <label class="wg-label" for="su-key">APP_KEY</label>
        <input id="su-key" v-model="key" class="wg-input" spellcheck="false" style="font-size:11px" />
        <label class="wg-check"><input v-model="usePrev" type="checkbox" /> APP_PREVIOUS_KEYS also accepted</label>
        <input v-if="usePrev" v-model="prevKey" class="wg-input" aria-label="APP_PREVIOUS_KEYS" spellcheck="false" style="font-size:11px" />
      </div>
      <div style="display:grid;gap:8px;align-content:start">
        <span class="wg-label">hmac_sha256 over</span>
        <code class="wg-hint" style="overflow-wrap:anywhere">{{ toSign }}</code>
        <span class="wg-label">signature</span>
        <code class="wg-ok" style="overflow-wrap:anywhere;font-size:11px">{{ signature }}</code>
      </div>
    </div>
    <div style="display:grid;gap:6px">
      <label class="wg-label" for="su-req">incoming request URL (edit it, or tamper)</label>
      <textarea id="su-req" v-model="request" class="wg-text" rows="3" spellcheck="false" />
      <div class="wg-row">
        <button class="wg-btn sm" @click="tamper.param">change a param</button>
        <button class="wg-btn sm" @click="tamper.path">change the path</button>
        <button v-if="mode === 'temporary'" class="wg-btn sm" @click="tamper.expires">extend expires</button>
        <button class="wg-btn sm" @click="tamper.sig">flip a signature digit</button>
        <button class="wg-btn sm" @click="tamper.reorder">reorder query</button>
        <button class="wg-btn sm" @click="tamper.drop">drop signature</button>
        <button class="wg-btn sm ghost" @click="sign">re-sign</button>
      </div>
    </div>
    <div class="wg-flow stack">
      <LaneBox lane="proxy" title="client" :sub="mode === 'temporary' ? 'expires ' + fmt(issued + ttl) : 'no expiry'" on />
      <PacketLine :lane="res?.valid ? 'rust' : 'none'" :on="!!res?.valid" :fire="fire" />
      <LaneBox lane="rust" title="lane" :on="!!res?.valid" :off="!res?.valid" :sub="res ? (res.valid ? '200 · hasValidSignature' : '403 · ' + res.error) : '…'" />
    </div>
    <div v-if="res" class="wg-log" role="list" aria-label="Verification steps">
      <div v-for="s in res.steps" :key="s.name" role="listitem" class="wg-step" :class="s.ok ? 'ok' : 'bad'"><span class="ic">{{ s.ok ? '✓' : '✗' }}</span><span><b>{{ s.name }}</b> <span class="wg-dim">{{ s.detail }}</span></span></div>
      <div class="wg-step" :class="res.valid ? 'ok' : 'bad'"><span class="ic">→</span><b>{{ res.valid ? 'valid' : 'SignedError::' + res.error }}</b></div>
      <div v-if="!res.valid && res.given" class="wg-hint" style="margin-top:6px">server computed over <code>{{ res.original }}</code><br />expected {{ res.expected.slice(0, 24) }}… got {{ res.given.slice(0, 24) }}…</div>
    </div>
    <CodeOut v-model="tab" :tabs="code" copy-label="copy as code" />
  </WidgetFrame>
</template>
