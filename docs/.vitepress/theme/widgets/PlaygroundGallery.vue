<script setup lang="ts">
import { withBase } from 'vitepress'
import { widgetMeta } from './register'
const items = [...widgetMeta].sort((a: any, b: any) => parseInt(a.feature) - parseInt(b.feature) || a.title.localeCompare(b.title))
</script>
<template>
  <div class="pg-grid">
    <a v-for="w in items" :key="w.name" class="pg-card" :href="withBase(w.link)">
      <img :src="withBase('/widget-shots/' + w.name + '.png')" :alt="w.title + ' screenshot'" loading="lazy" width="640" height="400" />
      <span class="pg-meta"><span class="pg-feat">{{ w.feature }}</span><b>{{ w.title }}</b><span class="pg-blurb">{{ w.blurb }}</span></span>
    </a>
  </div>
</template>
<style>
.pg-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 14px; margin: 24px 0; }
.vp-doc a.pg-card { display: flex; flex-direction: column; border: 1px solid var(--edge); border-radius: 2px; background: var(--card); color: var(--foreground); text-decoration: none; overflow: hidden; transition: border-color .15s, box-shadow .15s; background-image: none; }
.vp-doc a.pg-card:hover { border-color: var(--signal-ink); box-shadow: var(--glow); }
.pg-card img { width: 100%; aspect-ratio: 8 / 5; object-fit: cover; object-position: top; border-bottom: 1px solid var(--border); background: var(--background); margin: 0; }
.pg-meta { display: grid; gap: 3px; padding: 10px 12px 12px; }
.pg-feat { font: 500 10.5px var(--font-mono); letter-spacing: .1em; text-transform: uppercase; color: var(--signal-ink); }
.pg-meta b { font-size: 14px; } .pg-blurb { font-size: 12.5px; color: var(--muted-foreground); line-height: 1.4; }
</style>
