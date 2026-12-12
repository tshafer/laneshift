<script setup lang="ts">
// Editable code box: a transparent <textarea> over a highlighted <pre> (same font metrics, synced scroll).
// Tab indents (Esc, then Tab, leaves the box); JSON gets a format button and a wavy underline at the first syntax error.
import { computed, ref } from 'vue'
import { guess, highlightAny, jsonError, prettyJson, type Lang } from './highlight'
defineOptions({ inheritAttrs: false })  // id, rows, aria-*, @input go to the textarea
const props = defineProps<{ modelValue: string; lang?: string; label?: string; wrap?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()
const ta = ref<HTMLTextAreaElement>(), hlEl = ref<HTMLElement>(), erEl = ref<HTMLElement>()
const lang = computed<Lang>(() => guess(props.lang, props.modelValue))
const isJson = computed(() => lang.value === 'json')
const err = computed(() => {
  const t = props.modelValue, e = isJson.value && t.trim() ? jsonError(t) : null
  if (!e) return null
  const ln = t.slice(0, e.at).split('\n')
  return { ...e, line: ln.length, col: ln[ln.length - 1].length + 1 }
})
const html = computed(() => highlightAny(props.modelValue, lang.value) + '\n')
const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const under = computed(() => {
  const e = err.value; if (!e) return ''
  const t = props.modelValue, len = t[e.at] && t[e.at] !== '\n' ? 1 : 0
  return esc(t.slice(0, e.at)) + `<u>${len ? esc(t[e.at]) : ' '}</u>` + esc(t.slice(e.at + len)) + '\n'
})
const set = (v: string) => emit('update:modelValue', v)
function sync() { const t = ta.value!; for (const el of [hlEl.value, erEl.value]) if (el) { el.scrollTop = t.scrollTop; el.scrollLeft = t.scrollLeft } }
let esc1 = false
function key(e: KeyboardEvent) {
  const t = ta.value!
  if (e.key === 'Escape') { esc1 = true; return }
  if (e.key !== 'Tab' || e.ctrlKey || e.metaKey || e.altKey) { esc1 = false; return }
  if (esc1) { esc1 = false; return }  // Esc then Tab: let focus move on
  e.preventDefault()
  const { selectionStart: s, selectionEnd: en, value: v } = t
  if (s === en && !e.shiftKey) { t.setRangeText('  ', s, en, 'end'); return set(t.value) }
  const a = v.lastIndexOf('\n', s - 1) + 1, lines = v.slice(a, en).split('\n')
  const out = lines.map((l) => (e.shiftKey ? l.replace(/^ {1,2}/, '') : '  ' + l)).join('\n')
  t.setRangeText(out, a, en, 'preserve'); t.setSelectionRange(a, a + out.length); set(t.value)
}
const fmt = () => set(prettyJson(props.modelValue))
</script>
<template>
  <div class="wg-edit" :data-bad="err ? '' : undefined">
    <div v-if="isJson" class="wg-edit-bar">
      <span class="st" role="status" :class="err ? 'wg-bad' : 'wg-ok'">{{ err ? `line ${err.line}, col ${err.col}: ${err.msg}` : modelValue.trim() ? 'valid JSON' : 'JSON' }}</span>
      <button type="button" class="wg-btn sm" :disabled="!!err || !modelValue.trim()" title="Pretty-print the JSON (two spaces)" @click="fmt">format</button>
    </div>
    <div class="wg-edit-box" :class="{ soft: wrap }">
      <pre ref="hlEl" aria-hidden="true"><code v-html="html" /></pre>
      <pre v-if="err" ref="erEl" class="er" aria-hidden="true" v-html="under" />
      <textarea ref="ta" v-bind="$attrs" :value="modelValue" :aria-label="label" :aria-invalid="err ? 'true' : undefined" spellcheck="false" autocapitalize="off" autocomplete="off" :wrap="wrap ? 'soft' : 'off'" @input="set(($event.target as HTMLTextAreaElement).value)" @scroll="sync" @keydown="key" />
    </div>
  </div>
</template>
