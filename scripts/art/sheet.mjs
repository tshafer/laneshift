import { ICONS, iconSvg } from './icons.mjs'
import fs from 'fs'
const cell = ([n, , , b], fg, i) => `<g transform="translate(${(i % 10) * 90 + 20} ${Math.floor(i / 10) * 90 + 20}) scale(2.2)" style="color:${fg};--icon-fill:${['#ff7a3d', '#2fd0e8', '#a78bfa'][i % 3]}" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">${b}</g>`
const o = process.argv[2]
fs.writeFileSync(o, `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="400" viewBox="0 0 900 400"><rect width="900" height="400" fill="#08090a"/>${ICONS.map((x, i) => cell(x, '#ececef', i)).join('')}</svg>`)
