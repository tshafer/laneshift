/* laneshift DEMO mega-menu: one renderer for the shared header (demo, docs) and the marketing site's nav.
   Data: demo-pages.json (generated from demo/config/demo-pages.php; the demo serves it live). Art: ../art/demo-iso.svg (scripts/art/demo-iso.mjs).
   Without JS or data the header keeps its plain "Demo" link to the hub. */
(() => {
  const me = document.currentScript, BASE = me ? new URL('.', me.src).href : '/shared/'
  const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]))
  const norm = p => p.replace(/\/+$/, '') || '/', pathOf = h => norm(h.split('#')[0].split('?')[0])
  let DATA
  const data = () => (DATA ||= fetch(BASE + 'demo-pages.json').then(r => { if (!r.ok) throw 0; return r.json() }))

  /* resolves once the styles apply: menu markup inserted before that paints unstyled (a full-page flash of the hero art) */
  let CSS_READY
  const css = () => (CSS_READY ||= Promise.all(['demo-menu.css', 'demo-iso.css'].map(f => new Promise(ok => { const l = document.createElement('link'); l.rel = 'stylesheet'; l.href = BASE + f; l.onload = l.onerror = ok; document.head.append(l) }))))
  /* the art sprite is only a parts bin: symbols are inlined (CSS inside <use> shadow trees cannot match the .iso ancestors) */
  const SYM = {}
  const sprite = async () => { if (Object.keys(SYM).length) return
    try { const t = await (await fetch(BASE + '../art/demo-iso.svg')).text(); for (const m of t.matchAll(/<symbol id="dmi-([^"]+)"[^>]*>([\s\S]*?)<\/symbol>/g)) SYM[m[1]] = m[2] } catch {} }

  /* the page the visitor is on: exact href/variant first, else the longest `match` prefix */
  const find = (pages, path) => { path = norm(path); let best, len = 0
    for (const p of pages) { if (p.nomatch) continue
      if ([p.href, ...Object.values(p.variants || {})].some(h => pathOf(h) === path)) return p
      for (const m of p.match || []) if ((path === m || path.startsWith(m + '/')) && m.length > len) { best = p; len = m.length } }
    return best }

  const chips = p => p.lanes.map(l => p.variants?.[l] ? `<a class="dm-chip ${l}" href="${p.variants[l]}">${l}</a>` : `<span class="dm-chip ${l}">${l}</span>`).join('')
  const ico = k => `<svg class="dm-ico iso" viewBox="0 0 64 54" aria-hidden="true"><g class="ic">${SYM[k] || ''}</g></svg>`
  const card = (p, cur, i) => `<div class="dm-card" style="--c:var(--lane-${p.lanes[0]});--i:${i}"><a class="dm-main" href="${p.href}"${cur === p ? ' aria-current="page"' : ''}>${ico(p.key)}<span><b>${esc(p.title)}</b><small>${esc(p.desc)}</small></span></a><span class="dm-chips">${chips(p)}</span></div>`

  /* panel body: featured diagram + grouped cards + lane switch / serve-everything footer */
  function inner(d, ctx = {}) {
    let i = 0
    const cols = d.groups.map(g => { const ps = d.pages.filter(p => p.group === g.key); return ps.length ? `<section class="dm-group" data-g="${g.key}"><p class="dm-label">${esc(g.label)}</p>${ps.map(p => card(p, ctx.cur, i++)).join('')}</section>` : '' }).join('')
    const sw = ctx.pills || ['php', 'rust', 'go'].map(l => ({ l, h: `/lane/${l}/shop` }))
    return `<div class="dm-in"><a class="dm-feat" href="/demo/home"><svg class="iso lh" viewBox="120 30 700 250" role="img" aria-label="Animated diagram: a request enters the proxy and fans out to the Rust, Go and PHP lanes">${SYM.hero || ''}</svg><b>Demo hub</b><small>${d.pages.length} live demos. Every page shows which lane answered it.</small><span class="dm-go">Open the hub <i aria-hidden="true">→</i></span></a><div class="dm-cols">${cols}</div></div>`
      + `<div class="dm-foot"><span class="dm-pills" role="group" aria-label="Render the shop with"><span class="dm-k">render the shop with</span>${sw.map(s => `<a class="pill ${s.l}" href="${s.h}"${s.cur ? ' aria-current="true"' : ''}>${s.l}</a>`).join('')}</span>`
      + (d.serveAll ? `<span class="dm-sa" role="group" aria-label="Serve everything with"><span class="dm-k">serve everything with</span>${['php', 'rust', 'go'].map(l => `<button type="button" class="pill ${l}" data-sa="${l}">${l}</button>`).join('')}<span class="dm-note" aria-live="polite"></span></span>` : '')
      + `<a class="dm-all" href="/demo/home">All demos <i aria-hidden="true">→</i></a></div>`
  }

  /* serve-everything pills (ARCHITECTURE section 29): state from the proxy, the write goes to PHP */
  function wireServeAll(root) {
    const box = root.querySelector('.dm-sa'); if (!box) return
    const pills = [...box.querySelectorAll('[data-sa]')], note = box.querySelector('.dm-note')
    const state = () => fetch('/__laneshift/fallback', { cache: 'no-store' }).then(r => { if (!r.ok) throw 0; return r.json() })
    const paint = s => pills.forEach(b => b.setAttribute('aria-pressed', String(b.dataset.sa === s.lane)))
    state().then(paint).catch(() => { box.hidden = true })
    pills.forEach(b => b.addEventListener('click', async () => {
      pills.forEach(p => (p.disabled = true)); note.textContent = 'switching…'
      try {
        const r = await fetch('/demo/serve-all', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-TOKEN': document.querySelector('meta[name=csrf-token]')?.content || '' }, body: JSON.stringify({ lane: b.dataset.sa }) })
        if (!r.ok) throw 0
        for (let n = 0; n < 20; n++) { const s = await state(); if (s.lane === b.dataset.sa) { paint(s); break } await new Promise(ok => setTimeout(ok, 250)) }
        location.reload()
      } catch { note.textContent = 'could not switch'; pills.forEach(p => (p.disabled = false)) }
    }))
  }

  function crumb(d, cur) {
    const i = d.pages.indexOf(cur), g = d.groups.find(x => x.key === cur.group), prev = d.pages[i - 1], next = d.pages[i + 1]
    const pn = (p, dir) => p ? `<a rel="${dir}" href="${p.href}" title="${dir === 'prev' ? 'Previous' : 'Next'} demo: ${esc(p.title)}  [${dir === 'prev' ? '[' : ']'}]">${dir === 'prev' ? '<i aria-hidden="true">←</i> ' : ''}<span>${esc(p.title)}</span>${dir === 'next' ? ' <i aria-hidden="true">→</i>' : ''}</a>` : `<span class="off" aria-hidden="true">${dir === 'prev' ? '←' : '→'}</span>`
    const el = document.createElement('nav'); el.className = 'dm-crumb'; el.setAttribute('aria-label', 'Breadcrumb')
    el.innerHTML = `<div class="dm-crumb-in"><ol><li><a href="/demo/home">Demo</a></li><li><a href="/demo/home#g-${g.key}">${esc(g.label)}</a></li><li aria-current="page">${esc(cur.title)}</li></ol><span class="dm-chips">${cur.lanes.map(l => `<span class="dm-chip ${l}">${l}</span>`).join('')}</span><span class="dm-pn">${pn(prev, 'prev')}${pn(next, 'next')}</span></div>`
    addEventListener('keydown', e => { if (e.metaKey || e.ctrlKey || e.altKey || /^(input|textarea|select)$/i.test(e.target.tagName) || e.target.isContentEditable) return
      const t = e.key === '[' ? prev : e.key === ']' ? next : null; if (t) location.href = t.href })
    return el
  }

  async function initHeader() {
    const hdr = document.getElementById('lsh'), a = hdr?.querySelector('.lsh-nav a[data-s="demo"]'); if (!a) return
    const noCrumb = () => document.body.classList.add('no-crumb') // gives back the space header.css holds for it
    let d; try { d = await data() } catch { return noCrumb() } // keep the plain link
    await Promise.all([css(), sprite()])
    const path = norm(location.pathname), cur = find(d.pages, path), onDemo = /^\/(demo|lane|login)/.test(path)
    const pills = (() => { const f = [...document.querySelectorAll('.statusbar .pills a')]; return f.length ? f.map(x => ({ l: x.dataset.lane, h: x.getAttribute('href'), cur: x.hasAttribute('aria-current') })) : null })()
    const btn = document.createElement('button'); btn.type = 'button'; btn.className = 'lsh-top'; btn.dataset.s = 'demo'
    btn.setAttribute('aria-expanded', 'false'); btn.setAttribute('aria-controls', 'dm-panel'); btn.setAttribute('aria-haspopup', 'true')
    btn.innerHTML = 'Demo<svg class="chev" viewBox="0 0 10 6" width="9" height="6" aria-hidden="true"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>'
    if (a.hasAttribute('aria-current') || onDemo) btn.setAttribute('aria-current', 'page')
    a.replaceWith(btn)
    const panel = document.createElement('div'); panel.className = 'dm-panel'; panel.id = 'dm-panel'; panel.setAttribute('role', 'region'); panel.setAttribute('aria-label', 'Demo pages')
    panel.innerHTML = `<button type="button" class="dm-x" aria-label="Close demo menu">Close ✕</button>` + inner(d, { cur, pills })
    const scrim = document.createElement('div'); scrim.className = 'dm-scrim'
    hdr.after(panel); hdr.after(scrim)
    if (cur && onDemo || cur && /^\/(shop|cart)/.test(path)) hdr.after(crumb(d, cur)); else noCrumb()
    wireServeAll(panel)

    const wide = matchMedia('(min-width:900px)'); let timer
    const links = () => [...panel.querySelectorAll('a[href], button:not(:disabled)')].filter(x => x.offsetParent !== null)
    const set = on => { panel.classList.toggle('open', on); scrim.classList.toggle('on', on); btn.setAttribute('aria-expanded', on); document.body.classList.toggle('dm-lock', on && !wide.matches); if (!on) delete btn.dataset.pin
      if (on) { const c = panel.querySelector('[aria-current="page"]'); if (c && !wide.matches) c.scrollIntoView({ block: 'center' }) } }
    const show = () => { clearTimeout(timer); set(true) }, hide = () => { clearTimeout(timer); set(false) }
    const later = (fn, ms) => { clearTimeout(timer); timer = setTimeout(fn, ms) }
    const near = [btn, panel]
    near.forEach(el => { el.addEventListener('pointerenter', e => { if (wide.matches && e.pointerType === 'mouse') later(show, 90) })
      el.addEventListener('pointerleave', e => { if (wide.matches && e.pointerType === 'mouse' && !btn.dataset.pin) later(hide, 180) }) })
    btn.addEventListener('click', () => { if (!panel.classList.contains('open')) { show(); btn.dataset.pin = 1 } else if (!btn.dataset.pin && wide.matches) btn.dataset.pin = 1; else hide() })
    btn.addEventListener('keydown', e => { if (e.key === 'ArrowDown') { e.preventDefault(); show(); links()[0]?.focus() } })
    panel.addEventListener('keydown', e => { const l = links(), i = l.indexOf(document.activeElement)
      if (e.key === 'ArrowDown' || e.key === 'ArrowRight') { e.preventDefault(); l[(i + 1) % l.length].focus() }
      else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') { e.preventDefault(); if (i <= 0) btn.focus(); else l[i - 1].focus() }
      else if (e.key === 'Home') { e.preventDefault(); l[0].focus() } else if (e.key === 'End') { e.preventDefault(); l.at(-1).focus() } })
    addEventListener('keydown', e => { if (e.key === 'Escape' && panel.classList.contains('open')) { hide(); btn.focus() } })
    document.addEventListener('focusin', e => { if (wide.matches && panel.classList.contains('open') && !btn.dataset.pin && !panel.contains(e.target) && e.target !== btn) hide() })
    document.addEventListener('pointerdown', e => { if (panel.classList.contains('open') && !panel.contains(e.target) && !btn.contains(e.target)) hide() })
    panel.addEventListener('click', e => { if (e.target.closest('.dm-x')) { hide(); btn.focus() } else if (e.target.closest('a')) hide() })
    wide.addEventListener('change', hide)
  }

  window.LSDemoMenu = { data, inner, find, css, sprite, wireServeAll, base: BASE }
  /* docs: Vue hydrates this header, so touch it only afterwards (Layout.vue sets ls-ready), else hydration mismatches and re-renders */
  const go = () => { const d = document.documentElement
    if (!document.getElementById('VPContent') || d.classList.contains('ls-ready')) return initHeader()
    new MutationObserver((_, o) => { if (d.classList.contains('ls-ready')) { o.disconnect(); initHeader() } }).observe(d, { attributeFilter: ['class'] }) }
  document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', go) : go()
})()
