<script setup lang="ts">
// "On this page" as a sticky row of jump links at the top of the article (replaces VitePress's right-hand outline).
// Headings are read from the rendered article, so it works with themeConfig.outline = false.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useData, useRoute } from 'vitepress'

const { frontmatter } = useData()
const route = useRoute()
type H = { title: string; id: string }
const items = ref<H[]>([])
const show = computed(() => frontmatter.value.outline !== false && items.value.length > 1)
const active = ref('')
let io: IntersectionObserver | undefined

function collect() {
  if (typeof document === 'undefined') return
  const hs = Array.from(document.querySelectorAll<HTMLElement>('.vp-doc h2[id]'))
  items.value = hs.map((h) => {
    const c = h.cloneNode(true) as HTMLElement
    c.querySelectorAll('.header-anchor, .badge').forEach((n) => n.remove())
    return { title: (c.textContent || '').replace(/[\u200b#]/g, '').trim(), id: h.id }
  }).filter((h) => h.title)
  io?.disconnect()
  io = new IntersectionObserver((entries) => {
    const vis = entries.filter((e) => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0]
    if (vis) active.value = (vis.target as HTMLElement).id
  }, { rootMargin: '-110px 0px -65% 0px' })
  hs.forEach((h) => io!.observe(h))
}
onMounted(() => nextTick(() => setTimeout(collect, 60)))
watch(() => route.path, () => { active.value = ''; items.value = []; nextTick(() => setTimeout(collect, 120)) })
onBeforeUnmount(() => io?.disconnect())
</script>

<template>
  <nav v-if="show" class="ob" aria-label="On this page">
    <span class="ob-k">On this page</span>
    <ul>
      <li v-for="h in items" :key="h.id"><a :href="'#' + h.id" :class="{ on: active === h.id }" :aria-current="active === h.id ? 'location' : undefined">{{ h.title }}</a></li>
    </ul>
  </nav>
</template>

<style scoped>
.ob { position: sticky; top: 52px; z-index: 5; display: flex; align-items: center; gap: 14px; margin: 0 0 22px; padding: 10px 0; background: color-mix(in srgb, var(--vp-c-bg, #08090a) 88%, transparent); backdrop-filter: blur(10px); border-bottom: 1px solid var(--vp-c-divider, rgba(255, 255, 255, .08)); }
.ob-k { flex: none; font: 600 11px/1 var(--vp-font-family-mono, ui-monospace, monospace); letter-spacing: .12em; text-transform: uppercase; color: var(--vp-c-text-3, #8a8f98); }
.ob ul { display: flex; gap: 8px; margin: 0; padding: 0 0 2px; list-style: none; overflow-x: auto; scrollbar-width: none; -webkit-mask-image: linear-gradient(90deg, #000 94%, transparent); mask-image: linear-gradient(90deg, #000 94%, transparent); }
.ob ul::-webkit-scrollbar { display: none; }
.ob li { flex: none; margin: 0; }
.ob a { display: block; padding: 6px 12px; border: 1px solid var(--vp-c-divider, rgba(255, 255, 255, .1)); border-radius: 999px; font: 500 13px/1.1 var(--vp-font-family-mono, ui-monospace, monospace); color: var(--vp-c-text-2, #b4b8c0); text-decoration: none; white-space: nowrap; transition: color .15s, border-color .15s, background .15s; }
.ob a:hover { color: var(--vp-c-text-1, #fff); border-color: var(--vp-c-brand-1, #c6ff3d); }
.ob a.on { color: #0b0d10; background: var(--vp-c-brand-1, #c6ff3d); border-color: var(--vp-c-brand-1, #c6ff3d); }
@media (max-width: 959px) { .ob { top: 104px; } .ob-k { display: none; } }
@media (prefers-reduced-motion: reduce) { .ob a { transition: none; } }
</style>
