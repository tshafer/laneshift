// Browser sweep: node scripts/sweep.mjs [base] — loads every demo/docs page in Chromium, clicks every button in <main>,
// and reports any request >= 400 and any console/page error. Needs playwright (set PW to its node_modules dir).
process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0"
import { createRequire } from 'module'
const PW = process.env.PW || '/Users/tomshafer/Projects/Apps/dply-project/dply-edge/node_modules'
const { chromium } = createRequire(PW + '/')('playwright')
const base = (process.argv[2] || 'https://laneshift.test').replace(/\/$/, '')
const j = await (await fetch(base + '/shared/demo-pages.json', { })).json()
const paths = new Set(['/demo/home', '/shop', '/shop/mug', '/cart', '/login', '/lane/rust/shop', '/lane/go/shop', '/lane/rust/cart', '/lane/go/cart'])
for (const m of JSON.stringify(j).matchAll(/"(\/(?:demo|lane|shop|cart|login)[A-Za-z0-9_\/.\-]*)"/g)) paths.add(m[1])
const docs = await (await fetch(base + '/docs/llms.txt')).text().catch(() => '')
for (const m of docs.matchAll(/\((?:https?:\/\/[^/)]+)?(\/docs\/[^)\s]+?)(?:\.md)?\)/g)) paths.add(m[1])
const b = await chromium.launch({ executablePath: process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' }), ctx = await b.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1400, height: 900 } })
const problems = []
const only = process.argv[3] ? new RegExp(process.argv[3]) : null
for (const p of [...paths].filter(p => !only || only.test(p))) {
  const page = await ctx.newPage(), here = []
  page.on('response', r => { if (r.status() >= 400 && !/favicon/.test(r.url())) here.push(`${r.status()} ${r.request().method()} ${new URL(r.url()).pathname}`) })
  page.on('pageerror', e => here.push('JS ' + String(e.message).slice(0, 140)))
  page.on('dialog', d => d.dismiss())
  try {
    const r = await page.goto(base + p, { waitUntil: 'networkidle', timeout: 25000 })
    if (r.status() >= 400) here.push(`${r.status()} GET ${p} (the page)`)
    if (!p.startsWith('/docs')) {
      const n = await page.locator('main button:visible, #main button:visible').count()
      for (let i = 0; i < Math.min(n, 25); i++) {
        const btn = page.locator('main button:visible, #main button:visible').nth(i)
        const t = (await btn.innerText().catch(() => '')).trim()
        if (/log ?out|delete|reset all|wipe/i.test(t)) continue
        await btn.click({ timeout: 1500 }).catch(() => {}); await page.waitForTimeout(350)
        if (!page.url().includes(p.split('?')[0])) await page.goto(base + p, { waitUntil: 'load' }).catch(() => {})
      }
    }
  } catch (e) { here.push('LOAD ' + String(e.message).split('\n')[0]) }
  if (here.length) problems.push([p, [...new Set(here)]])
  await page.close()
}
await b.close()
console.log(`swept ${paths.size} pages, ${problems.length} with problems`)
for (const [p, h] of problems) console.log(p + '\n  ' + h.join('\n  '))
