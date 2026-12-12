<script setup lang="ts">
// Rendered at build time straight from docs/bench/results.json (written by laneshift-bench). Nothing here is typed by hand.
import results from '../../bench/results.json'

type Row = (typeof results.results)[number]
const m = results.machine, meth = results.methodology
const when = results.generated_at.replace('T', ' ').replace(/:\d\dZ$/, ' UTC')
const gib = Math.round(m.memory_bytes / 2 ** 30)
const cells = meth.concurrency.map((c: number) => ({
  c,
  rows: results.results.filter((r: Row) => r.concurrency === c),
}))
const pick = (rows: Row[], lane: string, via: string) => rows.find((r) => r.lane === lane && r.via === via)
const fmt = (n: number) => n.toLocaleString('en-US', { maximumFractionDigits: n < 10 ? 3 : 1 })
// proxy overhead = proxied p50 - direct p50 for the same lane (only when both rows exist)
const overhead = (rows: Row[], lane: string) => {
  const p = pick(rows, lane, 'proxy'), d = pick(rows, lane, 'direct')
  return p && d ? fmt(p.latency_ms.p50 - d.latency_ms.p50) + ' ms' : '–'
}
const lanes = [...new Set(results.results.map((r: Row) => r.lane))] as string[]
const vsPhp = (rows: Row[], lane: string) => {
  const p = pick(rows, lane, 'proxy'), php = pick(rows, 'php', 'proxy')
  return p && php && lane !== 'php' ? fmt(p.rps / php.rps) + '×' : '–'
}
</script>

<template>
  <div class="bench-results">
    <p class="meta">
      <code>{{ results.tool }}</code> at commit <code>{{ results.commit }}</code>, run {{ when }}.
      Schema {{ results.schema }}.
    </p>

    <h3 id="machine">Machine</h3>
    <table>
      <tbody>
        <tr><th>CPU</th><td>{{ m.cpu }}, {{ m.logical_cpus }} logical CPUs</td></tr>
        <tr><th>Memory</th><td>{{ gib }} GiB</td></tr>
        <tr><th>OS</th><td>{{ m.os }}/{{ m.arch }}, {{ m.kernel }}</td></tr>
        <tr v-for="(v, k) in m.toolchains" :key="k"><th>{{ k }}</th><td>{{ v }}</td></tr>
      </tbody>
    </table>

    <h3 id="methodology">Methodology</h3>
    <p>{{ meth.description }}</p>
    <table>
      <tbody>
        <tr><th>Endpoint</th><td><code>{{ meth.endpoint }}</code></td></tr>
        <tr><th>Load model</th><td>{{ meth.load_model }}</td></tr>
        <tr><th>Warm-up</th><td>{{ meth.warmup_s }} s per cell, discarded</td></tr>
        <tr><th>Measured window</th><td>{{ meth.duration_s }} s per cell</td></tr>
        <tr><th>Concurrency</th><td>{{ meth.concurrency.join(', ') }}</td></tr>
        <tr><th>Percentiles</th><td>{{ meth.percentiles }}</td></tr>
        <tr><th>Setup notes</th><td>{{ meth.notes }}</td></tr>
      </tbody>
    </table>
    <p><strong>Caveats</strong></p>
    <ul><li v-for="c in meth.caveats" :key="c">{{ c }}</li></ul>

    <h3 id="results">Results</h3>
    <p>
      <code>proxy</code> rows go through <code>laneshift-proxy</code>; <code>direct</code> rows hit the lane's own port.
      "vs php" divides a lane's proxied requests per second by PHP's in the same cell.
    </p>
    <template v-for="cell in cells" :key="cell.c">
      <h4>{{ cell.c }} {{ cell.c === 1 ? 'worker' : 'workers' }}</h4>
      <table>
        <thead>
          <tr><th>lane</th><th>via</th><th>req/s</th><th>p50 ms</th><th>p95 ms</th><th>p99 ms</th><th>errors</th><th>vs php</th><th>proxy cost (p50)</th></tr>
        </thead>
        <tbody>
          <template v-for="lane in lanes" :key="lane">
            <tr v-for="via in ['proxy', 'direct']" :key="lane + via" v-show="pick(cell.rows, lane, via)">
              <template v-if="pick(cell.rows, lane, via)">
                <td :class="['lane', lane]">{{ lane }}</td>
                <td>{{ via }}</td>
                <td>{{ fmt(pick(cell.rows, lane, via)!.rps) }}</td>
                <td>{{ fmt(pick(cell.rows, lane, via)!.latency_ms.p50) }}</td>
                <td>{{ fmt(pick(cell.rows, lane, via)!.latency_ms.p95) }}</td>
                <td>{{ fmt(pick(cell.rows, lane, via)!.latency_ms.p99) }}</td>
                <td>{{ pick(cell.rows, lane, via)!.errors }}</td>
                <td>{{ via === 'proxy' ? vsPhp(cell.rows, lane) : '' }}</td>
                <td>{{ via === 'proxy' ? overhead(cell.rows, lane) : '' }}</td>
              </template>
            </tr>
          </template>
        </tbody>
      </table>
    </template>
  </div>
</template>

<style scoped>
.lane.rust { color: var(--rust) }
.lane.go { color: var(--go) }
.lane.php { color: var(--php) }
.bench-results th { white-space: nowrap }
</style>
