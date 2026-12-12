// Auto-registers every widget (widgets/*.vue) and kit component (widgets/kit/*.vue) globally by filename,
// so a docs page embeds one with  <WidgetName/>  and nobody edits a list. They are server-rendered (no <ClientOnly>,
// which pops them in after load): touch window/location/localStorage only in onMounted or behind a typeof check.
import type { App } from 'vue'
import './kit/widgets.css'

const mods = import.meta.glob(['./*.vue', './kit/*.vue'], { eager: true }) as Record<string, { default: any }>
export function registerWidgets(app: App) {
  for (const [p, m] of Object.entries(mods)) app.component(p.split('/').pop()!.replace('.vue', ''), m.default)
}
// gallery data: one meta/<WidgetName>.json per widget {title, feature, link, blurb}
export const widgetMeta = Object.entries(import.meta.glob('./meta/*.json', { eager: true }) as Record<string, { default: any }>)
  .map(([p, m]) => ({ name: p.split('/').pop()!.replace('.json', ''), ...m.default }))
