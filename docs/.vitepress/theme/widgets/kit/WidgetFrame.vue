<script setup lang="ts">
// Console chrome shared by every widget: window dots, filename title, live pill, reset, honest footer.
import type { LiveState } from './live'
const props = defineProps<{ title: string; note?: string; announce?: string; noReset?: boolean; live?: LiveState; measured?: boolean; generator?: string }>()
defineEmits<{ reset: [] }>()
</script>
<template>
  <section class="wg" :aria-label="title">
    <header class="wg-head">
      <span class="wg-dots" aria-hidden="true"><i /><i /><i /></span>
      <span class="wg-title">{{ title }}</span>
      <span class="wg-head-r">
        <slot name="head" />
        <button v-if="!noReset" type="button" class="wg-btn sm ghost" title="Reset" aria-label="Reset widget" @click="$emit('reset')">↺ reset</button>
        <span v-if="live && live.mode === 'live'" class="wg-live" :title="`real request through the proxy${live.base ? ' at ' + live.base : ''}`"><i />live<template v-if="live.status"> · <LanePill :lane="live.lane as any" /> {{ live.status }} · {{ live.ms }}ms</template></span>
        <span v-else-if="measured" class="wg-live" title="recorded by laneshift-bench against the real stack"><i />measured data</span>
        <span v-else-if="live && live.mode === 'simulated'" class="wg-live sim" :title="live.why">simulated · stack offline</span>
        <span v-else-if="live" class="wg-live sim">checking stack…</span>
        <span v-else-if="generator" class="wg-live sim" title="runs in your browser; no stack needed">generator</span>
        <span v-else class="wg-live sim">simulated</span>
      </span>
    </header>
    <div class="wg-body"><slot /></div>
    <footer class="wg-foot">
      <span v-if="measured"><b>measured, not simulated</b>: numbers recorded by <code>laneshift-bench</code> against the real proxy and lanes{{ note ? ' · ' + note : '' }}</span>
      <span v-else-if="live && live.mode === 'live'"><b>real requests</b> through the proxy → php / rust / go lanes; the pill shows the lane that answered (<code>X-Laneshift-Lane</code>){{ live.url ? ' · last: ' + live.url : '' }}{{ note ? ' · ' + note : '' }}</span>
      <span v-else-if="live"><b class="wg-warn">stack offline: simulated fallback</b>, same algorithm as the lanes, running in your browser. Start <code>./run.sh</code> and open this page at its <code>/docs/</code> URL for the real thing{{ note ? ' · ' + note : '' }}</span>
      <span v-else-if="generator"><b>generator</b>: the same rules as <code>{{ generator }}</code>, run in your browser{{ note ? ' · ' + note : '' }}</span>
      <span v-else><b>simulated in your browser</b>, same algorithm as the lanes{{ note ? ' · ' + note : '' }}</span><slot name="foot" />
    </footer>
    <div class="wg-sr" role="status" aria-live="polite">{{ announce }}</div>
  </section>
</template>
