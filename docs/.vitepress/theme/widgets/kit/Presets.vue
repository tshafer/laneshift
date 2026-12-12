<script setup lang="ts">
// Preset buttons. v-model = active id (optional); `pick` fires with the item.
defineProps<{ items: { id: string; label: string; hint?: string }[]; modelValue?: string; label?: string }>()
defineEmits<{ 'update:modelValue': [string]; pick: [{ id: string; label: string }] }>()
</script>
<template>
  <div class="wg-presets" role="group" :aria-label="label || 'Presets'">
    <span class="wg-label">{{ label || 'presets' }}</span>
    <button v-for="p in items" :key="p.id" type="button" class="wg-btn sm" :aria-pressed="modelValue === p.id" :title="p.hint" @click="$emit('update:modelValue', p.id); $emit('pick', p)">{{ p.label }}</button>
    <slot />
  </div>
</template>
