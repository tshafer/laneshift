<script setup lang="ts">
// The shared laneshift header (site/public/shared/header.css|js). Search and theme drive VitePress's own.
import { useData } from 'vitepress'
import { onMounted } from 'vue'
const { isDark } = useData()
// header.js and demo-menu.js edit this header's DOM, so they load after hydration (a deferred head script races it: random hydration mismatches)
onMounted(() => { if (document.querySelector('script[data-lsh]')) return; const s = document.createElement('script'); s.src = '/shared/header.js'; s.dataset.lsh = ''; document.head.append(s) })
const search = () => document.querySelector<HTMLElement>('.VPNavBarSearch button')?.click()
</script>

<template>
  <header id="lsh" class="lsh vp-raw"><div class="lsh-in">
    <a class="lsh-brand" href="/" title="laneshift home" aria-label="laneshift home"><svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 3h6l4 6h4M2 9h6M2 15h6l4-6"/></svg><span>laneshift</span></a>
    <nav class="lsh-nav" aria-label="laneshift">
      <a data-s="home" href="/">Home</a><a data-s="features" href="/#features">Features</a><a data-s="docs" href="/docs/" aria-current="page">Docs</a><a data-s="demo" href="/demo/home">Demo</a><a data-s="shop" href="/shop">Shop</a><a class="lsh-gh-m" href="https://github.com/dply-io/laneshift">GitHub ↗</a>
    </nav>
    <span class="lsh-sp"></span>
    <span class="lsh-tools">
      <button class="lsh-btn lsh-search" type="button" aria-label="Search docs" @click="search"><svg width="14" height="14" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><circle cx="9" cy="9" r="6"/><path d="M14 14l4 4"/></svg><span>Search</span><kbd>⌘K</kbd></button>
      <button class="lsh-btn" type="button" aria-label="Toggle light or dark theme" title="Toggle theme" @click="isDark = !isDark"><span aria-hidden="true">◐</span></button>
    </span>
    <a class="lsh-gh" href="https://github.com/dply-io/laneshift">GitHub ↗</a>
  </div></header>
</template>
