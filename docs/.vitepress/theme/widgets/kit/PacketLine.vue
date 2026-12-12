<script setup lang="ts">
// A wire between two LaneBoxes inside .wg-flow. Bump `fire` to send a packet; `rev` flies right-to-left.
// Hidden under prefers-reduced-motion (the line still lights up when `on`).
defineProps<{ lane?: 'php' | 'rust' | 'go' | 'proxy' | 'redis' | 'db' | 'none'; on?: boolean; fire?: number; rev?: boolean; dash?: boolean; label?: string }>()
</script>
<template>
  <div class="wg-line" :class="{ on, rev, dash }" :data-lane="lane ?? 'proxy'" aria-hidden="true">
    <span v-if="label" class="wg-cap">{{ label }}</span>
    <span v-if="fire" :key="fire" class="wg-pkt" />
  </div>
</template>
