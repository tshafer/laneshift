<script setup lang="ts">
// Feature 21: canary rollout. bucket = crc32(sticky key) % 100 < percent; sliding-window 5xx rollback.
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { canaryBucket, Window, type Rollback } from './lib/canary.ts'
import { md5 } from './lib/hash.ts'

const SESS = ['Qm3xT9aLpV2k', 'hB7ZcN0wEr5u', 'yU4dK8sJf1Gt', 'Xo6vP2iMq9Ae', 'cR1nW7zHb3Ly', 'Ft5jD0gSe8Kx', 'aN9uY4tCm6Vp', 'Ls2qE7hZk1Rb', 'Wd8fG3xOy5Ni', 'pK0mB6vJa4Uc', 'Ie1rT9nHs7Dz', 'Zg5cL2wAu8Qf']
const clients = SESS.map((s, i) => ({ id: i + 1, session: s, ip: `203.0.113.${10 + i * 7}` }))
const sticky = ref<'session' | 'ip' | 'none'>('session')
const canaryLane = ref<'rust' | 'go'>('rust')
const percent = ref(20)
const errRate = ref(0)
const rps = ref(4)
const rb = reactive<Rollback>({ max_error_rate: 0.2, min_requests: 20, window_seconds: 30 })
const paused = ref(false)
const rolled = ref<{ at: string; reason: string } | null>(null)
const counts = reactive({ stable: 0, canary: 0, err: 0 })
const log = ref<string[]>([])
const fireS = ref(0), fireC = ref(0)
const win = new Window()
const winTick = ref(0)
const lastKey = ref<Record<number, 'canary' | 'stable'>>({})
const seen = reactive<Record<number, { canary: number; stable: number }>>({})
const ann = ref('')

const keyOf = (c: typeof clients[0]) => (sticky.value === 'session' ? c.session : sticky.value === 'ip' ? c.ip : Math.random().toString(36).slice(2, 10))
function step() {
  const c = clients[Math.floor(Math.random() * clients.length)]
  const key = keyOf(c)
  const b = canaryBucket(key)
  const isC = b < percent.value
  const err = isC && Math.random() * 100 < errRate.value
  const now = Date.now()
  ;(seen[c.id] ||= { canary: 0, stable: 0 })[isC ? 'canary' : 'stable']++
  lastKey.value[c.id] = isC ? 'canary' : 'stable'
  counts[isC ? 'canary' : 'stable']++
  if (isC) fireC.value++; else fireS.value++
  if (err) counts.err++
  log.value = [`c${c.id} ${sticky.value === 'none' ? 'key=' + key : sticky.value + '=' + key.slice(0, 12)} · bucket ${String(b).padStart(2)} ${isC ? '<' : '>='} ${percent.value} → ${isC ? canaryLane.value : 'php'} ${err ? '502' : '200'}  X-Laneshift-Canary: ${isC ? 'canary' : 'stable'}`, ...log.value].slice(0, 6)
  if (isC) {
    win.add(now, err, rb.window_seconds); winTick.value++
    if (win.breached(rb)) {
      const reason = `5xx rate ${(win.rate * 100).toFixed(0)}% > ${(rb.max_error_rate * 100).toFixed(0)}% over ${win.n} requests (min ${rb.min_requests})`
      rolled.value = { at: new Date().toISOString().slice(11, 19) + 'Z', reason }
      percent.value = 0; win.clear(); ann.value = 'Auto rollback: ' + reason
    }
  }
}
let timer: number | undefined
function schedule() { clearInterval(timer); timer = window.setInterval(() => { if (!paused.value) step() }, Math.round(1000 / rps.value)) }
onMounted(schedule); onBeforeUnmount(() => clearInterval(timer))

const total = computed(() => counts.stable + counts.canary)
const observed = computed(() => (total.value ? (counts.canary / total.value) * 100 : 0))
const clientsCanary = computed(() => clients.filter((c) => sticky.value !== 'none' && canaryBucket(sticky.value === 'session' ? c.session : c.ip) < percent.value).length)
function clearStats() { counts.stable = counts.canary = counts.err = 0; log.value = []; win.clear(); winTick.value++; for (const k of Object.keys(seen)) delete seen[+k] }
function setPercent(p: number) { percent.value = p; rolled.value = null; ann.value = `canary at ${p}%` }
function promote() { setPercent(100); ann.value = 'Promoted: canary lane takes 100%' }
function rollback() { rolled.value = { at: new Date().toISOString().slice(11, 19) + 'Z', reason: 'manual: php artisan laneshift:canary rollback' }; percent.value = 0; ann.value = 'Rolled back manually' }
const presets = [{ id: 'safe', label: '5% healthy' }, { id: 'half', label: '50% healthy' }, { id: 'bad', label: '30% + broken canary' }, { id: 'ip', label: 'sticky by ip' }, { id: 'none', label: 'no stickiness' }]
function preset(id: string) {
  clearStats(); rolled.value = null; errRate.value = 0; sticky.value = 'session'; rb.max_error_rate = 0.2; rb.min_requests = 20
  if (id === 'safe') percent.value = 5
  if (id === 'half') percent.value = 50
  if (id === 'bad') { percent.value = 40; errRate.value = 60; rb.min_requests = 10; rps.value = 8; schedule() }
  if (id === 'ip') { sticky.value = 'ip'; percent.value = 40 }
  if (id === 'none') { sticky.value = 'none'; percent.value = 40 }
}
function reset() { preset('safe'); percent.value = 20; canaryLane.value = 'rust'; rps.value = 4; rb.window_seconds = 30; paused.value = false; schedule() }
const routeKey = computed(() => md5('GET|/checkout/*'))
const code = computed(() => [
  { id: 'php', label: 'config', lane: 'php', code: `// config/laneshift.php\n['path' => '/checkout/*', 'lane' => 'php', 'methods' => ['GET'], 'canary' => [\n  'percent' => ${percent.value}, 'lane' => '${canaryLane.value}', 'sticky' => '${sticky.value}',\n  'rollback' => ['max_error_rate' => ${rb.max_error_rate}, 'min_requests' => ${rb.min_requests}, 'window_seconds' => ${rb.window_seconds}],\n]],` },
  { id: 'cli', label: 'artisan', lane: 'php', code: `php artisan laneshift:canary list\nphp artisan laneshift:canary set '/checkout/*' ${percent.value}\nphp artisan laneshift:canary promote '/checkout/*'\nphp artisan laneshift:canary rollback '/checkout/*'` },
  { id: 'redis', label: 'redis', lane: 'redis', code: `# HGETALL <prefix>laneshift:canary:${routeKey.value}   (md5 of "GET|/checkout/*")\npercent        ${percent.value}\nrolled_back_at ${rolled.value ? rolled.value.at : ''}\nreason         ${rolled.value ? rolled.value.reason : ''}\nupdated_at     ${Math.floor(Date.now() / 1000)}` },
])
</script>

<template>
  <WidgetFrame title="config/laneshift.php · canary" :announce="ann" note="live Redis state wins over config" @reset="reset">
    <Presets :items="presets" label="try" @pick="preset($event.id)" />
    <div class="wg-row">
      <label class="wg-label" for="cr-pct">canary %</label>
      <input id="cr-pct" :value="percent" type="range" min="0" max="100" class="wg-range" style="flex:1" @input="setPercent(+($event.target as HTMLInputElement).value)" /><b>{{ percent }}%</b>
    </div>
    <div class="wg-row">
      <label class="wg-label" for="cr-st">sticky</label>
      <select id="cr-st" v-model="sticky" class="wg-select"><option value="session">session (cookie)</option><option value="ip">ip</option><option value="none">none (random)</option></select>
      <label class="wg-label" for="cr-ln">canary lane</label>
      <select id="cr-ln" v-model="canaryLane" class="wg-select"><option>rust</option><option>go</option></select>
      <label class="wg-label" for="cr-rps">req/s</label>
      <input id="cr-rps" v-model.number="rps" type="range" min="1" max="10" class="wg-range" style="width:90px" @input="schedule" />
      <button type="button" class="wg-btn sm" :aria-pressed="paused" @click="paused = !paused">{{ paused ? '▶ resume' : '❚❚ pause' }}</button>
    </div>

    <div class="cr-flow" :data-lane="canaryLane">
      <LaneBox lane="proxy" title="proxy" :sub="`GET /checkout/* · ${total} req`" on class="cr-px" />
      <PacketLine lane="php" :fire="fireS" :on="fireS > 0" class="cr-l1" />
      <LaneBox lane="php" title="php · stable" :sub="`${counts.stable} req · ${total ? (100 - observed).toFixed(0) : 100}%`" :on="percent < 100" class="cr-b1" />
      <PacketLine :lane="canaryLane" :fire="fireC" :on="fireC > 0" class="cr-l2" />
      <LaneBox :lane="canaryLane" :title="canaryLane + ' · canary'" :sub="`${counts.canary} req · ${observed.toFixed(0)}% observed`" :on="percent > 0" class="cr-b2" />
    </div>

    <div class="wg-two">
      <div>
        <span class="wg-label">clients (stickiness: same key, same side)</span>
        <div class="cr-clients" role="list">
          <span v-for="c in clients" :key="c.id" role="list-item" class="cr-c" :data-lane="lastKey[c.id] === 'canary' ? canaryLane : lastKey[c.id] === 'stable' ? 'php' : 'none'" :title="`c${c.id}: ${sticky === 'ip' ? c.ip : c.session}`">
            c{{ c.id }}<small>{{ sticky === 'none' ? '?' : canaryBucket(sticky === 'ip' ? c.ip : c.session) }}</small>
            <em v-if="seen[c.id] && seen[c.id].canary && seen[c.id].stable" class="wg-warn" title="seen on both sides">↔</em>
          </span>
        </div>
        <p class="wg-hint">{{ sticky === 'none' ? 'No sticky key: every request rolls a random bucket, so one client lands on both lanes (↔).' : `Number = crc32(${sticky}) % 100. ${clientsCanary} of ${clients.length} clients are below ${percent}, so they always get the canary.` }}</p>
      </div>
      <div>
        <span class="wg-label">rollback guard (canary lane responses)</span>
        <div class="wg-row">
          <label class="wg-label" for="cr-err">canary 5xx</label>
          <input id="cr-err" v-model.number="errRate" type="range" min="0" max="100" class="wg-range" style="flex:1" /><b :class="errRate ? 'wg-bad' : ''">{{ errRate }}%</b>
        </div>
        <div class="wg-row">
          <label class="wg-label" for="cr-me">max rate</label><input id="cr-me" v-model.number="rb.max_error_rate" type="number" step="0.05" min="0" max="1" class="wg-input" style="width:76px" />
          <label class="wg-label" for="cr-mr">min req</label><input id="cr-mr" v-model.number="rb.min_requests" type="number" min="1" class="wg-input" style="width:70px" />
          <label class="wg-label" for="cr-ws">window s</label><input id="cr-ws" v-model.number="rb.window_seconds" type="number" min="1" class="wg-input" style="width:70px" />
        </div>
        <p class="wg-hint" :data-t="winTick">window: {{ win.errors }}/{{ win.n }} 5xx = {{ (win.rate * 100).toFixed(0) }}% (trips above {{ (rb.max_error_rate * 100).toFixed(0) }}% once {{ rb.min_requests }} requests are seen)</p>
      </div>
    </div>

    <div v-if="rolled" class="cr-banner" role="alert">
      <b>⮌ rolled back</b> percent=0 · rolled_back_at={{ rolled.at }}<br />reason: {{ rolled.reason }}
    </div>
    <div class="wg-row">
      <button type="button" class="wg-btn primary" @click="promote">promote → 100%</button>
      <button type="button" class="wg-btn" @click="rollback">rollback</button>
      <button type="button" class="wg-btn ghost" @click="clearStats">clear counters</button>
    </div>
    <div class="wg-log" aria-label="Recent requests" style="min-height:112px"><div v-for="(l, i) in log" :key="l + i" :class="l.includes(' 502') ? 'wg-bad' : i ? 'wg-dim' : ''">{{ l }}</div><div v-if="!log.length" class="wg-dim">waiting for traffic…</div></div>
    <CodeOut :tabs="code" copy-label="copy as config" />
  </WidgetFrame>
</template>

<style scoped>
.cr-flow { display: grid; grid-template-columns: minmax(0, 1fr) 44px minmax(0, 1.2fr); grid-template-rows: auto auto; gap: 10px 0; align-items: center; }
.cr-px { grid-row: 1 / 3; grid-column: 1; align-self: stretch; }
.cr-l1, .cr-l2 { width: 100%; flex: none; }
.cr-l1 { grid-row: 1; grid-column: 2; } .cr-b1 { grid-row: 1; grid-column: 3; }
.cr-l2 { grid-row: 2; grid-column: 2; } .cr-b2 { grid-row: 2; grid-column: 3; }
.cr-clients { display: grid; grid-template-columns: repeat(6, 1fr); gap: 4px; margin: 6px 0; }
.cr-c { border: 1px solid color-mix(in srgb, var(--c, var(--edge)) 50%, var(--edge)); color: var(--c, var(--muted-foreground)); background: color-mix(in srgb, var(--c, var(--edge)) 8%, transparent); padding: 3px 5px; font-size: 11px; display: flex; justify-content: space-between; gap: 4px; }
.cr-c small { color: var(--muted-foreground); }
.cr-banner { border: 1px solid var(--destructive); background: color-mix(in srgb, var(--destructive) 10%, transparent); color: var(--foreground); padding: 8px 12px; font-size: 12px; }
.cr-banner b { color: var(--destructive); }
</style>
