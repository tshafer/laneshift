import { C, t, iso, cube, chip, ln, win, tx, dot } from './hlib.mjs'
import { wordmarkGroup, PAL } from './logo.mjs'
const solid = s => s.replace(/var\(--[a-z-]+,([^)]+)\)/g, '$1')
const FONT = "Menlo, 'JetBrains Mono', 'DejaVu Sans Mono', monospace"
const art = {
  home: () => cube(30, 100, 26, C.fg, { label: 'client' }) + ln('M70 130H140', C.mu) + iso(180, 92, 46, 46, 30, C.sig, { solid: true, label: 'proxy' }) +
    ['rust', 'go', 'php'].map((l, i) => { const y = [34, 130, 226][i], d = `M226 124C270 124 280 ${y} 320 ${y}H340`; return ln(d, C[l]) + cube(350, y - 24, 22, C[l], { solid: true }) }).join('') + chip(290, 34, '/search*', C.rust) + chip(296, 226, '*', C.php),
  docs: () => win(0, 20, 400, 230, 'docs / quick-start') + tx(16, 66, [['$ composer require dply-io/laneshift', C.fg], ['$ php artisan laneshift:install', C.fg], ['$ php artisan laneshift:doctor', C.fg], ['✓ config valid', C.sig], ['✓ lanes healthy', C.sig], ['✓ proxy rules in sync', C.sig]], 24) + chip(330, 270, '28 features', C.sig),
  demo: () => win(0, 10, 400, 250, '/__laneshift/console') + [['rust', C.rust, 250], ['go', C.go, 190], ['php', C.php, 90]].map(([l, c, w], i) => t(18, 68 + i * 56, l, { c, b: 1 }) + `<rect x="18" y="${78 + i * 56}" width="364" height="12" fill="none" stroke="#343840"/><rect x="18" y="${78 + i * 56}" width="${w}" height="12" fill="${c}" fill-opacity=".6"/>`).join('') + `<path d="M18 238l50-14 50 6 50-24 50 14 50-8 50-22 50 10 46-12" fill="none" stroke="${C.sig}" stroke-width="1.8"/>`,
}
const COPY = {
  home: { tag: 'laravel package', h: ['Keep Laravel.', 'Move the hot routes.'], sub: 'Serve selected routes from Rust or Go behind one domain.', url: 'github.com/dply-io/laneshift' },
  docs: { tag: 'documentation', h: ['Docs for the', 'lane contract.'], sub: 'Route map, sessions, cache, queues, shadow requests and more.', url: 'github.com/dply-io/laneshift' },
  demo: { tag: 'live demo', h: ['See a request', 'pick its lane.'], sub: 'A demo Laravel app with Rust and Go lanes, running behind the proxy.', url: 'github.com/dply-io/laneshift' },
}
export const og = k => { const c = COPY[k], p = PAL.dark, wm = wordmarkGroup(p, 70, 60, 1.7)
  return solid(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 630" width="1200" height="630" font-family="${FONT}" font-size="11"><defs><pattern id="g" width="30" height="30" patternUnits="userSpaceOnUse"><circle cx="1" cy="1" r="1.1" fill="#565c66" opacity=".5"/></pattern><radialGradient id="r" cx="80%" cy="75%" r="55%"><stop offset="0" stop-color="#c6ff3d" stop-opacity=".12"/><stop offset="1" stop-color="#c6ff3d" stop-opacity="0"/></radialGradient></defs>` +
    `<rect width="1200" height="630" fill="#08090a"/><rect width="1200" height="630" fill="url(#g)"/><rect width="1200" height="630" fill="url(#r)"/><rect x="24" y="24" width="1152" height="582" fill="none" stroke="#1f2226"/>` + wm.svg +
    `<g transform="translate(1130 66)"><rect x="-${c.tag.length * 11 + 32}" y="-22" width="${c.tag.length * 11 + 32}" height="40" rx="2" fill="none" stroke="#c6ff3d"/><text x="-16" y="4" text-anchor="end" font-size="18" fill="#c6ff3d">${c.tag}</text></g>` +
    `<text x="70" y="250" font-size="64" font-weight="700" fill="#ececef">${c.h[0]}</text><text x="70" y="326" font-size="64" font-weight="700" fill="#c6ff3d">${c.h[1]}</text>` +
    `<text x="70" y="394" font-size="22" fill="#8a8f99">${c.sub.length > 52 ? c.sub.slice(0, c.sub.lastIndexOf(' ', 52)) : c.sub}</text>${c.sub.length > 52 ? `<text x="70" y="424" font-size="22" fill="#8a8f99">${c.sub.slice(c.sub.lastIndexOf(' ', 52) + 1)}</text>` : ''}` +
    `<g font-size="22"><rect x="70" y="520" width="14" height="14" fill="#ff7a3d"/><rect x="92" y="520" width="14" height="14" fill="#2fd0e8"/><rect x="114" y="520" width="14" height="14" fill="#a78bfa"/><text x="148" y="533" fill="#8a8f99">${c.url}</text></g>` +
    `<g transform="translate(640 290) scale(1.4)">${art[k]()}</g></svg>`) }
