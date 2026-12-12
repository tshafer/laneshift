<script setup lang="ts">
defineProps<{ lane: 'php' | 'rust' | 'go' | 'proxy' | 'redis' | 'db' | 'none' }>()
</script>
<template><span class="wg-pill" :data-lane="lane"><slot>{{ lane }}</slot></span></template>
