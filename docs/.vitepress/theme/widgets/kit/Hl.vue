<script setup lang="ts">
// Coloured inline text or block: <Hl lang="http" :text="..." /> (valid JSON is pretty-printed, lang is sniffed when omitted).
import { computed } from 'vue'
import { hl } from './highlight'
const props = defineProps<{ text: string; lang?: string; block?: boolean }>()
const html = computed(() => hl(String(props.text ?? ''), props.lang))
</script>
<template>
  <pre v-if="block" class="wg-hl" v-html="html" />
  <span v-else class="wg-hl" v-html="html" />
</template>
