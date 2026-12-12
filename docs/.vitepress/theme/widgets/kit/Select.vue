<script lang="ts">
// Custom dropdown for the widgets (the vanilla twin is site/public/shared/select.js; both use shared/select.css).
// Drop-in for <select v-model>: write <Select v-model="x"><option>..</option><option v-for ...></Select>.
// Options are read from the default slot, so :value, v-for and disabled work as on a native select.
import { Comment, Fragment, Teleport, Text, defineComponent, h, nextTick, onBeforeUnmount, ref, type VNode } from 'vue'
import '../../../../../site/public/shared/select.css'

type Opt = { value: any; label: string; disabled: boolean }
const text = (c: any): string => typeof c === 'string' ? c : Array.isArray(c) ? c.map(text).join('') : c?.children != null ? text(c.children) : ''
const flat = (vs: VNode[] = [], out: Opt[] = []): Opt[] => {
  for (const v of vs) {
    if (v.type === Comment) continue
    if (v.type === Fragment) flat(v.children as VNode[], out)
    else if (v.type === 'option') { const label = text(v.children).trim(), p = v.props || {}; out.push({ value: p.value ?? label, label, disabled: p.disabled != null && p.disabled !== false }) }
    else if (v.type === Text) continue
  }
  return out
}
const LANES = ['php', 'rust', 'go']
let uid = 0

export default defineComponent({
  name: 'Select',
  inheritAttrs: false,
  props: { modelValue: { default: '' } },
  emits: ['update:modelValue', 'change'],
  setup(props, { slots, attrs, emit }) {
    const id = 'lsv' + ++uid
    const open = ref(false), act = ref(0), pos = ref({ left: 0, top: 'auto', bottom: 'auto', min: 0, max: 280, up: false })
    const btn = ref<HTMLElement>(), pop = ref<HTMLElement>()
    let list: Opt[] = [], typed = '', typedAt = 0
    const sel = () => list.findIndex(o => String(o.value) === String(props.modelValue))
    const lane = (o?: Opt) => o && (LANES.includes(String(o.value)) ? String(o.value) : LANES.includes(o.label) ? o.label : undefined)

    const place = () => {
      const b = btn.value; if (!b) return
      const r = b.getBoundingClientRect(), below = innerHeight - r.bottom - 8, above = r.top - 8
      const h = Math.min((pop.value?.scrollHeight ?? list.length * 30 + 10) + 2, 280), up = h > below && above > below
      pos.value = { left: Math.max(8, Math.min(r.left, innerWidth - (pop.value?.offsetWidth ?? r.width) - 8)), top: up ? 'auto' : r.bottom + 4 + 'px', bottom: up ? innerHeight - r.top + 4 + 'px' : 'auto', min: r.width, max: Math.min(280, up ? above : below), up }
    }
    const onDoc = (e: Event) => { const t = e.target as Node; if (!btn.value?.contains(t) && !pop.value?.contains(t)) hide() }
    const onScroll = (e: Event) => { if (!pop.value?.contains(e.target as Node)) place() }
    const show = () => {
      if (open.value || attrs.disabled != null && attrs.disabled !== false) return
      act.value = Math.max(0, sel()); open.value = true; place()
      document.addEventListener('pointerdown', onDoc, true); addEventListener('resize', place); addEventListener('scroll', onScroll, true)
      nextTick(() => { place(); scrollAct() })
    }
    const hide = () => { if (!open.value) return; open.value = false; document.removeEventListener('pointerdown', onDoc, true); removeEventListener('resize', place); removeEventListener('scroll', onScroll, true) }
    onBeforeUnmount(hide)
    const scrollAct = () => pop.value?.children[act.value]?.scrollIntoView({ block: 'nearest' })
    const move = (to: number, dir: number) => { const n = list.length; for (let k = 0; k < n; k++) { const i = (((to + k * dir) % n) + n) % n; if (!list[i].disabled) { act.value = i; break } } nextTick(scrollAct) }
    const pick = (i: number) => {
      const o = list[i]; if (!o || o.disabled) return
      const ch = i !== sel(); hide(); btn.value?.focus()
      if (ch) { emit('update:modelValue', o.value); emit('change', o.value) }
    }
    const typeahead = (e: KeyboardEvent) => {
      if (e.key.length !== 1 || e.ctrlKey || e.metaKey || e.altKey) return
      const now = Date.now(); typed = (now - typedAt > 700 ? '' : typed) + e.key.toLowerCase(); typedAt = now
      const from = open.value ? act.value : sel(), hit = list.map((_, i) => (from + (typed.length > 1 ? 0 : 1) + i) % list.length).find(i => !list[i].disabled && list[i].label.toLowerCase().startsWith(typed))
      if (hit != null) open.value ? (act.value = hit, nextTick(scrollAct)) : pick(hit)
    }
    const key = (e: KeyboardEvent) => {
      const k = e.key, n = list.length
      if (k === 'Tab') return hide()
      if (k === 'Escape') { if (open.value) { e.preventDefault(); e.stopPropagation(); hide() } return }
      if (['ArrowDown', 'ArrowUp', 'Home', 'End', 'Enter', ' '].includes(k)) e.preventDefault()
      if (!open.value) { if (k === 'ArrowDown' || k === 'ArrowUp' || k === 'Enter' || k === ' ') show(); else if (k === 'Home' || k === 'End') pick(k === 'Home' ? 0 : n - 1); else typeahead(e); return }
      if (k === 'ArrowDown') move(act.value + 1, 1); else if (k === 'ArrowUp') move(act.value - 1, -1)
      else if (k === 'Home') move(0, 1); else if (k === 'End') move(n - 1, -1)
      else if (k === 'Enter' || k === ' ') pick(act.value); else typeahead(e)
    }

    return () => {
      list = flat(slots.default?.())
      const cur = list[sel()], { class: cls, style, ...rest } = attrs as any
      const popup = h('ul', {
        ref: pop, id, role: 'listbox', 'aria-labelledby': id + '-b', class: ['ls-pop', pos.value.up && 'up'],
        style: { left: pos.value.left + 'px', top: pos.value.top, bottom: pos.value.bottom, minWidth: pos.value.min + 'px', maxHeight: pos.value.max + 'px' },
        onClick: (e: Event) => e.preventDefault(), // a popup inside a <label> must not re-click the button
      }, list.map((o, i) => h('li', {
        id: id + '-' + i, role: 'option', class: ['ls-opt', i === act.value && 'act'], 'aria-selected': i === sel(), 'aria-disabled': o.disabled || undefined, 'data-lane': lane(o),
        onClick: () => pick(i), onPointermove: () => { if (!o.disabled && act.value !== i) act.value = i },
      }, [h('span', o.label)])))
      return h('span', { class: ['ls-sel', cls], style }, [
        h('button', {
          ...rest, ref: btn, id: rest.id ?? id + '-b', type: 'button', class: 'ls-btn', role: 'combobox', 'aria-haspopup': 'listbox', 'aria-expanded': open.value, 'aria-controls': id,
          'aria-activedescendant': open.value ? id + '-' + act.value : undefined,
          onClick: () => open.value ? hide() : show(), onKeydown: key,
        }, [h('span', { class: 'ls-txt', 'data-lane': lane(cur) }, cur?.label ?? '')]),
        open.value ? h(Teleport, { to: 'body' }, [popup]) : null,
      ])
    }
  },
})
</script>
