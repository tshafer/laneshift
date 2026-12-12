import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'laneshift',
  description: 'Serve selected Laravel routes from Rust or Go, behind one domain.',
  base: '/docs/',
  cleanUrls: true,
  appearance: 'dark',
  head: [
    ['link', { rel: 'icon', href: 'data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 18 18%22><rect width=%2218%22 height=%2218%22 fill=%22%2308090a%22/><path d=%22M2 3h6l4 6h4M2 9h6M2 15h6l4-6%22 fill=%22none%22 stroke=%22%23c6ff3d%22 stroke-width=%221.6%22/></svg>' }],
    ['script', {}, "try{var d=document.documentElement,t=localStorage.getItem('vitepress-theme-appearance');d.dataset.theme=(t==='light'||(t==='auto'&&matchMedia('(prefers-color-scheme: light)').matches))?'light':'dark'}catch(e){}"],
  ],
  themeConfig: {
    nav: [
      { text: 'Guide', link: '/quick-start' },
      { text: 'Reference', link: '/reference/commands' },
      { text: 'Playground', link: '/playground' },
    ],
    search: { provider: 'local' },
    sidebar: [
      { text: 'Start', items: [
        { text: 'Introduction', link: '/' },
        { text: 'Quick start', link: '/quick-start' },
        { text: 'Concepts', link: '/concepts' },
        { text: 'Playground', link: '/playground' },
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
<<<<<<< HEAD
<<<<<<< HEAD
        { text: '21. Canary rollout', link: '/features/canary' },
        { text: '22. Response cache', link: '/features/response-cache' },
        { text: '23. Live console', link: '/features/console' },
=======
        { text: 'laneshift:dev', link: '/features/dev' },
        { text: 'Helper libraries', link: '/features/helpers' },
>>>>>>> origin/tshafer/ws5-widgets-a
=======
        { text: '22. Response-cache tags', link: '/features/response-cache-tags' },
        { text: '28. Storage and uploads', link: '/features/storage' },
        { text: '28. Broadcasting', link: '/features/broadcasting' },
>>>>>>> origin/tshafer/ws4-go-b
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
