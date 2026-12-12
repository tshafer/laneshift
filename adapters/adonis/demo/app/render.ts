import { readFileSync } from 'node:fs'
import app from '@adonisjs/core/services/app'

const read = (name: string) => readFileSync(app.makePath('console', name), 'utf-8')
const css = read('console.css')
const escape = (s: string) => s.replace(/[&<>"'{]/g, (c) => `&#${c.charCodeAt(0)};`)

/** The templates in console/ are shared with the Rust and Go lanes. */
export function render(name: 'page.html' | 'login.html', values: Record<string, string>) {
  return read(name).replace(/\{\{(\w+)\}\}/g, (_, key) =>
    key === 'css' ? css : escape(values[key] ?? '')
  )
}
