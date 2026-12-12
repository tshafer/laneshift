// Port of src/Suggest/Ranker.php (laneshift:suggest) and Shadow\Report::pct. Same formulas, same regexes.
import { globRe } from './glob.ts'

export interface RouteRow { uri: string; method: string; middleware?: string[]; action?: string }
export interface ShadowEntry { path: string | null; php_ms: number | null; status_match: boolean; body_match: boolean }
export interface Ranked { route: string; methods: string; score: number; safe: number; value: number; why: string[]; action: string }
export interface Rule { path: string; lane: string; methods?: string[] }

const SKIP = /^(_|up$|sanctum|livewire|storage|broadcasting|docs|__laneshift)/
const HINTS = /search|export|report|feed|list|index|stats|download|csv|api\//i

/** Report::pct: sort, nearest rank, round 2 */
export function pct(v: number[], p: number): number | null {
  if (!v.length) return null
  const s = [...v].sort((a, b) => a - b)
  const x = s[Math.max(0, Math.ceil(p * s.length) - 1)]
  return Math.round(x * 100) / 100
}
/** RouteMap::laneFor: first matching rule (path glob, optional methods), php fallback */
export function laneFor(rules: Rule[], path: string, method: string) {
  const r = rules.find((r) => (!r.methods || r.methods.includes(method)) && globRe(r.path).test(path))
  return r ? r.lane : 'php'
}
// {param} -> one segment. PHP preg_quote escapes `{}` so the placeholder is `\{name\}`.
const covers = (path: string, e: ShadowEntry) => {
  if (e.path === null) return false
  const re = '^' + path.replace(/[.\\+*?[^\]$(){}=!<>|:\-#/]/g, '\\$&').replace(/\\\{[^}]+\\\}/g, '[^/]+') + '$'
  return new RegExp(re).test(e.path)
}

export function rank(routes: RouteRow[], rules: Rule[], shadow: ShadowEntry[] = [], ignore: RegExp[] = []): Ranked[] {
  const out: Ranked[] = []
  for (const r of routes) {
    const path = '/' + r.uri.replace(/^\/+/, '')
    const methods = r.method.split('|').filter((m) => m !== 'HEAD')
    const bare = path.replace(/^\/+/, '')
    if (SKIP.test(bare) || ignore.some((re) => re.test(bare)) || laneFor(rules, path, methods[0] ?? 'GET') !== 'php') continue
    const mw = (r.middleware ?? []).join(' ')
    const why: string[] = []
    let safe = 50
    if (methods.every((m) => m === 'GET')) { safe += 25; why.push('read-only') } else { safe -= 40; why.push('writes (' + methods.join(',') + ')') }
    if (/auth|Authenticate|can:|verified/.test(mw)) { safe -= 10; why.push('needs auth') }
    if (/VerifyCsrfToken|StartSession|\bweb\b/.test(mw)) { safe -= 5; why.push('session/csrf') } else { safe += 10; why.push('stateless') }
    if ((r.action ?? '') === 'Closure') safe -= 5
    let value = 0
    const hits = shadow.filter((e) => covers(path, e))
    if (hits.length) {
      const php = hits.map((e) => e.php_ms).filter((v): v is number => v !== null)
      const p95 = pct(php, 0.95) ?? 0
      value = Math.trunc(Math.min(100, p95 / 4 + 10 * Math.log2(1 + hits.length)))
      why.push(`${hits.length} shadowed, php p95 ${p95}ms`)
      const diffs = hits.filter((e) => !e.status_match || !e.body_match).length
      if (diffs) { safe -= 30; why.push(`${diffs} shadow diff(s)`) }
    } else if (HINTS.test(path)) { value = 30; why.push('name suggests heavy read') }
    safe = Math.max(0, Math.min(100, safe))
    out.push({ route: path, methods: methods.join('|'), score: Math.round(0.6 * safe + 0.4 * value), safe, value, why, action: r.action ?? '' })
  }
  return out.sort((a, b) => b.score - a.score || (a.route < b.route ? -1 : a.route > b.route ? 1 : 0))
}

/** make:lane validation, verbatim messages from MakeLaneCommand */
export function validateMakeLane(kind: string, name: string, route: string): string | null {
  if (!['rust', 'go'].includes(kind)) return 'kind must be rust or go'
  if (!/^[a-z][a-z0-9_-]*$/.test(name)) return 'name must be lowercase letters, digits, - or _'
  if (!/^\/[^*\s]*\/\*$/.test(route)) return '--route must look like /reports/* (a path prefix ending in /*)'
  return null
}
export function scaffoldFiles(kind: string, models: boolean): string[] {
  return kind === 'rust' ? ['Cargo.toml', 'src/main.rs', 'src/laneshift.rs', ...(models ? ['src/models.rs'] : [])] : ['go.mod', 'main.go', 'laneshift.go', 'models/models.go']
}
