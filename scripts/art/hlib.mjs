// hero illustration kit: 960x320, console look. Colours are CSS vars with dark fallbacks; motion classes live in art.css.
export const C = { rust: 'var(--lane-rust,#ff7a3d)', go: 'var(--lane-go,#2fd0e8)', php: 'var(--lane-php,#a78bfa)', sig: 'var(--signal-ink,#c6ff3d)', fg: 'var(--foreground,#ececef)', mu: 'var(--muted-foreground,#8a8f99)', ed: 'var(--edge,#343840)', bad: 'var(--destructive,#ff6b5e)', warn: 'var(--warn,#ffb224)' }
const f = n => +n.toFixed(1)
const esc = s => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
export const t = (x, y, s, o = {}) => `<text x="${x}" y="${y}"${o.a ? ` text-anchor="${o.a}"` : ''} fill="${o.c || C.mu}"${o.b ? ' font-weight="700"' : ''}${o.s ? ` font-size="${o.s}"` : ''}>${esc(s)}</text>`
// isometric box: top vertex (x,y), a = edge down-right, b = edge down-left, z = height
export const iso = (x, y, a, b, z, c, { solid = false, label, lc } = {}) => {
  const w = .866, T = [x, y], R = [x + a * w, y + a / 2], L = [x - b * w, y + b / 2], B = [x + (a - b) * w, y + (a + b) / 2]
  const p = (...q) => q.map(v => `${f(v[0])} ${f(v[1])}`).join('L')
  const dz = v => [v[0], v[1] + z]
  return `<g style="color:${c}" stroke="currentColor" stroke-width="1.25" stroke-linejoin="round">` +
    `<path d="M${p(L, B, dz(B), dz(L))}z" fill="currentColor" fill-opacity="${solid ? .3 : .07}"/>` +
    `<path d="M${p(R, B, dz(B), dz(R))}z" fill="currentColor" fill-opacity="${solid ? .5 : .12}"/>` +
    `<path d="M${p(T, R, B, L)}z" fill="currentColor" fill-opacity="${solid ? .85 : .16}"/></g>` +
    (label ? t(x, y + (a + b) / 2 + z + 16, label, { a: 'middle', c: lc || c }) : '')
}
export const cube = (x, y, s, c, o = {}) => iso(x, y, s, s, s * .9, c, o)
export const chip = (x, y, s, c = C.fg, o = {}) => { const w = Math.max(28, s.length * 7.5 + 18)
  return `<g><rect x="${f(x - w / 2)}" y="${y - 11}" width="${f(w)}" height="22" rx="2" fill="var(--card,#0d0e10)" stroke="${c}" stroke-opacity="${o.dim ? .5 : 1}"${o.dash ? ' stroke-dasharray="3 3"' : ''}/>` +
    `<text x="${x}" y="${y + 4}" text-anchor="middle" fill="${o.tc || c}">${esc(s)}</text></g>` }
export const ln = (d, c = C.ed, cls = 'fl') => `<path d="${d}" fill="none" stroke="${c}" stroke-width="1.5" stroke-linecap="round" class="${cls}"/>`
export const pk = (d, c = C.sig, delay = 0, dur = 3.4) => `<circle r="3.5" fill="${c}" class="pk" style="offset-path:path('${d}');animation-delay:${delay}s;animation-duration:${dur}s"/>`
export const dot = (x, y, c = C.sig, r = 6, cls = 'pu') => `<g transform="translate(${x} ${y})"><circle r="${r + 5}" fill="${c}" fill-opacity=".12" class="${cls}"/><circle r="${r}" fill="var(--card,#0d0e10)" stroke="${c}" stroke-width="1.5"/><circle r="${r * .42}" fill="${c}"/></g>`
export const arrow = (x, y, a, c = C.ed) => `<path d="M-5-4L2 0-5 4" transform="translate(${x} ${y}) rotate(${a})" fill="none" stroke="${c}" stroke-width="1.5"/>`
export const win = (x, y, w, h, title, c = C.ed) => `<g><rect x="${x}" y="${y}" width="${w}" height="${h}" rx="2" fill="var(--card,#0d0e10)" stroke="${c}"/><path d="M${x} ${y + 22}h${w}" stroke="${c}"/><circle cx="${x + 12}" cy="${y + 11}" r="2.5" fill="${C.sig}"/>${t(x + 22, y + 15, title)}</g>`
export const tx = (x, y, lines, lh = 17) => lines.map((l, i) => t(x, y + i * lh, l[0], { c: l[1] || C.fg })).join('')
export const hero = (title, n, name, inner) => `<svg class="lh" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 320" role="img" aria-label="${title}" font-family="var(--font-mono,ui-monospace,Menlo,monospace)" font-size="12.5"><defs><pattern id="lhg" width="24" height="24" patternUnits="userSpaceOnUse"><circle cx="1" cy="1" r=".9" fill="var(--plus,#565c66)" opacity=".45"/></pattern></defs><rect width="960" height="320" fill="url(#lhg)"/>${t(28, 36, `§${n}`, { c: C.sig, b: 1 })}${t(60, 36, name)}${inner}</svg>`
export const lanes3 = (x, ys, labels = ['rust', 'go', 'php'], tops) => ['rust', 'go', 'php'].map((l, i) => cube(x, ys[i], 26, C[l], { solid: true }) + t(x + 34, ys[i] + 26, labels[i], { c: C[l], b: 1 })).join('')
