// laneshift logo: three lanes bend from vertical to horizontal (a lane shift); the middle one is the signal lane.
// Wordmark is drawn from strokes (no font needed), so it renders identically everywhere.
export const PAL = {
  dark: { fg: '#ececef', accent: '#c6ff3d', bg: '#08090a', mute: '#8a8f99' },
  light: { fg: '#0b0c0e', accent: '#3f6b00', bg: '#f3f3f0', mute: '#565a63' },
}
// mark: three isometric blocks. Two sit in a row, the third has shifted sideways into the next lane (and turned lime): an L / shift arrow.
// Flat three-tone cubes, no strokes, so it holds up at 16px.
const TONE = {
  dark: { n: ['#ececef', '#b9bdc5', '#8a8f99'], a: ['#c6ff3d', '#a3d62e', '#7da31f'] },
  light: { n: ['#3b3f46', '#23262b', '#0b0c0e'], a: ['#8bd400', '#5f9600', '#3f6b00'] },
}
const K0 = .8 // fits the 3-block shape into the 32 box
const cubeAt = (gx, gy, c, o = [1, 1, 1], e = 10, g = .07) => { const P = (a, b) => [(a - b) * .866 * e, (a + b) * .5 * e], f = n => +n.toFixed(2), pg = a => 'M' + a.map(p => `${f(p[0])} ${f(p[1])}`).join('L') + 'z'
  const [b0, b1, b2, b3] = [P(gx + g, gy + g), P(gx + 1 - g, gy + g), P(gx + 1 - g, gy + 1 - g), P(gx + g, gy + 1 - g)], up = p => [p[0], p[1] - e * .92], t = [b0, b1, b2, b3].map(up)
  return `<path d="${pg([t[3], t[2], b2, b3])}" fill="${c[1]}" fill-opacity="${o[1]}"/><path d="${pg([t[2], t[1], b1, b2])}" fill="${c[2]}" fill-opacity="${o[2]}"/><path d="${pg(t)}" fill="${c[0]}" fill-opacity="${o[0]}"/>` }
const fit = (k, x = 0, y = 0) => `translate(${f2(x + 16 - 4.3 * K0 * k)} ${f2(y + 16 - 7.9 * K0 * k)}) scale(${f2(K0 * k)})`
const f2 = n => +n.toFixed(2)
const MARK = [[0, 0, 'n'], [1, 0, 'n'], [2, 1, 'a']]
export const isoMark = (theme, { x = 0, y = 0, k = 1 } = {}) => { const T = TONE[theme]
  return `<g transform="${fit(k, x, y)}">${MARK.map(([a, b, c]) => cubeAt(a, b, T[c])).join('')}</g>` }
// currentColor flavour for pages: neutral blocks follow the text colour, the shifted block follows --signal-ink
export const isoMarkInline = (size = 22) => { const N = ['currentColor', 'currentColor', 'currentColor'], A = ['var(--signal-ink)', 'var(--signal-ink)', 'var(--signal-ink)']
  return `<svg width="${size}" height="${size}" viewBox="0 0 32 32" aria-hidden="true"><g transform="${fit(1)}">${cubeAt(0, 0, N, [1, .72, .46])}${cubeAt(1, 0, N, [1, .72, .46])}${cubeAt(2, 1, A, [1, .78, .56])}</g></svg>` }
const lanes = (c, a) => isoMark(c === PAL.dark.fg ? 'dark' : 'light')
export const mark = (c, a) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" role="img" aria-label="laneshift">${lanes(c, a)}</svg>`
export const markBg = (p, r = 6) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="${r}" fill="${p.bg}"/>${isoMark(p === PAL.dark ? 'dark' : 'light', { k: 1 })}</svg>`
// animated mark: the third block slides one lane over (ease, small thud), recolours, rests, then returns. CSS only, reduced-motion safe.
export const markAnimated = (theme = 'dark') => { const T = TONE[theme], bg = PAL[theme].bg
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" role="img" aria-label="laneshift"><style>.m{animation:mv 5s cubic-bezier(.6,0,.2,1) infinite}.s{animation:sh 5s ease-in-out infinite}.c1{animation:cl 5s steps(1) infinite}@keyframes mv{0%,15%{transform:none}38%{transform:translate(-8.66px,5px)}43%{transform:translate(-8.66px,2px)}48%,78%{transform:translate(-8.66px,5px)}92%,100%{transform:none}}@keyframes cl{0%,36%{opacity:1}37%,92%{opacity:0}}@media (prefers-reduced-motion:reduce){.m,.c1{animation:none}.c1{opacity:0}.m{transform:translate(-8.66px,5px)}}</style><rect width="32" height="32" rx="6" fill="${bg}"/><g transform="${fit(1)}">${cubeAt(0, 0, T.n)}${cubeAt(1, 0, T.n)}<g class="m">${cubeAt(2, 0, T.a)}<g class="c1">${cubeAt(2, 0, T.n)}</g></g></g></svg>` }

// letter strokes on a 20-high grid (baseline y=20, x-height top y=8, ascender y=0); advance listed per glyph
const G = {
  l: ['M1.3 0v20', 9], a: ['M12 8v12M12 14a6 6 0 1 0-12 0 6 6 0 0 0 12 0', 18],
  n: ['M1.3 8v12M1.3 14a5.4 6 0 0 1 10.8 0v6', 17.5], e: ['M0 14h12a6 6 0 1 0-1.76 4.24', 17.5],
  s: ['M11 9.5C10 8.3 8.4 8 6 8S1 9 1 11s2.4 2.6 5 3 5 1 5 3.2S9 20 6 20s-4.6-.4-5.6-1.8', 15.5],
  h: ['M1.3 0v20M1.3 14a5.4 6 0 0 1 10.8 0v6', 17.5], i: ['M1.3 8v12', 9], f: ['M3 20V6a4 4 0 0 1 4-4h4M0 8h9.5', 12.5], t: ['M3 1v14a4 4 0 0 0 4 4h4M0 8h9.5', 12.5],
}
const word = (txt, x0, fg, accent, sw = 2.6) => { let x = x0, out = ''
  ;[...txt].forEach((ch, i) => { const [d, adv] = G[ch], col = i >= 4 ? accent : fg
    out += `<path transform="translate(${x} 0)" d="${d}" stroke="${col}"/>`
    if (ch === 'i') out += `<rect x="${x - 0}" y="1" width="2.6" height="2.6" fill="${accent}" stroke="none"/>`
    x += adv })
  return [`<g fill="none" stroke-width="${sw}" stroke-linecap="butt" stroke-linejoin="miter">${out}</g>`, x] }
export function wordmark(p, { withMark = true } = {}) {
  const [w, end] = word('laneshift', withMark ? 36 : 0, p.fg, p.accent)
  const W = Math.ceil(end) + 2
  const m = withMark ? `<g transform="translate(-3 -5.5) scale(.95)">${isoMark(p === PAL.dark ? 'dark' : 'light')}</g>` : ''
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -6 ${W} 32" role="img" aria-label="laneshift">${m}<g transform="translate(0 0)">${w}</g></svg>`
}
export const wordmarkGroup = (p, x, y, s, withMark = true) => { // for embedding in OG art
  const [w, end] = word('laneshift', withMark ? 36 : 0, p.fg, p.accent)
  return { svg: `<g transform="translate(${x} ${y}) scale(${s})">${withMark ? `<g transform="translate(-3 -5.5) scale(.95)">${isoMark(p === PAL.dark ? 'dark' : 'light')}</g>` : ''}${w}</g>`, width: end * s } }
