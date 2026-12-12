// concrete palettes for the isometric materials -> iso.css (generated). Mixed here so standalone SVG/PNG (no color-mix) matches the page.
const hx = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16))
export const mix = (a, b, k) => '#' + hx(a).map((v, i) => Math.round(v * (1 - k) + hx(b)[i] * k).toString(16).padStart(2, '0')).join('')
const THEMES = {
  dark: { lane: { rust: '#ff7a3d', go: '#2fd0e8', php: '#a78bfa' }, slab: ['#22262c', '#181b20', '#0f1114', '#3a3f47'], ground: ['#0f1114', '#0b0c0e', '#0d0f11', '#2a2f36'], grid: '#c6ff3d', gridA: .16, sh: 'rgba(0,0,0,.6)', lab: '#8a8f99', port: '#30353c', signal: '#c6ff3d', edge: .55, ink: '#08090a' },
  light: { lane: { rust: '#c2410c', go: '#0e7490', php: '#6d4fd6' }, slab: ['#fdfdfb', '#e6e3da', '#d2cfc5', '#b3b0a4'], ground: ['#f1efe8', '#e2dfd5', '#e9e6dd', '#cfcbbe'], grid: '#8f8b7c', gridA: .22, sh: 'rgba(86,68,30,.3)', lab: '#6b6a62', port: '#c4c1b5', signal: '#7cc000', edge: .5, ink: '#0b0c0e' },
}
function vars(t) {
  const T = THEMES[t], o = { '--sl-t': T.slab[0], '--sl-l': T.slab[1], '--sl-r': T.slab[2], '--sl-e': T.slab[3], '--pl-t': T.ground[0], '--pl-l': T.ground[1], '--pl-r': T.ground[2], '--pl-e': T.ground[3], '--gr': T.grid, '--grA': T.gridA, '--shc': T.sh, '--labn': T.lab, '--ptc': T.port, '--sig': T.signal }
  for (const [k, c] of Object.entries(T.lane)) {
    const dk = t === 'dark'
    Object.assign(o, { [`--${k}-t`]: mix(c, '#ffffff', dk ? .16 : .1), [`--${k}-l`]: mix(c, '#000000', dk ? .34 : .22), [`--${k}-r`]: mix(c, '#000000', dk ? .56 : .42), [`--${k}-e`]: mix(c, '#000000', .62), [`--${k}-i`]: mix(c, '#000000', dk ? .12 : .06), [`--${k}-lab`]: mix(c, '#000000', .78) })
  }
  return Object.entries(o).map(([k, v]) => `${k}:${v}`).join(';')
}
export const isoCss = (standalone) => {
  const rules = `
.iso .l-none{--t:var(--sl-t);--l:var(--sl-l);--r:var(--sl-r);--e:var(--sl-e);--i:var(--sl-t);--lab:var(--labn)}
.iso .l-php{--t:var(--php-t);--l:var(--php-l);--r:var(--php-r);--e:var(--php-e);--i:var(--php-i);--lab:var(--php-lab)}
.iso .l-rust{--t:var(--rust-t);--l:var(--rust-l);--r:var(--rust-r);--e:var(--rust-e);--i:var(--rust-i);--lab:var(--rust-lab)}
.iso .l-go{--t:var(--go-t);--l:var(--go-l);--r:var(--go-r);--e:var(--go-e);--i:var(--go-i);--lab:var(--go-lab)}
.iso .ft{fill:var(--t)}.iso .fl{fill:var(--l)}.iso .fr{fill:var(--r)}.iso .fi{fill:var(--i);stroke:var(--e);stroke-width:.8;stroke-opacity:.7}
.iso .ed,.iso .bv{fill:none;stroke:var(--e);stroke-width:1;stroke-linejoin:round}.iso .bv{stroke-width:.8;stroke-opacity:.8}
.iso .l-go .fl,.iso .l-go .fr{fill-opacity:.78}.iso .l-go .ft{fill-opacity:.62}
.iso .wr{fill:none;stroke:#fff;stroke-opacity:.38;stroke-width:.9;stroke-linejoin:round}
.iso .gloss{fill:#fff;fill-opacity:.3}.iso .gloss2{fill:#fff;fill-opacity:.16}.iso .l-go .gloss{fill-opacity:.22}
.iso .sh{fill:var(--shc);stroke:var(--shc);stroke-width:5;stroke-linejoin:round;opacity:.55}
.iso .rc{fill:var(--pl-t);stroke:var(--pl-e);stroke-width:1}
.iso .lb{fill:var(--lab);font-family:var(--font-mono,ui-monospace,Menlo,monospace);font-weight:600;letter-spacing:0}
.iso .pt{fill:var(--ptc);stroke:var(--e);stroke-width:.6}.iso .pt.on{fill:var(--sig);stroke:none}
.iso .pl{fill:var(--pl-t)}.iso .pl-l{fill:var(--pl-l)}.iso .pl-r{fill:var(--pl-r)}.iso .pl-e{fill:none;stroke:var(--pl-e);stroke-width:1}
.iso .gr{fill:none;stroke:var(--gr);stroke-opacity:var(--grA);stroke-width:1}
.lh .rail{fill:none;stroke:var(--edge,#343840);stroke-width:1.5;stroke-dasharray:2 7;stroke-linecap:round}
.lh .rail.rust{stroke:var(--lane-rust,#ff7a3d)}.lh .rail.go{stroke:var(--lane-go,#2fd0e8)}.lh .rail.php{stroke:var(--lane-php,#a78bfa)}.lh .rail.bad{stroke:var(--destructive,#ff6b5e)}.lh .rail.dash{stroke-dasharray:6 6}
.lh .k1{fill:var(--signal-ink,#c6ff3d);font-weight:700}.lh .k2{fill:var(--muted-foreground,#8a8f99)}
.iso .sig .lb{fill:var(--sig)}.iso .sig .ed{stroke:var(--sig);stroke-opacity:.75}
.iso .bad .pt{fill:var(--destructive,#ff6b5e)}.iso .bad .ed{stroke:var(--destructive,#ff6b5e);stroke-opacity:.8}.iso .bad .lb{fill:var(--destructive,#ff6b5e)}
.lh .pkt{offset-distance:50%;offset-rotate:0deg}
.iso .tile{transform-box:fill-box}
@media (prefers-reduced-motion:no-preference){
.lh .rail{animation:iso-dash 1.8s linear infinite}
.lh .pkt{offset-distance:0%;opacity:0;animation:iso-pk 3.6s linear infinite}
.iso .pt.on{animation:iso-port 2.6s ease-in-out infinite}
.iso .drop{animation:iso-drop 5.2s cubic-bezier(.2,.8,.2,1) infinite;animation-delay:calc(var(--n,0)*.32s)}
.iso .rise .bd{animation:iso-rise 4.4s cubic-bezier(.3,.7,.2,1) infinite}.iso .rise .sh{animation:iso-sh 4.4s ease-in-out infinite}
.iso .mv.rollback{animation:iso-mv 7s cubic-bezier(.5,0,.2,1) infinite}
.iso .span{animation:iso-span 5s cubic-bezier(.2,.8,.2,1) infinite;animation-delay:calc(var(--n,0)*.3s)}
.iso .seal .bd{animation:iso-rise 3.6s ease-in-out infinite}
.iso .wrap .ft{animation:iso-glass 4s ease-in-out infinite}
.lh .flipg{animation:iso-flip 4s steps(1) infinite}.lh .flipg.f2{animation-delay:-2s}
}
@keyframes iso-dash{to{stroke-dashoffset:-18}}
@keyframes iso-pk{0%{offset-distance:0%;opacity:0}8%{opacity:1}92%{opacity:1}100%{offset-distance:100%;opacity:0}}
@keyframes iso-port{0%,100%{opacity:1}50%{opacity:.45}}
@keyframes iso-drop{0%{transform:translateY(-36px);opacity:0}9%{transform:translateY(3px);opacity:1}13%,72%{transform:none;opacity:1}90%,100%{transform:translateY(0);opacity:0}}
@keyframes iso-rise{0%,12%{transform:none}30%,62%{transform:translateY(-10px)}80%,100%{transform:none}}
@keyframes iso-sh{0%,12%,80%,100%{opacity:.55}30%,62%{opacity:.25}}
@keyframes iso-mv{0%,18%{transform:none}38%,64%{transform:translate(var(--dx),var(--dy))}70%{transform:translate(var(--dx),var(--dy)) translateY(-6px)}78%{transform:translate(var(--dx),var(--dy))}100%{transform:none}}
@keyframes iso-span{0%{transform:translate(-40px,-23px);opacity:0}20%,80%{transform:none;opacity:1}100%{opacity:0}}
@keyframes iso-glass{0%,100%{fill-opacity:.62}50%{fill-opacity:.4}}
@keyframes iso-flip{0%{opacity:1}50%{opacity:0}}`
  const themed = standalone ? `.iso{${vars(standalone)}}` : `.iso{${vars('dark')}}\n:root[data-theme=light] .iso{${vars('light')}}\n@media (prefers-color-scheme:light){:root:not([data-theme=dark]) .iso{${vars('light')}}}`
  return themed + rules
}
