<script setup lang="ts">
// doc-before slot: icon bar + hero illustration for the current page, chosen by map.ts. No match, no output.
import { computed } from 'vue'
import { useData, useRoute, withBase } from 'vitepress'
import { artFor, slugOf } from './art/map'

const heroes = import.meta.glob('./art/hero/*.svg', { query: '?raw', import: 'default', eager: true }) as Record<string, string>
const route = useRoute()
const { frontmatter } = useData()

const slug = computed(() => slugOf(route.path))
const art = computed(() => {
  const fm = frontmatter.value.art
  if (fm === false) return undefined
  return { ...(artFor(slug.value) || {}), ...(typeof fm === 'object' ? fm : {}) } as { icon?: string; hero?: string; kicker?: string }
})
const svg = computed(() => (art.value?.hero ? heroes[`./art/hero/${art.value.hero}.svg`] : undefined))
const sprite = withBase('/art/icons.svg')
</script>

<template>
  <div v-if="art && art.icon && svg" class="ls-art">
    <div class="ls-art-bar">
      <svg class="ls-ic" viewBox="0 0 24 24" aria-hidden="true"><use :href="`${sprite}#ls-${art.icon}`" /></svg>
      <span><b>{{ art.kicker || 'feature' }}</b> · {{ art.icon }}</span>
      <span class="ls-path">{{ slug }}</span>
    </div>
    <div class="ls-art-hero" tabindex="0" role="group" aria-label="Illustration, scrollable" v-html="svg" />
  </div>
</template>
