import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import Layout from './Layout.vue'
import RouteHero from './RouteHero.vue'
import BenchResults from './BenchResults.vue'
import IconGallery from './IconGallery.vue'
import IsoShowcase from './IsoShowcase.vue'
import './tokens.css'
import './console.css'
import { registerWidgets } from './widgets/register'
import './shared-header.css'
import './art/iso.css'
import './art/art.css'
import './art/sidebar.gen.css'

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component('RouteHero', RouteHero)
    registerWidgets(app)
    app.component('BenchResults', BenchResults)
    app.component('IconGallery', IconGallery)
    app.component('IsoShowcase', IsoShowcase)
  },
} satisfies Theme
