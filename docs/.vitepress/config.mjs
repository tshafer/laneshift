import { defineConfig } from 'vitepress'
import fs from 'node:fs'
import path from 'node:path'

// AI-readable docs: every page's markdown source is published next to its HTML (/docs/features/cache.md), plus /docs/llms.txt (an index)
// and /docs/llms-full.txt (every page in one file), the llms.txt convention.
function publishMarkdown({ srcDir, outDir }) {
  const pages = []
  const walk = (d) => fs.readdirSync(d, { withFileTypes: true }).forEach((e) => {
    if (e.name.startsWith('.') || e.name === 'node_modules' || e.name === 'public') return
    const f = path.join(d, e.name)
    if (e.isDirectory()) return walk(f)
    if (!e.name.endsWith('.md')) return
    const rel = path.relative(srcDir, f), text = fs.readFileSync(f, 'utf8')
    const title = (text.match(/^#\s+(.+)$/m)?.[1] ?? rel).replace(/[`*_]/g, '')
    const first = text.replace(/^---[\s\S]*?---\n/, '').split('\n').find((l) => l.trim() && !l.startsWith('#') && !l.startsWith('<') && !l.startsWith(':::') && !l.startsWith('```')) ?? ''
    pages.push({ rel, title, desc: first.replace(/[`*_]/g, '').slice(0, 160), text })
    fs.mkdirSync(path.dirname(path.join(outDir, rel)), { recursive: true }); fs.writeFileSync(path.join(outDir, rel), text)
  })
  walk(srcDir)
  pages.sort((a, b) => (a.rel === 'index.md' ? -1 : b.rel === 'index.md' ? 1 : a.rel.localeCompare(b.rel)))
  const url = (rel) => `/docs/${rel}`
  fs.writeFileSync(path.join(outDir, 'llms.txt'), `# laneshift\n\n> Serve selected Laravel routes from Rust or Go behind one domain; the proxy shares sessions, auth, CSRF, cache, locks and queues with PHP.\n\nEvery page below is plain markdown. All pages in one file: /docs/llms-full.txt\n\n## Docs\n\n` + pages.map((p) => `- [${p.title}](${url(p.rel)})${p.desc ? ': ' + p.desc : ''}`).join('\n') + '\n')
  fs.writeFileSync(path.join(outDir, 'llms-full.txt'), pages.map((p) => `<!-- ${url(p.rel)} -->\n${p.text.trim()}\n`).join('\n---\n\n'))
}

export default defineConfig({
  buildEnd: publishMarkdown,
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
    ['link', { rel: 'stylesheet', href: '/shared/header.css' }],
    ['script', { src: '/shared/header.js', defer: '' }],
    ['script', {}, "try{var d=document.documentElement,t=localStorage.getItem('vitepress-theme-appearance');d.dataset.theme=(t==='light'||(t==='auto'&&matchMedia('(prefers-color-scheme: light)').matches))?'light':'dark'}catch(e){}"],
  ],
  themeConfig: {
    logo: { light: '/art/mark-light.svg', dark: '/art/mark-dark.svg', alt: 'laneshift' },
    nav: [
      { text: 'Guide', link: '/quick-start' },
      { text: 'Reference', link: '/reference/commands' },
      { text: 'Playground', link: '/playground' },
    ],
    search: { provider: 'local' },
    sidebar: [
      { text: 'Start', collapsed: false, items: [
        { text: 'Introduction', link: '/' },
        { text: 'Quick start', link: '/quick-start' },
        { text: 'Concepts', link: '/concepts' },
        { text: 'Playground', link: '/playground' },
      ]},
      { text: 'Features', collapsed: false, items: [
        { text: 'Routing and lanes', collapsed: true, items: [
          { text: '1. Route map', link: '/features/route-map' },
          { text: '2. Lane scaffolding', link: '/features/scaffolding' },
          { text: '4. Proxy rules', link: '/features/proxy' },
          { text: '5. Health contract', link: '/features/health' },
          { text: '10. Doctor', link: '/features/doctor' },
          { text: '15. make:lane and suggest', link: '/features/make-lane' },
          { text: '29. Fallback lane', link: '/features/fallback-lane' },
        ]},
        { text: 'Auth and state', collapsed: true, items: [
          { text: '3. Sessions, auth, CSRF', link: '/features/sessions' },
          { text: '11. Sanctum token auth', link: '/features/sanctum' },
          { text: '6. Cache and locks', link: '/features/cache' },
          { text: '7. Queue bridge', link: '/features/queue' },
          { text: '8. Model import', link: '/features/models' },
          { text: '12. Shared rate limiting', link: '/features/rate-limit' },
        ]},
        { text: 'Safety and migration', collapsed: true, items: [
          { text: '9. Shadow requests', link: '/features/shadow' },
          { text: '21. Canary rollout', link: '/features/canary' },
          { text: '18. Flags and maintenance', link: '/features/flags-maintenance' },
          { text: '19. Docker compose', link: '/features/compose' },
        ]},
        { text: 'Performance and observability', collapsed: true, items: [
          { text: '14. Benchmarks', link: '/features/bench' },
          { text: '13. Tracing and JSON logs', link: '/features/tracing' },
          { text: '22. Response cache', link: '/features/response-cache' },
          { text: '23. Live console', link: '/features/console' },
          { text: '16. SSE and WebSocket', link: '/features/streaming' },
        ]},
        { text: 'Security and data', collapsed: true, items: [
          { text: '24. Signed URLs', link: '/features/signed-urls' },
          { text: '25. Crypt and Hash', link: '/features/crypt-hash' },
          { text: '26. Validation', link: '/features/validation' },
          { text: '27. Resources and pagination', link: '/features/resources' },
          { text: '28. Storage and broadcasting', link: '/features/storage' },
        ]},
        { text: 'Frameworks', collapsed: true, items: [
          { text: '29. Inertia', link: '/features/inertia' },
          { text: '30. Livewire stays on PHP', link: '/features/livewire' },
          { text: '31. Contracts and lane attributes', link: '/features/contracts' },
        ]},
      ]},
      { text: 'Guides', collapsed: true, items: [
        { text: 'Migration guide', link: '/migration' },
        { text: 'Compatibility & gotchas', link: '/compatibility' },
        { text: 'Troubleshooting', link: '/troubleshooting' },
        { text: 'Roadmap ideas', link: '/ROADMAP-IDEAS' },
      ]},
      { text: 'Reference', collapsed: true, items: [
        { text: 'Commands', link: '/reference/commands' },
        { text: 'Rust API', link: '/reference/rust' },
        { text: 'Go API', link: '/reference/go' },
      ]},
    ],
    outline: false, // replaced by the sticky OutlineBar at the top of each page (theme/OutlineBar.vue)
  },
})
