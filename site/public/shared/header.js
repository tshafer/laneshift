/* laneshift shared header: the markup is server-rendered in each app (works without JS). This only marks the current section. */
(() => {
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
