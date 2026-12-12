import { C, t, iso, cube, chip, ln, pk, dot, arrow, win, tx, hero, lanes3 } from './hlib.mjs'
const H = {}
const L3 = [52, 144, 236]

H['route-map'] = ['Route map: the first matching rule picks the lane, PHP is the fallback', '01', 'route map', () => {
  const fan = { rust: 'M500 168C580 168 600 76 690 76H770', go: 'M500 168H770', php: 'M500 168C580 168 600 260 690 260H770' }
  return cube(100, 140, 26, C.fg, { label: 'client' }) + ln('M140 168H372', C.mu) + arrow(372, 168, 0, C.mu) +
    iso(440, 128, 56, 56, 34, C.sig, { solid: true, label: 'proxy' }) +
    ['rust', 'go', 'php'].map(l => ln(fan[l], C[l]) + pk(fan[l], C[l], l === 'go' ? 1 : l === 'php' ? 2 : 0, 3.6)).join('') + pk('M140 168H372', C.fg, 0, 1.6) +
    chip(716, 76, '/search*', C.rust) + chip(660, 168, '/export/*', C.go) + chip(716, 260, 'everything else', C.php) + chip(250, 146, 'GET /search?q=lamp', C.mu, { dim: 1 }) + lanes3(800, L3)
}]

H.scaffolding = ['Lane scaffolding: one command writes a lane with health, maintenance and flags wired', '02', 'lane scaffolding', () => {
  const part = [[520, 72, 'health'], [610, 52, 'maintenance'], [740, 52, 'flags'], [830, 72, '/search*']]
  return win(40, 62, 300, 196, 'zsh') + tx(56, 104, [['$ laneshift:make:lane rust search', C.fg], ['✓ lanes/search/src/main.rs', C.sig], ['✓ GET /__laneshift/health', C.sig], ['✓ maintenance (§18)', C.sig], ['✓ flags (§18)', C.sig], ['✓ models from laneshift:models', C.sig], ['✓ config/laneshift.php wired', C.sig]], 22) +
    part.map(([x, y, l], i) => ln(`M${x} ${y + 36}C${x} 150 ${i < 2 ? 640 : 700} 130 ${i < 2 ? 640 : 700} 150`, C.rust) + pk(`M${x} ${y + 36}C${x} 150 ${i < 2 ? 640 : 700} 130 ${i < 2 ? 640 : 700} 150`, C.rust, i * .6, 3) + cube(x, y, 14, C.rust) + chip(x, y + 50, l, C.rust)).join('') +
    iso(660, 166, 70, 70, 30, C.rust, { solid: true, label: 'lanes/search' }) + ln('M340 200H590', C.sig) + arrow(590, 200, 0, C.sig) + pk('M340 200H590', C.sig, 0, 2.4)
}]

H.sessions = ['Sessions: the lane decrypts the Laravel cookie and reads the same session store', '03', 'shared sessions, auth, CSRF', () => {
  const xs = [110, 290, 470, 650, 830]
  const seg = i => `M${xs[i] + 62} 160H${xs[i + 1] - 62}`
  return chip(110, 160, 'eyJpdiI6IjQx…', C.mu) + t(110, 130, 'encrypted cookie', { a: 'middle' }) + dot(290, 160, C.sig, 9) + t(290, 130, 'APP_KEY', { a: 'middle', c: C.sig }) + t(290, 200, 'AES-CBC / GCM', { a: 'middle' }) +
    chip(470, 160, 'session_id', C.fg) + t(470, 130, 'decrypt', { a: 'middle' }) + cube(650, 134, 26, C.fg, { label: 'redis · database' }) + t(650, 108, 'serialize()', { a: 'middle' }) +
    chip(830, 120, 'user_id: 42', C.sig) + chip(830, 160, '_token ✓', C.sig) + chip(830, 200, 'get(key)', C.mu) +
    [0, 1, 2].map(i => ln(seg(i), C.ed) + arrow(xs[i + 1] - 62, 160, 0, C.ed) + pk(seg(i), C.sig, i * .7, 2.4)).join('') + ln('M712 160H752', C.ed) + arrow(752, 160, 0, C.ed) +
    chip(470, 262, 'login_web_<hash> → user id', C.mu, { dim: 1 })
}]

H.proxy = ['Proxy: routes by the map and adds identity headers; or emit Caddy, Nginx or Traefik rules', '04', 'proxy rules', () =>
  cube(90, 130, 26, C.fg, { label: 'client' }) + ln('M130 160H372', C.mu) + arrow(372, 160, 0, C.mu) + pk('M130 160H372', C.fg, 0, 1.8) +
  iso(440, 122, 56, 56, 34, C.sig, { solid: true, label: 'laneshift-proxy' }) + ln('M500 160H772', C.rust) + arrow(772, 160, 0, C.rust) + pk('M500 160H772', C.rust, .4, 2.4) +
  cube(800, 136, 26, C.rust, { solid: true }) + t(838, 168, 'rust', { c: C.rust, b: 1 }) +
  chip(640, 128, 'X-Laneshift-Lane: rust', C.rust) + chip(640, 192, 'X-Laneshift-Request-Id', C.fg, { dim: 1 }) + chip(640, 222, 'X-Forwarded-*', C.mu, { dim: 1 }) +
  chip(440, 48, 'config.json', C.sig, { dash: 1 }) + ln('M440 60V112', C.sig) + chip(200, 260, 'caddy', C.mu, { dash: 1 }) + chip(280, 260, 'nginx', C.mu, { dash: 1 }) + chip(364, 260, 'traefik', C.mu, { dash: 1 }) + t(60, 264, 'or emit rules for', { c: C.mu })]

H.health = ['Health contract: every lane answers GET /__laneshift/health', '05', 'health contract', () => {
  const ys = [70, 160, 250], ls = ['rust', 'go', 'php']
  return dot(90, 160, C.sig, 10) + t(90, 196, 'doctor · proxy', { a: 'middle' }) +
    ys.map((y, i) => { const c = C[ls[i]], d = `M104 160C180 160 190 ${y} 260 ${y}H400`
      return ln(d, c) + pk(d, c, i * .5, 2.8) + chip(470, y, 'GET /__laneshift/health', c, { dim: 1 }) + ln(`M540 ${y}H690`, c) + cube(720, y - 24, 26, c, { solid: true }) +
        t(760, y - 4, ls[i], { c, b: 1 }) + t(760, y + 12, `{"ok":true,"lane":"${ls[i]}"}`, {}) +
        `<path d="M560 ${y + 22}h30l6-12 10 24 8-12h40" fill="none" stroke="${c}" stroke-opacity=".7" class="hb"/>` }).join('')
}]

H.cache = ['Cache and locks: PHP and lanes read and write the same Redis keys', '06', 'cache and locks', () =>
  cube(110, 120, 26, C.php, { solid: true }) + t(110, 200, 'php', { a: 'middle', c: C.php, b: 1 }) +
  [0, 1, 2].map(i => iso(480, 130 + i * 18, 70, 70, 10, i === 1 ? C.sig : C.fg, { solid: i === 1 })).join('') + t(480, 262, 'redis', { a: 'middle' }) +
  chip(480, 62, 'laravel_cache:report:42', C.sig) + ln('M480 74V108', C.sig) +
  cube(830, 90, 22, C.rust, { solid: true }) + t(866, 118, 'rust', { c: C.rust, b: 1 }) + cube(830, 190, 22, C.go, { solid: true }) + t(866, 218, 'go', { c: C.go, b: 1 }) +
  ln('M150 150H390', C.php) + arrow(390, 150, 0, C.php) + pk('M150 150H390', C.php, 0, 2.4) + ln('M570 150C660 150 700 118 800 118', C.rust) + pk('M570 150C660 150 700 118 800 118', C.rust, .8, 2.6) + ln('M570 170C660 170 700 218 800 218', C.go) + pk('M570 170C660 170 700 218 800 218', C.go, 1.4, 2.6) +
  chip(250, 128, 'put · remember', C.mu, { dim: 1 }) + chip(700, 250, 'SET NX PX · lock owner token', C.sig, { dash: 1 }) + chip(250, 190, 'serialize() ⇄ serialize()', C.mu, { dim: 1 })]

H.queue = ['Queue bridge: Laravel-format jobs pushed and consumed by any lane', '07', 'queue bridge', () => {
  const belt = 'M200 150H680'
  return cube(100, 118, 26, C.php, { solid: true }) + t(100, 198, 'push', { a: 'middle', c: C.php }) + cube(840, 118, 26, C.rust, { solid: true }) + t(840, 198, 'work', { a: 'middle', c: C.rust }) +
    ln(belt, C.ed, 'ln') + [0, 1, 2, 3, 4].map(i => `<rect class="job" x="${240 + i * 90}" y="140" width="38" height="20" rx="2" fill="${C.sig}" fill-opacity=".16" stroke="${C.sig}" style="animation-delay:-${i * .7}s"/>`).join('') +
    t(440, 120, 'queues:default', { a: 'middle', c: C.sig }) + ln('M200 208H680', C.ed, 'fl') + t(440, 232, 'queues:default:delayed · zset', { a: 'middle' }) + chip(440, 268, 'RunLaneJob · data.lane = "rust"', C.mu, { dim: 1 }) +
    ln('M700 150H770', C.rust) + arrow(770, 150, 0, C.rust) + ln('M840 214V256', C.bad, 'fl') + chip(840, 270, 'failed_jobs', C.bad, { dash: 1 })
}]

H.models = ['Model import: Eloquent schema becomes Rust and Go structs', '08', 'model import', () =>
  [0, 1, 2].map(i => iso(120, 100 + i * 22, 90, 60, 10, i === 0 ? C.sig : C.fg, { solid: i === 0 })).join('') + t(120, 238, 'users · posts', { a: 'middle' }) + chip(120, 268, 'id · email · meta', C.mu, { dim: 1 }) +
  ln('M230 160H370', C.sig) + arrow(370, 160, 0, C.sig) + pk('M230 160H370', C.sig, 0, 2) + chip(300, 138, 'laneshift:models', C.sig) +
  `<g>${win(430, 52, 250, 100, 'models.rs', C.rust)}${tx(444, 96, [['struct User {', C.rust], ['  id: i64, email: String,', C.fg], ['  meta: serde_json::Value,', C.fg], ['}  // FromRow', C.mu]], 15)}</g>` +
  `<g>${win(430, 176, 250, 100, 'models.go', C.go)}${tx(444, 220, [['type User struct {', C.go], ['  ID    int64  `db:"id"`', C.fg], ['  Email string `json:"email"`', C.fg], ['}', C.mu]], 15)}</g>` +
  ln('M370 160C400 160 400 102 430 102', C.rust) + ln('M370 160C400 160 400 226 430 226', C.go) + chip(790, 102, 'datetime → chrono', C.mu, { dim: 1 }) + chip(790, 144, 'json → Value · RawMessage', C.mu, { dim: 1 }) + chip(790, 186, 'decimal → String', C.mu, { dim: 1 })]

H.shadow = ['Shadow requests: the lane answers, a sampled copy goes to PHP and the two are diffed', '09', 'shadow requests', () =>
  cube(80, 128, 24, C.fg, { label: 'client' }) + ln('M116 156H292', C.mu) + iso(340, 120, 48, 48, 30, C.sig, { solid: true, label: 'proxy' }) +
  ln('M392 150H600', C.rust) + pk('M392 150H600', C.rust, 0, 2.2) + cube(640, 122, 24, C.rust, { solid: true }) + t(676, 150, 'rust', { c: C.rust, b: 1 }) + t(640, 56, 'primary · user sees this', { a: 'middle', c: C.rust }) +
  ln('M370 190C370 250 500 250 600 250', C.php, 'fl') + pk('M370 190C370 250 500 250 600 250', C.php, .6, 3) + cube(640, 222, 24, C.php) + t(676, 250, 'php', { c: C.php, b: 1 }) + chip(480, 232, 'GET/HEAD · sampled', C.php, { dash: 1 }) +
  ln('M690 140C740 140 750 152 770 160', C.rust) + ln('M690 250C740 250 750 168 770 160', C.php) + dot(790, 160, C.sig, 9) + t(790, 196, 'diff', { a: 'middle', c: C.sig }) + ln('M800 152L850 112', C.sig, 'ln') +
  chip(880, 100, 'shadow.jsonl', C.sig, { dash: 1 }) + chip(830, 222, 'status · body · latency', C.mu, { dim: 1 })]

H.doctor = ['Doctor: audits config, keys, tables, lane health and proxy rules; non-zero exit on failure', '10', 'doctor', () => {
  const rows = [['config valid', 1], ['APP_KEY present', 1], ['session driver supported', 1], ['jobs · failed_jobs · sessions · migrations', 1], ['rust lane answers /__laneshift/health', 1], ['proxy rules in sync with route map', 0]]
  return win(40, 40, 520, 240, 'php artisan laneshift:doctor') + rows.map(([l, ok], i) => `<g class="ck" style="animation-delay:${i * .25}s">${t(60, 82 + i * 30, ok ? '✓' : '✗', { c: ok ? C.sig : C.bad, b: 1 })}${t(84, 82 + i * 30, l, { c: ok ? C.fg : C.bad })}</g>`).join('') +
    ln('M560 160H690', C.bad) + arrow(690, 160, 0, C.bad) + chip(780, 160, 'exit 1', C.bad) + chip(780, 214, 'CI stops here', C.mu, { dim: 1 }) + chip(780, 262, 'all pass → exit 0', C.sig, { dim: 1 }) + cube(780, 76, 22, C.sig, { solid: true })
}]

H.sanctum = ['Sanctum: Bearer id|secret is checked against personal_access_tokens, as Laravel does', '11', 'sanctum token auth', () =>
  chip(130, 90, 'Authorization: Bearer 7|a8f3c…', C.fg) + ln('M130 102V160H250', C.sig) + chip(310, 160, 'sha256(secret)', C.sig) + ln('M370 160H430', C.sig) + arrow(430, 160, 0, C.sig) + pk('M130 102V160H250', C.sig, 0, 2.6) +
  win(440, 70, 260, 180, 'personal_access_tokens') + tx(456, 114, [['id  abilities    expires_at', C.mu], ['6   ["*"]        —', C.mu], ['7   ["orders:read"]  —', C.sig], ['8   ["*"]        2026-01-01', C.mu]], 22) +
  `<rect x="448" y="123" width="244" height="24" fill="${C.sig}" fill-opacity=".1" class="pu"/>` + ln('M700 160H790', C.sig) +
  chip(850, 110, '200 abilities ok', C.sig) + chip(850, 160, '403 Invalid ability', C.warn) + chip(850, 210, '401 Unauthenticated', C.bad) + chip(220, 250, 'expired · wrong provider → reject', C.mu, { dim: 1 })]

H['rate-limit'] = ['Shared rate limiting: PHP, lanes and the proxy spend one Redis counter', '12', 'shared rate limiting', () =>
  ['php', 'rust', 'proxy'].map((l, i) => { const y = [60, 140, 220][i], c = l === 'proxy' ? C.sig : C[l], d = `M170 ${y + 24}C300 ${y + 24} 330 160 420 160`
    return cube(130, y, 22, c, { solid: true }) + t(130, y + 62, l, { a: 'middle', c }) + ln(d, c) + pk(d, c, i * .6, 2.4) }).join('') +
  iso(480, 112, 60, 60, 60, C.fg, {}) + `<rect x="446" y="${220 - 36}" width="68" height="36" fill="${C.sig}" fill-opacity=".22" class="fillup"/>` + t(480, 246, 'hits / decay', { a: 'middle' }) + chip(480, 62, '<prefix>sha1(|ip)', C.sig) +
  ln('M560 150H690', C.sig) + chip(780, 120, '200 · X-RateLimit-Remaining', C.sig) + ln('M560 180C620 190 650 220 690 220', C.bad) + chip(790, 220, '429 · Retry-After · Reset', C.bad) + chip(780, 270, 'key:timer · raw integers', C.mu, { dim: 1 })]

H.tracing = ['Tracing: one request id and traceparent follow the request through every hop', '13', 'tracing and JSON logs', () => {
  const rows = [['proxy', 140, 520, C.sig], ['rust', 220, 380, C.rust], ['redis', 300, 140, C.fg], ['go (client span)', 380, 200, C.go]]
  return chip(480, 64, '00-4bf92f35…-00f067aa…-01', C.sig) + rows.map(([n, x, w, c], i) => { const y = 100 + i * 36
    return t(130, y + 14, n, { a: 'end', c }) + `<rect x="${x + 20}" y="${y}" width="${w}" height="20" rx="2" fill="${c}" fill-opacity=".18" stroke="${c}" class="span" style="animation-delay:${i * .3}s"/>` + (i ? ln(`M${x + 20} ${y - 16}V${y}`, C.ed, 'ln') : '') }).join('') +
    chip(480, 272, '{"level":"info","lane":"rust","request_id":"…","trace_id":"4bf92f…"}', C.mu, { dim: 1 }) + t(940, 118, '→ OTLP/HTTP', { a: 'end', c: C.sig }) + t(940, 134, 'X-Laneshift-Request-Id', { a: 'end' })
}]

H.bench = ['Benchmarks: the same endpoint in every lane, measured through the proxy, never claimed', '14', 'benchmarks', () => {
  const cols = [['php', 250, C.php, [46, 28, 24]], ['rust', 450, C.rust, [24, 14, 12]], ['go', 650, C.go, [32, 18, 16]]]
  return `<path d="M170 250H800" stroke="${C.ed}"/>` + cols.map(([l, x, c, zs]) => { let y = 210, out = ''
    zs.forEach((z, i) => { y -= z; out = iso(x, y, 40, 40, z, c, { solid: i === 0 }) + out }); return out + t(x, 280, l, { a: 'middle', c, b: 1 }) }).join('') +
    chip(850, 120, 'p99', C.mu, { dim: 1 }) + chip(850, 160, 'p95', C.mu, { dim: 1 }) + chip(850, 200, 'p50', C.fg, { dim: 1 }) + chip(130, 90, 'laneshift-bench', C.sig) + ln('M130 102V150', C.sig) + chip(130, 170, 'results.json', C.sig, { dash: 1 }) + t(130, 206, 'machine · method', { a: 'middle' })
}]

export default H
