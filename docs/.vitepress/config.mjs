import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'laneshift',
  description: 'Serve selected Laravel routes from Rust or Go, behind one domain.',
  base: '/docs/',
  cleanUrls: true,
  themeConfig: {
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
