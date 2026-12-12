// laneshift art for the marketing site: icon sprite refs, lane emblems. Source: scripts/art/build.mjs -> public/art
import rust from '../public/art/emblems/rust.svg?raw'
import go from '../public/art/emblems/go.svg?raw'
import php from '../public/art/emblems/php.svg?raw'
import './iso.css'
import './art.css'

export const emblem = { rust, go, php }
export const icon = (name, cls = '') => `<svg class="fi ${cls}" viewBox="0 0 24 24" width="24" height="24" aria-hidden="true"><use href="./art/icons.svg#ls-${name}"/></svg>`
// feature grid numbers (see ARCHITECTURE.md) -> icon names
export const FEATURE_ICON = { 1: 'route-map', 2: 'sessions', 3: 'auth', 4: 'csrf', 5: 'cache', 6: 'locks', 7: 'queue', 8: 'models', 9: 'shadow', 10: 'doctor', 11: 'sanctum', 12: 'rate-limit', 13: 'tracing', 14: 'bench', 15: 'suggest', 16: 'streaming', 18: 'flags', 19: 'compose' }
// mega-menu glyph keys -> icon names
export const NAV_ICON = { route: 'route-map', proxy: 'proxy', health: 'health', key: 'sessions', shield: 'sanctum', db: 'cache', gauge: 'rate-limit', flag: 'flags', queue: 'queue', models: 'models', term: 'scaffold', spark: 'suggest', layers: 'compose', doctor: 'doctor', trace: 'tracing', shadow: 'shadow', bench: 'bench', stream: 'streaming', book: 'logs', bolt: 'dev', nodes: 'proxy', code: 'helper-rust', swap: 'canary', warn: 'maintenance' }
const row = document.getElementById('lane-row')
if (row) row.innerHTML = ['rust', 'go', 'php'].map(k => `<span>${emblem[k]}${k}</span>`).join('')
