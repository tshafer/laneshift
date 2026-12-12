/* laneshift shared header: the markup is server-rendered in each app (works without JS). This only marks the current section. */
(() => {
  // custom dropdowns for every <select> (shared/select.js + select.css, imported by header.css); the docs use widgets/kit/Select.vue instead
  if (!window.__lsSelect && !document.querySelector('script[src$="select.js"]')) { window.__lsSelect = 1; const s = document.createElement('script'); s.src = new URL('select.js', document.currentScript?.src || location.origin + '/shared/header.js').href; document.head.append(s) }
  // the per-visitor lane switch and "who answered" badge, its own file (lane-switch.js)
  const lsw = document.createElement('script'); lsw.src = new URL('lane-switch.js', document.currentScript?.src || location.origin + '/shared/header.js').href; document.head.append(lsw)
  const nav = document.querySelector('#lsh .lsh-nav'); if (!nav) return
  const section = () => { const p = location.pathname
    if (p.startsWith('/docs')) return 'docs'
    if (p.startsWith('/shop') || p.startsWith('/cart')) return 'shop'
    if (/^\/(demo|lane|login)/.test(p)) return 'demo'
    return location.hash === '#features' ? 'features' : p === '/' || p.startsWith('/site') ? 'home' : '' }
  const mark = () => nav.querySelectorAll('a[data-s]').forEach(a => a.dataset.s === section() ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'))
  mark(); addEventListener('hashchange', mark)
  // the DEMO mega-menu + breadcrumb (demo-menu.js); without it the Demo link goes to the hub
  if (nav.querySelector('a[data-s="demo"]')) { const s = document.createElement('script'); s.src = new URL('demo-menu.js', document.currentScript?.src || location.origin + '/shared/header.js').href; document.head.append(s) }
})()
