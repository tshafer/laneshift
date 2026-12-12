// SVG -> PNG through headless Chrome (CSS variables, color-mix and offset-path all render; rsvg does not do those).
import { spawn } from 'child_process'; import fs from 'fs'; import os from 'os'; import path from 'path'
const CHROME = process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
export async function rasterize(jobs) { // [{ svg: string, out: path, w, h }]
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ls-raster-')), port = 9340 + Math.floor(Math.random() * 50)
  const chrome = spawn(CHROME, ['--headless=new', `--remote-debugging-port=${port}`, `--user-data-dir=${dir}/p`, '--hide-scrollbars', 'about:blank'], { stdio: 'ignore' })
  try {
    let targets; for (let i = 0; i < 30 && !targets; i++) { await new Promise(r => setTimeout(r, 300)); try { targets = await (await fetch(`http://127.0.0.1:${port}/json`)).json() } catch {} }
    const ws = new WebSocket(targets.find(t => t.type === 'page').webSocketDebuggerUrl); await new Promise(r => ws.onopen = r)
    let id = 0; const pend = {}; ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id && pend[m.id]) pend[m.id](m.result) }
    const send = (method, params = {}) => new Promise(r => { pend[++id] = r; ws.send(JSON.stringify({ id, method, params })) })
    for (const { svg, out, w, h } of jobs) {
      const f = path.join(dir, 'r.svg'); fs.writeFileSync(f, svg)
      await send('Emulation.setDeviceMetricsOverride', { width: w, height: h, deviceScaleFactor: 1, mobile: false })
      await send('Page.navigate', { url: 'file://' + f }); await new Promise(r => setTimeout(r, 500))
      const r = await send('Page.captureScreenshot', { format: 'png', clip: { x: 0, y: 0, width: w, height: h, scale: 1 } })
      fs.mkdirSync(path.dirname(out), { recursive: true }); fs.writeFileSync(out, Buffer.from(r.data, 'base64'))
    }
  } finally { chrome.kill() }
}
