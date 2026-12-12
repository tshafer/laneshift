<script setup lang="ts">
// Console chrome shared by every widget: window dots, filename title, live pill, reset, honest footer.
defineProps<{ title: string; note?: string; announce?: string; noReset?: boolean }>()
defineEmits<{ reset: [] }>()
</script>
<template>
  <section class="wg" :aria-label="title">
    <header class="wg-head">
      <span class="wg-dots" aria-hidden="true"><i /><i /><i /></span>
      <span class="wg-title">{{ title }}</span>
      <span class="wg-head-r">
        <slot name="head" />
        <button v-if="!noReset" type="button" class="wg-btn sm ghost" title="Reset" aria-label="Reset widget" @click="$emit('reset')">↺ reset</button>
        <span class="wg-live"><i />live</span>
      </span>
    </header>
    <div class="wg-body"><slot /></div>
    <footer class="wg-foot"><span><b>simulated in your browser</b>, same algorithm as the lanes{{ note ? ' · ' + note : '' }}</span><slot name="foot" /></footer>
    <div class="wg-sr" role="status" aria-live="polite">{{ announce }}</div>
  </section>
</template>
