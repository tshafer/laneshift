<script setup lang="ts">
import { computed, ref } from 'vue'
import { withBase } from 'vitepress'
import { ICONS } from './art/icons.gen'

const q = ref('')
const group = ref('all')
const lane = ref('')
const copied = ref('')
const groups = ['all', ...Array.from(new Set(ICONS.map((i) => i.group)))]
const shown = computed(() => ICONS.filter((i) => (group.value === 'all' || i.group === group.value) && (i.name + ' ' + i.title).toLowerCase().includes(q.value.toLowerCase())))
const sprite = withBase('/art/icons.svg')
const svgOf = (i: { title: string; body: string }) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><title>${i.title}</title>${i.body}</svg>`
async function copy(key: string, text: string) {
  try { await navigator.clipboard.writeText(text) } catch { const t = document.createElement('textarea'); t.value = text; document.body.appendChild(t); t.select(); document.execCommand('copy'); t.remove() }
  copied.value = key
  setTimeout(() => { if (copied.value === key) copied.value = '' }, 1400)
}
</script>

<template>
  <div>
    <div class="ig-bar">
      <input v-model="q" type="search" placeholder="Filter icons…" aria-label="Filter icons" />
      <button v-for="g in groups" :key="g" :aria-pressed="group === g" @click="group = g">{{ g }}</button>
    </div>
    <div class="ig-bar" role="group" aria-label="Lane tint">
      <span style="font:11px var(--font-mono);color:var(--muted-foreground)">tint</span>
      <button v-for="l in ['', 'rust', 'go', 'php']" :key="l" :aria-pressed="lane === l" @click="lane = l">{{ l || 'none' }}</button>
    </div>
    <div class="ig-grid">
      <div v-for="i in shown" :key="i.name" class="ig-card" :style="lane ? { '--icon-fill': `var(--lane-${lane})` } : {}">
        <svg class="ls-ic" viewBox="0 0 24 24" role="img" :aria-label="i.title"><use :href="`${sprite}#ls-${i.name}`" /></svg>
        <code>{{ i.name }}</code>
        <small>{{ i.title }}</small>
        <div>
          <button @click="copy(i.name + ':svg', svgOf(i))">{{ copied === i.name + ':svg' ? 'Copied' : 'Copy SVG' }}</button>
          <button :title="`Copy a sprite reference`" @click="copy(i.name + ':use', `<svg class='ls-ic'><use href='${sprite}#ls-${i.name}'/></svg>`)">{{ copied === i.name + ':use' ? 'Copied' : '<use>' }}</button>
        </div>
      </div>
    </div>
    <p v-if="!shown.length" style="color:var(--muted-foreground)">No icons match.</p>
  </div>
</template>
