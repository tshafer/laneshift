// laneshift logo: three lanes bend from vertical to horizontal (a lane shift); the middle one is the signal lane.
// Wordmark is drawn from strokes (no font needed), so it renders identically everywhere.
export const PAL = {
  dark: { fg: '#ececef', accent: '#c6ff3d', bg: '#08090a', mute: '#8a8f99' },
  light: { fg: '#0b0c0e', accent: '#3f6b00', bg: '#f3f3f0', mute: '#565a63' },
}
const lanes = (c, a, w = 3) => `<g fill="none" stroke-width="${w}" stroke-linejoin="miter">` +
  `<path d="M6 3v17l6 6h16" stroke="${c}"/><path d="M13 3v10l6 6h9" stroke="${a}"/><path d="M20 3v3l6 6h2" stroke="${c}" stroke-opacity=".55"/></g>`
export const mark = (c, a) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" role="img" aria-label="laneshift">${lanes(c, a)}</svg>`
export const markBg = (p, r = 6) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="${r}" fill="${p.bg}"/>${lanes(p.fg, p.accent, 3).replace('<g ', '<g transform="translate(3.2 3.2) scale(.8)" ')}</svg>`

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
  const [w, end] = word('laneshift', withMark ? 34 : 0, p.fg, p.accent)
  const W = Math.ceil(end) + 2
  const m = withMark ? `<g transform="translate(0 -2) scale(.75)">${lanes(p.fg, p.accent, 3.4)}</g>` : ''
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -2 ${W} 24" role="img" aria-label="laneshift">${m}<g transform="translate(0 0)">${w}</g></svg>`
}
export const wordmarkGroup = (p, x, y, s, withMark = true) => { // for embedding in OG art
  const [w, end] = word('laneshift', withMark ? 34 : 0, p.fg, p.accent)
  return { svg: `<g transform="translate(${x} ${y}) scale(${s})">${withMark ? `<g transform="translate(0 -2) scale(.75)">${lanes(p.fg, p.accent, 3.4)}</g>` : ''}${w}</g>`, width: end * s } }
