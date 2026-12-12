<script setup lang="ts">
defineProps<{ lane: 'php' | 'rust' | 'go' | 'proxy' | 'redis' | 'db' | 'none'; title?: string; sub?: string; on?: boolean; off?: boolean }>()
</script>
<template>
  <div class="wg-box" :class="{ on, off }" :data-lane="lane">
    <b>{{ title ?? lane }}</b><span v-if="sub" class="wg-sub">{{ sub }}</span><slot />
  </div>
</template>
