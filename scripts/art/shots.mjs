// node scripts/art/shots.mjs : screenshots docs + site at 1440/390, dark/light, via headless Chrome + CDP (needs both dev servers up)
import { spawn } from 'child_process'; import fs from 'fs'; import path from 'path'
const out = path.resolve(import.meta.dirname, '../../site/art-shots'); fs.mkdirSync(out, { recursive: true })
const chrome = spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', ['--headless=new', '--remote-debugging-port=9333', '--user-data-dir=/tmp/ls-shots', '--hide-scrollbars', 'about:blank'], { stdio: 'ignore' })
await new Promise(r => setTimeout(r, 2500))
const targets = await (await fetch('http://127.0.0.1:9333/json')).json()
const ws = new WebSocket(targets.find(t => t.type === 'page').webSocketDebuggerUrl); await new Promise(r => ws.onopen = r)
let id = 0; const pend = {}; ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id && pend[m.id]) pend[m.id](m.result) }
const send = (method, params = {}) => new Promise(r => { pend[++id] = r; ws.send(JSON.stringify({ id, method, params })) })
const sleep = ms => new Promise(r => setTimeout(r, ms))
const JOBS = JSON.parse(process.argv[2] || '[]')
for (const { name, url, w, h, theme, full, clip, js } of JOBS) {
  await send('Emulation.setDeviceMetricsOverride', { width: w, height: h, deviceScaleFactor: 1, mobile: w < 500 })
  await send('Page.navigate', { url }); await sleep(1500)
  await send('Runtime.evaluate', { expression: `localStorage.setItem('vitepress-theme-appearance','${theme}');localStorage.setItem('theme','${theme}');document.documentElement.classList.toggle('dark',${theme === 'dark'});document.documentElement.dataset.theme='${theme}'` })
  await send('Page.navigate', { url }); await sleep(1800)
  await send('Runtime.evaluate', { expression: `document.documentElement.dataset.theme='${theme}';document.querySelectorAll('.reveal').forEach(e=>e.classList.add('in'));${clip ? `document.querySelector('${clip}')?.scrollIntoView({block:'start'})` : ''}` }); await sleep(500); if (js) { await send("Runtime.evaluate", { expression: js }); await sleep(600) }
  const p = { format: 'png' }
  if (full) { const m = await send('Page.getLayoutMetrics'); p.captureBeyondViewport = true; p.clip = { x: 0, y: 0, width: w, height: Math.min(m.cssContentSize.height, 3000), scale: 1 } }
  const r = await send('Page.captureScreenshot', p); fs.writeFileSync(`${out}/${name}.png`, Buffer.from(r.data, 'base64')); console.log(name)
}
chrome.kill(); process.exit(0)
