<script setup lang="ts">
// Live route-table playground. Same first-match-wins glob semantics as Laneshift\RouteMap::match()
// (`*` matches any characters including `/`; optional methods list; php is the fallback).
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'

type Route = { path: string; lane: 'rust' | 'go'; methods?: string[]; shadow?: boolean }
const routes: Route[] = [
  { path: '/search*', lane: 'rust' },
  { path: '/export/*', lane: 'go', methods: ['GET', 'POST'] },
  { path: '/api/v2/*', lane: 'rust', methods: ['GET'], shadow: true },
]
const glob = (g: string) => new RegExp('^' + g.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*') + '$')
const decide = (path: string, method: string) => {
  const i = routes.findIndex((r) => (!r.methods || r.methods.includes(method)) && glob(r.path).test(path))
  return { i, lane: i < 0 ? 'php' : routes[i].lane }
}

const method = ref('GET')
const path = ref('/search?q=lamp')
const sweep = ['/search?q=mug', '/dashboard', '/export/orders.csv', '/api/v2/products', '/login']
const idle = ref(true)
const k = ref(0)
const result = computed(() => decide((path.value.trim() || '/').split('?')[0], method.value))
const pkt = ref(0)
let timer: number | undefined
onMounted(() => {
  timer = window.setInterval(() => {
    if (!idle.value) return
    path.value = sweep[k.value++ % sweep.length]; method.value = 'GET'; pkt.value++
  }, 2400)
})
onBeforeUnmount(() => clearInterval(timer))
function touch() { idle.value = false; pkt.value++ }
const lanes = ['php', 'rust', 'go'] as const
</script>

<template>
  <div class="rh">
    <div class="rh-head"><span class="dots"><i /><i /><i /></span><span>config/laneshift.php</span><span class="live"><i />live</span></div>
    <table class="rh-t" aria-label="Route map">
      <tbody>
        <tr v-for="(r, i) in routes" :key="r.path" :class="[r.lane, { hit: result.i === i }]">
          <td class="n">{{ i + 1 }}</td>
          <td><code>{{ r.path }}</code></td>
          <td class="m">{{ (r.methods || ['*']).join(',') }}{{ r.shadow ? ' · shadow' : '' }}</td>
          <td><span class="lane" :data-lane="r.lane">{{ r.lane }}</span></td>
        </tr>
        <tr class="php" :class="{ hit: result.i < 0 }">
          <td class="n">∗</td><td><code>everything else</code></td><td class="m">*</td><td><span class="lane" data-lane="php">php</span></td>
        </tr>
      </tbody>
    </table>
    <div class="rh-pipe" aria-hidden="true">
      <span :key="pkt" class="pkt" :class="`to-${result.lane}`" />
      <i v-for="l in lanes" :key="l" class="wire" :class="[`w-${l}`, { on: result.lane === l }]" />
    </div>
    <div class="rh-dest" aria-hidden="true">
      <div v-for="l in lanes" :key="l" :class="[l, { on: result.lane === l }]"><b>{{ l }}</b>{{ l === 'php' ? 'laravel' : l === 'rust' ? ':7001' : ':7002' }}</div>
    </div>
    <form class="rh-pg" @submit.prevent>
      <label for="rh-m" class="sr">Method</label>
      <Select id="rh-m" v-model="method" @change="touch"><option>GET</option><option>POST</option><option>PUT</option></Select>
      <label for="rh-p" class="sr">Path</label>
      <input id="rh-p" v-model="path" spellcheck="false" autocomplete="off" @input="touch" @focus="idle = false" />
      <output class="res" aria-live="polite">
        → <span class="lane" :data-lane="result.lane">{{ result.lane }}</span>
        <span class="m">{{ result.i < 0 ? 'fallback' : 'rule ' + (result.i + 1) }}</span>
      </output>
    </form>
  </div>
</template>
