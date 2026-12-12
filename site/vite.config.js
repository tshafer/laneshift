import { readFileSync } from 'node:fs'
// base './' so the built site works from any path, e.g. /site/ inside the demo.
// <!--lsh--> in index.html becomes the shared header.
const header = { name: 'lsh', transformIndexHtml: h => h.replace('<!--lsh-->', () => readFileSync(new URL('./public/shared/header.html', import.meta.url), 'utf8')) }
export default { base: './', plugins: [header], build: { outDir: 'dist' }, server: { port: 5173 } }
