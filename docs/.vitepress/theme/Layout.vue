<script setup lang="ts">
import DefaultTheme from 'vitepress/theme'
import { useData, useRoute } from 'vitepress'
import { nextTick, onMounted, watch } from 'vue'
import ArtHero from './ArtHero.vue'
import SharedHeader from './SharedHeader.vue'
import OutlineBar from './OutlineBar.vue'

const { isDark } = useData()
const route = useRoute()

// shared tokens key off html[data-theme]; VitePress keys off html.dark. Keep them in step.
watch(isDark, (d) => { if (typeof document === 'undefined') return; document.documentElement.dataset.theme = d ? 'dark' : 'light' }, { immediate: true })

// tag code-group tabs with their lane so Rust / Go / PHP read as lanes, not just languages
const LANES: Record<string, string> = { rust: 'rust', go: 'go', php: 'php' }
function tagTabs() {
  document.querySelectorAll<HTMLElement>('.vp-code-group .tabs label').forEach((l) => {
    const lane = LANES[(l.textContent || '').trim().toLowerCase()]
    if (lane) l.dataset.lane = lane
  })
  document.querySelectorAll<HTMLElement>('.vp-code-group').forEach((g) => {
    const active = g.querySelector<HTMLElement>('.tabs input:checked + label')
    g.dataset.lane = active?.dataset.lane || ''
    g.querySelectorAll('.tabs input').forEach((i) => {
      if ((i as HTMLElement).dataset.bound) return
      ;(i as HTMLElement).dataset.bound = '1'
      i.addEventListener('change', tagTabs)
    })
  })
}
onMounted(() => nextTick(() => { tagTabs(); document.documentElement.classList.add('ls-ready') }))
watch(() => route.path, () => nextTick(() => setTimeout(tagTabs, 50)))
</script>

<template>
  <DefaultTheme.Layout>
    <template #doc-top><OutlineBar /></template>
    <template #doc-before><ArtHero /></template>
    <template #layout-top><SharedHeader /></template>
  </DefaultTheme.Layout>
</template>
