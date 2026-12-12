// Laravel 11/12 paginators as API-resource JSON (Resource::collection($paginator)), plus the raw paginator form.
import { b64url } from './hash.ts'

export interface PageLink { url: string | null; label: string; active: boolean }
export interface Opts { path: string; query?: Record<string, string>; perPage: number; page: number; total: number; pageName?: string }

const url = (o: { path: string; query?: Record<string, string> }, page: number, name = 'page') => {
  const q = new URLSearchParams({ ...(o.query || {}) }); q.set(name, String(page))
  // Laravel appends the page param after the existing query, ordered by http_build_query of [...query, page]
  const rest = [...new URLSearchParams(o.query || {}).entries()].filter(([k]) => k !== name).map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
  return `${o.path}?${[...rest, `${name}=${page}`].join('&')}`
}
const range = (a: number, b: number) => Array.from({ length: Math.max(0, b - a + 1) }, (_, i) => a + i)

/** Illuminate\Pagination\UrlWindow with onEachSide = 3 */
export function elements(current: number, last: number, each = 3): (number | '...')[] {
  if (last < each * 2 + 8) return range(1, last)
  const w = each + 4
  const start = range(1, 2), finish = range(last - 1, last)
  if (current <= w) return [...range(1, w + each), '...', ...finish]
  if (current > last - w) return [...start, '...', ...range(last - (w + (each - 1)), last)]
  return [...start, '...', ...range(current - each, current + each), '...', ...finish]
}

export function lengthAware(items: unknown[], o: Opts, wrap = true) {
  const last = Math.max(Math.ceil(o.total / o.perPage), 1), cur = o.page
  const u = (p: number) => url(o, p)
  const links: PageLink[] = [{ url: cur > 1 ? u(cur - 1) : null, label: '&laquo; Previous', active: false }]
  for (const e of elements(cur, last)) links.push(e === '...' ? { url: null, label: '...', active: false } : { url: u(e), label: String(e), active: e === cur })
  links.push({ url: cur < last ? u(cur + 1) : null, label: 'Next &raquo;', active: false })
  const from = items.length ? (cur - 1) * o.perPage + 1 : null
  const to = items.length ? (cur - 1) * o.perPage + items.length : null
  if (!wrap) return { current_page: cur, data: items, first_page_url: u(1), from, last_page: last, last_page_url: u(last), links, next_page_url: cur < last ? u(cur + 1) : null, path: o.path, per_page: o.perPage, prev_page_url: cur > 1 ? u(cur - 1) : null, to, total: o.total }
  return { data: items, links: { first: u(1), last: u(last), prev: cur > 1 ? u(cur - 1) : null, next: cur < last ? u(cur + 1) : null }, meta: { current_page: cur, from, last_page: last, links, path: o.path, per_page: o.perPage, to, total: o.total } }
}

/** simple_paginate: fetches per_page + 1 to know whether a next page exists; no total */
export function simple(items: unknown[], o: Omit<Opts, 'total'> & { hasMore: boolean }, wrap = true) {
  const cur = o.page, u = (p: number) => url(o, p)
  const from = items.length ? (cur - 1) * o.perPage + 1 : null, to = items.length ? (cur - 1) * o.perPage + items.length : null
  const prev = cur > 1 ? u(cur - 1) : null, next = o.hasMore ? u(cur + 1) : null
  if (!wrap) return { current_page: cur, data: items, first_page_url: u(1), from, next_page_url: next, path: o.path, per_page: o.perPage, prev_page_url: prev, to }
  return { data: items, links: { first: u(1), last: null, prev, next }, meta: { current_page: cur, from, path: o.path, per_page: o.perPage, to } }
}

export const encodeCursor = (c: Record<string, unknown>) => b64url(new TextEncoder().encode(JSON.stringify(c)))
export function decodeCursor(s: string): Record<string, unknown> | null {
  try { return JSON.parse(new TextDecoder().decode(Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0)))) } catch { return null }
}
/** cursor_paginate over ids ordered by `id` asc. cursor = null for the first page. */
export function cursor(ids: number[], perPage: number, cur: string | null, path: string, wrap = true, col = 'id') {
  const c = cur ? decodeCursor(cur) : null
  const fwd = !c || c._pointsToNextItems !== false
  const pivot = c ? Number(c[col]) : null
  let items: number[]
  let hasMore: boolean
  if (!c) { items = ids.slice(0, perPage); hasMore = ids.length > perPage }
  else if (fwd) { const rest = ids.filter((i) => i > pivot!); items = rest.slice(0, perPage); hasMore = rest.length > perPage }
  else { const rest = ids.filter((i) => i < pivot!); items = rest.slice(Math.max(0, rest.length - perPage)); hasMore = rest.length > perPage }
  const hasPrev = !c ? false : fwd ? ids.some((i) => i <= pivot!) : hasMore
  const nextMore = !c ? hasMore : fwd ? hasMore : true
  const next = items.length && nextMore ? encodeCursor({ [col]: items[items.length - 1], _pointsToNextItems: true }) : null
  const prev = items.length && (c ? (fwd ? hasPrev : hasMore) : false) ? encodeCursor({ [col]: items[0], _pointsToNextItems: false }) : null
  const cu = (x: string | null) => (x ? `${path}?cursor=${x}` : null)
  if (!wrap) return { data: items, path, per_page: perPage, next_cursor: next, next_page_url: cu(next), prev_cursor: prev, prev_page_url: cu(prev) }
  return { data: items, links: { first: null, last: null, prev: cu(prev), next: cu(next) }, meta: { path, per_page: perPage, next_cursor: next, prev_cursor: prev } }
}
