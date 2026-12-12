import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import Layout from './Layout.vue'
import RouteHero from './RouteHero.vue'
import BenchResults from './BenchResults.vue'
import './tokens.css'
import './console.css'

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component('RouteHero', RouteHero)
    app.component('BenchResults', BenchResults)
  },
} satisfies Theme
