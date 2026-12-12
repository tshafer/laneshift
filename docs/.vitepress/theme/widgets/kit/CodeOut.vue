<script setup lang="ts">
// Code panel with optional lane-coloured tabs and a copy button. `tabs` overrides `code`.
import { computed, ref } from 'vue'
import { copy } from './util'
import { format, guess, highlightAny } from './highlight'
const props = defineProps<{ lang?: string; code?: string; file?: string; tabs?: { id: string; label: string; lane?: string; code: string }[]; modelValue?: string; copyLabel?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()
const inner = ref(props.tabs?.[0]?.id ?? '')
const cur = computed(() => props.modelValue ?? inner.value)
const text = computed(() => (props.tabs ? (props.tabs.find((t) => t.id === cur.value) ?? props.tabs[0])?.code : props.code) ?? '')
const curTab = computed(() => props.tabs?.find((t) => t.id === cur.value) ?? props.tabs?.[0])
const lang = computed(() => guess(props.lang ?? curTab.value?.lane ?? curTab.value?.id ?? props.file, text.value))
const shown = computed(() => format(text.value, lang.value))
const html = computed(() => highlightAny(shown.value, lang.value))
const done = ref('')
const pick = (id: string) => { inner.value = id; emit('update:modelValue', id) }
async function doCopy() { done.value = (await copy(shown.value)) ? 'copied' : 'press ⌘C'; setTimeout(() => (done.value = ''), 1600) }
function key(e: KeyboardEvent) {
  const t = props.tabs; if (!t) return
  const i = t.findIndex((x) => x.id === cur.value), d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
  if (d) { pick(t[(i + d + t.length) % t.length].id); e.preventDefault() }
}
</script>
<template>
  <div class="wg-code">
    <div class="wg-code-bar">
      <div v-if="tabs" role="tablist" style="display:flex" @keydown="key">
        <button v-for="t in tabs" :key="t.id" type="button" role="tab" class="wg-tab" :data-lane="t.lane" :aria-selected="t.id === cur" :tabindex="t.id === cur ? 0 : -1" @click="pick(t.id)">{{ t.label }}</button>
      </div>
      <span v-else class="wg-file">{{ file }}</span>
      <button type="button" class="wg-btn sm" @click="doCopy">{{ done || copyLabel || 'copy' }}</button>
    </div>
    <pre tabindex="0"><code v-html="html" /></pre>
  </div>
</template>
