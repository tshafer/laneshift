import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import Layout from './Layout.vue'
import RouteHero from './RouteHero.vue'
import './tokens.css'
import './console.css'
import { registerWidgets } from './widgets/register'

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component('RouteHero', RouteHero)
    registerWidgets(app)
  },
} satisfies Theme
