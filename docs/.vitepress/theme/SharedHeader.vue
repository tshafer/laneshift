<script setup lang="ts">
// The shared laneshift header (site/public/shared/header.html|css|js). Search and theme drive VitePress's own.
import { onMounted } from 'vue'
import { useData } from 'vitepress'
import header from '../../../site/public/shared/header.html?raw'
const { isDark } = useData()
const search = () => document.querySelector<HTMLElement>('.VPNavBarSearch button')?.click()
const click = (e: Event) => {
  const t = e.target as HTMLElement
  if (t.closest('#cmd')) search()
  else if (t.closest('#theme')) isDark.value = !isDark.value
}
onMounted(() => {
  document.documentElement.dataset.lshSearch = ''
  // header.js and demo-menu.js edit this header's DOM, so they load after hydration (which re-applies v-html)
  if (!document.querySelector('script[data-lsh]')) { const s = document.createElement('script'); s.src = '/shared/header.js'; s.dataset.lsh = ''; document.head.append(s) }
  // other apps send their search button here
  if (new URLSearchParams(location.search).has('search')) setTimeout(search, 300)
})
</script>

<template>
  <div class="vp-raw" @click="click" v-html="header" />
</template>
