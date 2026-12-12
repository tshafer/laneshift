import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'laneshift',
  description: 'Serve selected Laravel routes from Rust or Go, behind one domain.',
  base: '/docs/',
  cleanUrls: true,
  appearance: 'dark',
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/docs/art/favicon.svg' }],
    ['link', { rel: 'apple-touch-icon', href: '/docs/art/apple-touch-icon.png' }],
    ['meta', { property: 'og:image', content: '/docs/art/og-docs.png' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['script', {}, "try{var d=document.documentElement,t=localStorage.getItem('vitepress-theme-appearance');d.dataset.theme=(t==='light'||(t==='auto'&&matchMedia('(prefers-color-scheme: light)').matches))?'light':'dark'}catch(e){}"],
  ],
  themeConfig: {
    logo: { light: '/art/mark-light.svg', dark: '/art/mark-dark.svg', alt: 'laneshift' },
    nav: [
      { text: 'Guide', link: '/quick-start' },
      { text: 'Reference', link: '/reference/commands' },
    ],
    search: { provider: 'local' },
    sidebar: [
      { text: 'Start', items: [
        { text: 'Introduction', link: '/' },
        { text: 'Quick start', link: '/quick-start' },
        { text: 'Concepts', link: '/concepts' },
      ]},
      { text: 'Features', items: [
        { text: '1. Route map', link: '/features/route-map' },
        { text: '2. Lane scaffolding', link: '/features/scaffolding' },
        { text: '3. Sessions, auth, CSRF', link: '/features/sessions' },
        { text: '4. Proxy rules', link: '/features/proxy' },
        { text: '5. Health contract', link: '/features/health' },
        { text: '6. Cache and locks', link: '/features/cache' },
        { text: '7. Queue bridge', link: '/features/queue' },
        { text: '8. Model import', link: '/features/models' },
        { text: '9. Shadow requests', link: '/features/shadow' },
        { text: '10. Doctor', link: '/features/doctor' },
        { text: '11. Sanctum token auth', link: '/features/sanctum' },
        { text: '12. Shared rate limiting', link: '/features/rate-limit' },
        { text: '13. Tracing and JSON logs', link: '/features/tracing' },
        { text: '14. Benchmarks', link: '/features/bench' },
        { text: '15. make:lane and suggest', link: '/features/make-lane' },
        { text: '16. SSE and WebSocket', link: '/features/streaming' },
        { text: '18. Flags and maintenance', link: '/features/flags-maintenance' },
        { text: '19. Docker compose', link: '/features/compose' },
      ]},
      { text: 'Guides', items: [
        { text: 'Migration guide', link: '/migration' },
        { text: 'Compatibility & gotchas', link: '/compatibility' },
        { text: 'Troubleshooting', link: '/troubleshooting' },
      ]},
      { text: 'Reference', items: [
        { text: 'Commands', link: '/reference/commands' },
        { text: 'Rust API', link: '/reference/rust' },
        { text: 'Go API', link: '/reference/go' },
      ]},
    ],
    outline: [2, 3],
  },
})
