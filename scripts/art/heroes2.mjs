import { C, t, iso, cube, chip, ln, pk, dot, arrow, win, tx } from './hlib.mjs'
const H = {}
const seal = (x, y, c) => { const pts = Array.from({ length: 24 }, (_, i) => { const a = i * Math.PI / 12, r = i % 2 ? 24 : 29; return `${(x + Math.cos(a) * r).toFixed(1)},${(y + Math.sin(a) * r).toFixed(1)}` }).join(' ')
  return `<g class="sealg"><polygon points="${pts}" fill="${c}" fill-opacity=".2" stroke="${c}" stroke-width="1.5"/><circle cx="${x}" cy="${y}" r="17" fill="none" stroke="${c}" stroke-opacity=".7"/><path d="M${x - 7} ${y}l5 5 9-10" fill="none" stroke="${c}" stroke-width="2.2"/></g>` }

H['make-lane'] = ['make:lane and suggest: rank routes worth moving, then scaffold the lane', '15', 'make:lane and suggest', () =>
  chip(120, 60, 'laneshift:suggest', C.sig) + win(40, 84, 400, 176, 'ranked routes') + [['1', '/search', 'safe', 'value'], ['2', '/export/csv', 'safe', ''], ['3', '/checkout', '', ''], ].map(([n, p, a, b], i) => t(56, 130 + i * 40, n, { c: C.mu }) + t(76, 130 + i * 40, p) + (a ? chip(300, 126 + i * 40, 'safe', C.sig) : chip(300, 126 + i * 40, 'writes', C.bad, { dim: 1 })) + (b ? chip(372, 126 + i * 40, 'value', C.warn) : '')).join('') +
  ln('M440 170H560', C.sig) + arrow(560, 170, 0, C.sig) + pk('M440 170H560', C.sig, 0, 2.2) + chip(500, 148, 'pick the top row', C.mu, { dim: 1 }) +
  chip(740, 80, 'make:lane rust search --route=/search*', C.fg) + ln('M740 92V130', C.rust) + iso(740, 134, 60, 60, 30, C.rust, { solid: true, label: 'lanes/search' }) + chip(740, 280, 'also writes health, flags, models', C.mu, { dim: 1 })]

H.streaming = ['Streaming: SSE is flushed per write and a single WebSocket upgrade is tunnelled', '16', 'SSE and WebSocket', () => {
  const chunks = [0, 1, 2, 3, 4, 5].map(i => `<rect class="chunk" x="${210 + i * 46}" y="72" width="30" height="14" rx="2" fill="${C.go}" fill-opacity=".25" stroke="${C.go}" style="animation-delay:-${i * .5}s"/>`).join('')
  return cube(90, 54, 22, C.go, { solid: true }) + t(90, 122, 'lane', { a: 'middle', c: C.go }) + chunks + chip(400, 112, 'text/event-stream · X-Accel-Buffering: no', C.go, { dim: 1 }) + iso(640, 52, 40, 40, 24, C.sig, { solid: true }) + t(640, 138, 'flush per write', { a: 'middle', c: C.sig }) + ln('M700 80H840', C.go) + cube(870, 56, 20, C.fg) + t(870, 120, 'browser', { a: 'middle' }) +
    ln('M60 230H880', C.php, 'ln') + `<rect x="150" y="214" width="660" height="32" rx="16" fill="none" stroke="${C.php}" stroke-opacity=".5"/>` + ln('M180 230H780', C.php) + arrow(790, 230, 0, C.php) + arrow(170, 230, 180, C.php) + pk('M180 230H780', C.php, 0, 2.8) + pk('M780 230H180', C.sig, 1.2, 2.8) + chip(480, 280, '101 Switching Protocols · bytes piped both ways', C.php, { dim: 1 }) + t(60, 200, 'Upgrade: websocket', { c: C.php })
}]

H['flags-maintenance'] = ['Flags and maintenance: shared percentage rollouts and one down switch', '18', 'flags and maintenance', () =>
  win(40, 50, 420, 220, 'checkout_v2') + `<rect x="64" y="94" width="42" height="22" rx="11" fill="${C.sig}" fill-opacity=".2" stroke="${C.sig}"/><circle class="knob" cx="95" cy="105" r="7" fill="${C.sig}"/>` + t(118, 109, 'enabled') +
  `<rect x="64" y="140" width="372" height="10" rx="2" fill="none" stroke="${C.ed}"/><rect x="64" y="140" width="93" height="10" rx="2" fill="${C.sig}" fill-opacity=".5" class="fillbar"/>` + t(64, 172, '25%', { c: C.sig }) + t(436, 172, 'percentage', { a: 'end' }) +
  chip(250, 210, 'crc32("checkout_v2:42") % 100 < 25', C.mu, { dim: 1 }) + chip(130, 246, 'users', C.mu, { dim: 1 }) + chip(210, 246, 'lanes: rust', C.rust, { dim: 1 }) +
  win(520, 50, 400, 220, 'php artisan down') + chip(720, 114, 'storage/framework/down', C.warn, { dash: 1 }) + ln('M720 126V160', C.warn) + chip(720, 182, '503 · Retry-After · Refresh', C.warn) + chip(640, 232, '/<secret> → cookie', C.mu, { dim: 1 }) + chip(814, 232, 'except paths pass', C.mu, { dim: 1 })]

H.compose = ['Docker compose: PHP, Rust, Go and the proxy on one generated network', '19', 'docker compose', () => {
  const b = [['proxy', 150, C.sig], ['php', 340, C.php], ['rust', 530, C.rust], ['go', 720, C.go]]
  return `<path d="M60 236H900" stroke="${C.ed}" class="fl" fill="none" stroke-width="1.5" stroke-linecap="round"/>` + t(60, 262, 'laneshift network', {}) +
    b.map(([n, x, c]) => iso(x, 96, 54, 54, 40, c, { solid: n === 'proxy', label: n }) + ln(`M${x} 218V236`, c, 'ln')).join('') + [150, 340, 530, 720].map((x, i) => pk(`M${x} 218V236`, b[i][2], i * .4, 2.2)).join('') +
    chip(480, 44, 'docker-compose.laneshift.yml', C.sig, { dash: 1 }) + chip(840, 150, 'REDIS_URL', C.mu, { dim: 1 }) + chip(840, 180, 'HOST=0.0.0.0', C.mu, { dim: 1 }) + chip(840, 210, './storage:ro', C.mu, { dim: 1 }) + chip(480, 292, 'docker/{php,rust,go,proxy}.Dockerfile', C.mu, { dim: 1 })
}]

H.canary = ['Canary: a share of traffic goes to the new lane; breaching the error budget rolls it back', '21', 'canary rollout', () => {
  const st = 'M360 160C440 160 440 90 520 90H700', ca = 'M360 160C440 160 440 230 520 230H700'
  return `<g>${[0, 1, 2, 3, 4, 5, 6].map(i => `<rect class="chunk" x="${70 + i * 40}" y="152" width="24" height="16" rx="2" fill="${C.sig}" fill-opacity=".2" stroke="${C.sig}" style="animation-delay:-${i * .45}s"/>`).join('')}</g>` +
    dot(360, 160, C.sig, 9) + t(360, 196, 'sticky: session', { a: 'middle' }) + ln(st, C.php) + ln(ca, C.rust) + pk(st, C.php, 0, 2.4) + pk(st, C.php, .8, 2.4) + pk(ca, C.rust, .4, 2.4) +
    cube(730, 66, 22, C.php, { solid: true }) + t(768, 98, 'stable 70%', { c: C.php, b: 1 }) + cube(730, 206, 22, C.rust, { solid: true }) + t(768, 238, 'canary 30%', { c: C.rust, b: 1 }) +
    `<path d="M730 256C700 312 380 312 360 212" fill="none" stroke="${C.bad}" stroke-dasharray="4 4" class="fl"/>` + arrow(360, 214, -90, C.bad) + chip(540, 296, 'errors > max → percent = 0', C.bad) + chip(480, 56, 'bucket = crc32(key) % 100 < 30', C.mu, { dim: 1 }) + chip(180, 224, 'X-Laneshift-Canary', C.mu, { dim: 1 })
}]

H['response-cache'] = ['Response cache: layered entries, HIT or MISS at the edge, invalidated by tag', '22', 'response cache', () =>
  [0, 1, 2, 3].map(i => iso(420, 60 + i * 30, 70, 70, 14, i === 0 ? C.sig : C.fg, { solid: i === 0 })).join('') + t(420, 268, 'rcache entries · EX ttl', { a: 'middle' }) +
  cube(90, 120, 24, C.fg, { label: 'client' }) + ln('M126 150H300', C.mu) + pk('M126 150H300', C.fg, 0, 1.8) + chip(215, 128, 'GET /products', C.mu, { dim: 1 }) +
  [[95, 'HIT', C.sig], [125, 'MISS', C.warn], [155, 'STALE', C.mu], [185, 'BYPASS', C.mu]].map(([y, l, c]) => ln(`M486 ${y}H570`, c, 'ln') + chip(600, y, l, c, { dim: l === 'STALE' || l === 'BYPASS' })).join('') +
  ln('M640 125H780', C.warn) + cube(810, 101, 22, C.rust, { solid: true }) + t(850, 131, 'lane', { c: C.rust }) + chip(790, 200, 'X-Laneshift-Cache-Tags: products', C.mu, { dim: 1 }) +
  `<path d="M300 60h240" class="sweep" stroke="${C.bad}" stroke-width="2" fill="none"/>` + chip(215, 60, 'forgetTag("products")', C.bad)]

H.console = ['Live console: per-lane rates and percentiles streamed over SSE', '23', 'live console', () =>
  win(40, 44, 600, 236, '/__laneshift/console') + `<path class="spark" d="M60 220l40-20 40 10 40-50 40 30 40-20 40 10 40-60 40 30 40-10 40-20 40 40 40-10" fill="none" stroke="${C.sig}" stroke-width="1.8"/>` +
  `<path d="M60 236l40-8 40 4 40-14 40 8 40-6 40 2 40-18 40 8 40-4 40-6 40 12 40-4" fill="none" stroke="${C.mu}" stroke-width="1.2"/>` + t(60, 90, 'p50 · p95 · p99', {}) + t(620, 70, '1 s', { a: 'end', c: C.sig }) +
  [['rust', C.rust, 150], ['go', C.go, 110], ['php', C.php, 60]].map(([l, c, w], i) => t(690, 80 + i * 56, l, { c, b: 1 }) + `<rect x="690" y="${90 + i * 56}" width="220" height="10" fill="none" stroke="${C.ed}"/><rect class="fillbar" x="690" y="${90 + i * 56}" width="${w}" height="10" fill="${c}" fill-opacity=".55" style="animation-delay:${i * .4}s"/>`).join('') +
  chip(800, 250, 'loopback · or Bearer console.token', C.mu, { dim: 1 })]

H['signed-urls'] = ['Signed URLs: an HMAC of the full URL with APP_KEY, optionally with an expiry', '24', 'signed urls', () =>
  `<rect x="40" y="86" width="880" height="44" rx="2" fill="var(--card,#0d0e10)" stroke="${C.ed}"/>` + t(60, 113, 'https://app.test/invoices/42', { c: C.fg }) + t(290, 113, '?expires=1735689600', { c: C.warn }) + t(450, 113, '&signature=9f2a7c1e…', { c: C.sig }) +
  ln('M300 130V196', C.warn) + chip(300, 214, 'expires: temporary', C.warn, { dim: 1 }) + ln('M520 130V164', C.sig) + seal(520, 196, C.sig) + t(520, 250, 'hmac_sha256(url, APP_KEY)', { a: 'middle', c: C.sig }) +
  chip(730, 190, 'valid ✓', C.sig) + chip(730, 224, 'Expired', C.warn) + chip(730, 258, 'Invalid', C.bad) + ln('M552 196H690M690 190V258M690 190h8M690 224h8M690 258h8', C.ed, 'ln') + chip(140, 260, 'relative: path + query only', C.mu, { dim: 1 })]

H['crypt-hash'] = ['Crypt and Hash: Laravel-compatible encrypt, decrypt, bcrypt and argon2id', '25', 'crypt and hash', () =>
  chip(100, 90, '"secret"', C.fg) + ln('M150 90H260', C.sig) + pk('M150 90H260', C.sig, 0, 2) + iso(310, 56, 40, 40, 28, C.sig, { solid: true, label: 'AES-256' }) + ln('M360 90H500', C.sig) + arrow(500, 90, 0, C.sig) +
  win(510, 56, 300, 100, 'payload (base64 json)') + tx(526, 100, [['{"iv":"…","value":"…",', C.fg], [' "mac":"…","tag":"…"}', C.fg], ['CBC + HMAC-SHA256  or  GCM', C.mu]], 18) +
  chip(100, 232, 'plain password', C.fg) + ln('M170 232H300', C.go) + pk('M170 232H300', C.go, .5, 2) + iso(340, 202, 36, 36, 26, C.go, { solid: true }) + ln('M392 232H540', C.go) + ln('M700 232H714', C.ed, 'ln') + chip(620, 232, '$2y$12$Kp9…', C.go) + chip(780, 232, '$argon2id$v=19…', C.php) + chip(700, 272, 'check · needs_rehash', C.mu, { dim: 1 })]

H.validation = ['Validation: Laravel rules in, Laravel 422 shape out', '26', 'validation', () =>
  win(40, 60, 230, 160, 'input') + tx(56, 104, [['{', C.mu], ['  "email": "",', C.fg], ['  "age": "x",', C.fg], ['  "items": [{…}]', C.fg], ['}', C.mu]], 17) +
  [['required', 360], ['email', 440], ['integer', 520]].map(([r, x], i) => `<path d="M${x} 100v120" stroke="${C.sig}" stroke-opacity=".5"/>` + t(x, 90, r, { a: 'middle', c: C.sig })).join('') + ln('M270 160H360M360 160H600', C.sig) + pk('M270 150H600', C.sig, 0, 2.4) +
  ln('M600 160H640', C.ed) + win(650, 60, 270, 160, '422') + tx(664, 104, [['{"message":"The email field', C.fg], [' is required. (and 1 more', C.fg], [' error)","errors":{', C.fg], ['  "email":["…"], "age":["…"]', C.bad], ['}}', C.mu]], 17) +
  chip(480, 260, 'exists:users,id · unique · dot/wildcard', C.mu, { dim: 1 })]

H.resources = ['API resources and pagination: Laravel JSON envelopes and LengthAwarePaginator meta', '27', 'resources and pagination', () =>
  [0, 1, 2].map(i => `<rect x="60" y="${80 + i * 44}" width="150" height="30" rx="2" fill="var(--card,#0d0e10)" stroke="${C.ed}"/>${t(74, 99 + i * 44, `item ${i + 1}`)}`).join('') + ln('M210 140H330', C.sig) + arrow(330, 140, 0, C.sig) + pk('M210 140H330', C.sig, 0, 2) +
  win(340, 50, 330, 200, 'Resource::collection') + tx(356, 94, [['{ "data": [ … ],', C.sig], ['  "links": { "first","last","prev","next" },', C.fg], ['  "meta": { "current_page": 2,', C.fg], ['    "per_page": 15, "total": 90,', C.fg], ['    "last_page": 6, "links": […] }', C.fg], ['}', C.mu]], 22) +
  chip(740, 110, '‹', C.mu, { dim: 1 }) + [1, 2, 3].map((n, i) => chip(790 + i * 44, 110, String(n), n === 2 ? C.sig : C.mu, { dim: n !== 2 })).join('') + chip(930, 110, '›', C.mu, { dim: 1 }) +
  chip(800, 170, 'simple_paginate', C.mu, { dim: 1 }) + chip(800, 206, 'cursor_paginate', C.mu, { dim: 1 }) + chip(800, 242, 'next_cursor', C.mu, { dim: 1 })]

H.storage = ['Storage: Flysystem-style disks, local or S3, with presigned or signed temporary URLs', '28', 'storage', () =>
  chip(100, 160, 'multipart upload', C.fg) + ln('M170 160H290', C.sig) + pk('M170 160H290', C.sig, 0, 2) + chip(350, 160, 'Storage::disk()', C.sig) + ln('M410 160C460 160 460 90 520 90H600M410 160C460 160 460 230 520 230H600', C.sig) +
  iso(660, 62, 44, 44, 26, C.fg, { solid: true, label: 'local · root' }) + [0, 1, 2].map(i => iso(660, 196 + i * 12 - 24, 44, 44, 10, C.warn, { solid: i === 2 })).join('') + t(660, 292, 's3 · bucket', { a: 'middle', c: C.warn }) +
  chip(850, 90, '/storage/… signed (24)', C.sig, { dim: 1 }) + chip(850, 230, 'SigV4 presign', C.warn, { dim: 1 }) + t(60, 250, 'no .. · root-relative', { c: C.mu })]

H.broadcasting = ['Broadcasting: a lane posts a Pusher-signed event, Reverb fans it out to sockets', '28', 'broadcasting', () => {
  const sk = [[780, 50], [860, 110], [880, 190], [820, 260], [740, 280]]
  return cube(90, 120, 24, C.rust, { solid: true }) + t(90, 200, 'Broadcast::event', { a: 'middle', c: C.rust }) + ln('M130 150H340', C.sig) + pk('M130 150H340', C.sig, 0, 2) + chip(240, 128, 'POST /apps/{id}/events', C.mu, { dim: 1 }) + chip(240, 176, 'auth_key · body_md5 · HMAC', C.sig, { dim: 1 }) +
    `<circle cx="480" cy="160" r="44" fill="none" stroke="${C.sig}" class="ring"/><circle cx="480" cy="160" r="44" fill="none" stroke="${C.sig}" class="ring r2"/>` + dot(480, 160, C.sig, 14) + t(480, 236, 'reverb · pusher', { a: 'middle', c: C.sig }) +
    sk.map(([x, y], i) => ln(`M505 150C600 150 ${x - 60} ${y} ${x - 10} ${y}`, C.sig, 'fl') + dot(x, y, C.fg, 6, '')).join('') + t(940, 300, 'private-orders.7', { a: 'end', c: C.mu })
}]

H.dev = ['laneshift:dev: one command starts PHP, the lanes and the proxy and restarts on change', '20', 'laneshift:dev', () =>
  chip(480, 54, 'php artisan laneshift:dev', C.sig) + ln('M480 66V96', C.sig) +
  [['php', 50, C.php, ['Server running [8000]', 'GET /dashboard 200']], ['rust', 340, C.rust, ['cargo watch · build ok', 'listening :7001 ⟳']], ['go', 630, C.go, ['air · rebuilt 0.4s', 'listening :7002 ⟳']]].map(([n, x, c, l], i) => `<path d="M${x + 140} 96V110" stroke="${c}"/>` + win(x, 110, 280, 150, n, c) + tx(x + 14, 154, l.map(s => [s, C.fg]), 20) + `<rect x="${x + 14}" y="206" width="8" height="14" fill="${c}" class="cur" style="animation-delay:${i * .3}s"/>`).join('') + ln('M190 96H770', C.ed, 'ln') + chip(480, 290, 'proxy · health-checked · hot reload', C.mu, { dim: 1 })]

export default H
