// /demo/home: filter the gallery by text and lane. "/" focuses the box, Esc clears it; the query lives in ?q= so a filtered view is shareable.
(() => {
  const q = document.getElementById('hub-q'); if (!q) return
  const cards = [...document.querySelectorAll('.hub-card')], groups = [...document.querySelectorAll('[data-group]')]
  const lanes = [...document.querySelectorAll('.hub-lanes button')], count = document.getElementById('hub-count'), none = document.getElementById('hub-none')
  let lane = ''
  const run = () => {
    const words = q.value.toLowerCase().split(/\s+/).filter(Boolean)
    let n = 0
    cards.forEach(c => { const ok = (!lane || c.dataset.lanes.split(' ').includes(lane)) && words.every(w => c.dataset.text.includes(w)); c.hidden = !ok; if (ok) { n++; c.classList.add('in') } })
    groups.forEach(g => (g.hidden = !g.querySelector('.hub-card:not([hidden])')))
    count.textContent = n === cards.length ? `${n} demos` : `${n} of ${cards.length} demos`
    none.hidden = n > 0
    const u = new URL(location); words.length ? u.searchParams.set('q', q.value.trim()) : u.searchParams.delete('q'); history.replaceState(null, '', u)
  }
  q.addEventListener('input', run)
  lanes.forEach(b => b.addEventListener('click', () => { lane = b.dataset.lane; lanes.forEach(x => x.setAttribute('aria-pressed', x === b)); run() }))
  addEventListener('keydown', e => {
    if (e.key === '/' && !e.metaKey && !e.ctrlKey && !e.altKey && !/^(INPUT|TEXTAREA|SELECT)$/.test(document.activeElement.tagName)) { e.preventDefault(); q.focus(); q.select() }
    else if (e.key === 'Escape' && document.activeElement === q && q.value) { q.value = ''; run() }
  })
  const init = new URL(location).searchParams.get('q'); if (init) { q.value = init; run() }
})()
