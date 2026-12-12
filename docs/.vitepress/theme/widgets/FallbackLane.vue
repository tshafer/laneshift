<script setup lang="ts">
// Feature 29. ARCHITECTURE §29: unmatched requests go to the fallback lane, pinned routes keep php, GET/HEAD retry once on php when the fallback fails.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

type Lane = 'php' | 'rust' | 'go'
type Req = { method: string; path: string; pinned: boolean }
// A tiny site: what a visitor asks for. `pinned` = a route with lane: php (artisan pages, writes).
const STREAM: Req[] = [
  { method: 'GET', path: '/shop', pinned: false }, { method: 'GET', path: '/demo/home', pinned: false },
  { method: 'GET', path: '/demo/doctor', pinned: true }, { method: 'POST', path: '/cart/add', pinned: true },
  { method: 'GET', path: '/assets/app.js', pinned: false }, { method: 'GET', path: '/docs/', pinned: false },
  { method: 'GET', path: '/demo/ops', pinned: true }, { method: 'GET', path: '/demo/session', pinned: false },
  { method: 'HEAD', path: '/demo/cache', pinned: false }, { method: 'GET', path: '/demo/queue', pinned: false },
]
const fallback = ref<Lane>('php')
const failover = ref(true)
const down = ref(false) // the fallback lane (when it is not php) is answering 5xx
const running = ref(true)
const n = ref(0)
const served = ref<Record<Lane, number>>({ php: 0, rust: 0, go: 0 })
const failovers = ref(0)
const errors = ref(0)
const log = ref<{ i: number; req: Req; lane: Lane | 'x'; note: string }[]>([])
const flash = ref<Lane | ''>('')

function step() {
  const req = STREAM[n.value % STREAM.length]
  n.value++
  let lane: Lane | 'x' = req.pinned ? 'php' : fallback.value
  let note = req.pinned ? 'pinned: lane php' : lane === 'php' ? 'fallback is php' : 'no route matched: fallback'
  if (!req.pinned && lane !== 'php' && down.value) {
    const idempotent = req.method === 'GET' || req.method === 'HEAD'
    if (failover.value && idempotent) { lane = 'php'; failovers.value++; note = `${fallback.value} answered 5xx: retried once on php` }
    else { lane = 'x'; errors.value++; note = idempotent ? `${fallback.value} answered 5xx (fallback_failover off)` : `${fallback.value} 5xx: ${req.method} is never retried` }
  }
  if (lane !== 'x') served.value[lane]++
  log.value = [{ i: n.value, req, lane, note }, ...log.value].slice(0, 9)
  flash.value = lane === 'x' ? '' : lane
}
const total = computed(() => served.value.php + served.value.rust + served.value.go + errors.value)
const pct = (l: Lane) => (total.value ? Math.round((100 * served.value[l]) / total.value) : 0)
const flip = (l: Lane) => { fallback.value = l; if (l === 'php') down.value = false }
const reset = () => { n.value = 0; served.value = { php: 0, rust: 0, go: 0 }; failovers.value = 0; errors.value = 0; log.value = []; fallback.value = 'php'; down.value = false; failover.value = true; running.value = true }

let iv: number | undefined
onMounted(() => { iv = window.setInterval(() => running.value && step(), 700) })
onBeforeUnmount(() => clearInterval(iv))
</script>

<template>
  <WidgetFrame title="fallback-lane.sim" note="no timings shown on purpose; a pinned route and a failover are the only branches" :announce="`fallback lane ${fallback}, ${failovers} failovers`" @reset="reset">
    <div class="wg-row">
      <span class="wg-label">serve everything with</span>
      <button v-for="l in (['php', 'rust', 'go'] as Lane[])" :key="l" type="button" class="wg-btn" :aria-pressed="fallback === l" @click="flip(l)">{{ l }}</button>
      <span class="wg-hint">= <code>php artisan laneshift:fallback {{ fallback }}</code></span>
    </div>
    <div class="wg-row">
      <label class="wg-check"><input v-model="failover" type="checkbox"> fallback_failover = php</label>
      <label class="wg-check"><input v-model="down" type="checkbox" :disabled="fallback === 'php'"> {{ fallback === 'php' ? 'fallback lane down (pick rust or go)' : fallback + ' lane answers 5xx' }}</label>
      <button type="button" class="wg-btn sm" @click="running = !running">{{ running ? 'pause' : 'resume' }}</button>
      <button type="button" class="wg-btn sm" :disabled="running" @click="step">step</button>
    </div>
    <div class="wg-row" style="flex-wrap: nowrap" aria-label="Where the requests went">
      <div v-for="l in (['php', 'rust', 'go'] as Lane[])" :key="l" class="wg-box" :class="{ on: flash === l }" :data-lane="l" style="flex: 1">
        <b>{{ l }}</b>{{ served[l] }} served · {{ pct(l) }}%
        <div :style="{ height: '4px', marginTop: '6px', width: pct(l) + '%', background: 'var(--c)', transition: 'width .3s' }" />
      </div>
      <div class="wg-box" style="flex: 1"><b>failovers</b>{{ failovers }} retried on php<span v-if="errors" class="wg-bad"> · {{ errors }} errors</span></div>
    </div>
    <ol class="wg-log" aria-label="Request stream" style="list-style: none; margin: 0; padding: 0; display: grid; gap: 3px">
      <li v-for="e in log" :key="e.i" class="wg-row" style="gap: 8px">
        <span class="wg-dim">#{{ e.i }}</span>
        <code style="min-width: 17ch">{{ e.req.method }} {{ e.req.path }}</code>
        <span>→</span>
        <LanePill :lane="e.lane === 'x' ? 'none' : e.lane">{{ e.lane === 'x' ? '502' : e.lane }}</LanePill>
        <span class="wg-hint">{{ e.note }}</span>
      </li>
      <li v-if="!log.length" class="wg-hint">waiting for the first request…</li>
    </ol>
  </WidgetFrame>
</template>
