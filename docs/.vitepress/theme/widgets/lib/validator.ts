// Laravel 11 Validator, the subset in ARCHITECTURE.md §26, with validation.php's English messages.
export type Rules = Record<string, string>
export type Db = Record<string, Record<string, unknown>[]>
export interface Check { rule: string; ok: boolean; skipped?: boolean; message?: string }
export interface FieldResult { field: string; exists: boolean; value: unknown; checks: Check[] }
export interface Outcome { valid: boolean; errors: Record<string, string[]>; fields: FieldResult[]; body: { message: string; errors: Record<string, string[]> } | null; error?: string }

const IMPLICIT = new Set(['required', 'accepted'])
const NUMERIC_RULES = ['numeric', 'integer']
const isObj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v)
const isNumeric = (v: unknown) => typeof v === 'number' ? Number.isFinite(v) : typeof v === 'string' && /^\s*[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?\s*$/.test(v)
const isStrNum = (v: unknown) => typeof v === 'string' || isNumeric(v)
const mbLen = (s: string) => [...s].length

export function parseRule(r: string): [string, string[]] {
  const i = r.indexOf(':')
  const name = (i < 0 ? r : r.slice(0, i)).trim()
  const arg = i < 0 ? '' : r.slice(i + 1)
  return [name.toLowerCase(), i < 0 ? [] : name.toLowerCase() === 'regex' ? [arg] : arg.split(',')]
}
/** split `rule|rule:a,b` but keep a regex rule's `|` intact (Laravel advises array syntax there too) */
export function splitRules(s: string): string[] {
  const m = /(^|\|)regex:/i.exec(s)
  if (!m) return s.split('|').map((x) => x.trim()).filter(Boolean)
  const at = m.index + m[1].length
  return [...s.slice(0, at).split('|').filter((x) => x.trim()), s.slice(at)]
}

function get(data: unknown, path: string): { exists: boolean; value: unknown } {
  let cur: any = data
  for (const k of path.split('.')) {
    if (cur !== null && typeof cur === 'object' && Object.prototype.hasOwnProperty.call(cur, k)) cur = cur[k]
    else return { exists: false, value: undefined }
  }
  return { exists: true, value: cur }
}
/** items.*.qty -> items.0.qty, items.1.qty ... against the data */
export function expand(pattern: string, data: unknown): string[] {
  let paths = ['']
  for (const seg of pattern.split('.')) {
    const next: string[] = []
    for (const p of paths) {
      if (seg === '*') {
        const node = p === '' ? data : get(data, p).value
        if (Array.isArray(node)) node.forEach((_, i) => next.push(p ? `${p}.${i}` : String(i)))
        else if (isObj(node)) Object.keys(node).forEach((k) => next.push(p ? `${p}.${k}` : k))
      } else next.push(p ? `${p}.${seg}` : seg)
    }
    paths = next
  }
  return paths
}
const attr = (a: string) => a.replace(/_/g, ' ')

const MSG: Record<string, string | Record<string, string>> = {
  required: 'The :attribute field is required.',
  accepted: 'The :attribute field must be accepted.',
  string: 'The :attribute field must be a string.',
  integer: 'The :attribute field must be an integer.',
  numeric: 'The :attribute field must be a number.',
  boolean: 'The :attribute field must be true or false.',
  array: 'The :attribute field must be an array.',
  email: 'The :attribute field must be a valid email address.',
  url: 'The :attribute field must be a valid URL.',
  uuid: 'The :attribute field must be a valid UUID.',
  alpha: 'The :attribute field must only contain letters.',
  alpha_num: 'The :attribute field must only contain letters and numbers.',
  alpha_dash: 'The :attribute field must only contain letters, numbers, dashes, and underscores.',
  date: 'The :attribute field must be a valid date.',
  in: 'The selected :attribute is invalid.',
  not_in: 'The selected :attribute is invalid.',
  regex: 'The :attribute field format is invalid.',
  confirmed: 'The :attribute field confirmation does not match.',
  same: 'The :attribute field must match :other.',
  different: 'The :attribute field and :other must be different.',
  digits: 'The :attribute field must be :digits digits.',
  exists: 'The selected :attribute is invalid.',
  unique: 'The :attribute has already been taken.',
  min: { numeric: 'The :attribute field must be at least :min.', string: 'The :attribute field must be at least :min characters.', array: 'The :attribute field must have at least :min items.' },
  max: { numeric: 'The :attribute field must not be greater than :max.', string: 'The :attribute field must not be greater than :max characters.', array: 'The :attribute field must not have more than :max items.' },
  between: { numeric: 'The :attribute field must be between :min and :max.', string: 'The :attribute field must be between :min and :max characters.', array: 'The :attribute field must have between :min and :max items.' },
  size: { numeric: 'The :attribute field must be :size.', string: 'The :attribute field must be :size characters.', array: 'The :attribute field must contain :size items.' },
}
export const KNOWN_RULES = ['bail', 'nullable', 'sometimes', ...Object.keys(MSG)]

export const DEMO_DB: Db = {
  users: [{ id: 1, email: 'ada@example.com' }, { id: 2, email: 'grace@example.com' }],
  plans: [{ id: 1, slug: 'free' }, { id: 2, slug: 'pro' }],
}

export function validate(input: unknown, rules: Rules, db: Db = DEMO_DB): Outcome {
  const expanded: [string, string][] = []
  for (const [k, v] of Object.entries(rules)) for (const f of k.includes('*') ? expand(k, input) : [k]) expanded.push([f, v])
  const errors: Record<string, string[]> = {}
  const fields: FieldResult[] = []
  const ruleSetsOf = (f: string) => expanded.filter(([x]) => x === f).flatMap(([, r]) => splitRules(r).map((x) => parseRule(x)[0]))
  try {
    for (const [field, ruleStr] of expanded) {
      const { exists, value } = get(input, field)
      const list = splitRules(ruleStr).map(parseRule)
      const names = list.map((x) => x[0])
      const res: FieldResult = { field, exists, value, checks: [] }
      fields.push(res)
      const typeOf = (): 'numeric' | 'array' | 'string' => (names.some((n) => NUMERIC_RULES.includes(n)) ? 'numeric' : names.includes('array') ? 'array' : 'string')
      const size = (v: unknown): number => (isNumeric(v) && names.some((n) => NUMERIC_RULES.includes(n)) ? Number(v) : Array.isArray(v) ? v.length : isObj(v) ? Object.keys(v).length : mbLen(String(v ?? '')))
      let failed = false
      for (const [name, args] of list) {
        if (['bail', 'nullable', 'sometimes'].includes(name)) continue
        if (!(name in MSG)) throw new Error(`Method [validate${name.replace(/(^|_)(\w)/g, (_, __, c) => c.toUpperCase())}] does not exist.`)
        if (names.includes('bail') && failed) { res.checks.push({ rule: name, ok: true, skipped: true }); continue }
        const implicit = IMPLICIT.has(name)
        const blank = typeof value === 'string' && value.trim() === ''
        const present = exists
        const skip = (blank ? !implicit : !(present || implicit)) || (names.includes('sometimes') && !exists) || (!implicit && names.includes('nullable') && value === null)
        if (skip) { res.checks.push({ rule: args.length ? name + ':' + args.join(',') : name, ok: true, skipped: true }); continue }
        const v = value
        let ok = true
        const sibling = (suffix: string) => get(input, field.includes('.') ? field.split('.').slice(0, -1).concat(suffix).join('.') : suffix)
        let rep: Record<string, string> = {}
        switch (name) {
          case 'required': ok = !(v === null || v === undefined || (typeof v === 'string' && v.trim() === '') || (Array.isArray(v) && !v.length) || (isObj(v) && !Object.keys(v).length)); break
          case 'accepted': ok = ['yes', 'on', '1', 1, true, 'true'].includes(v as any); break
          case 'string': ok = typeof v === 'string'; break
          case 'integer': ok = typeof v === 'boolean' || (typeof v === 'number' ? Number.isInteger(v) : typeof v === 'string' && /^\s*[+-]?\d+\s*$/.test(v)); break
          case 'numeric': ok = isNumeric(v); break
          case 'boolean': ok = [true, false, 0, 1, '0', '1'].includes(v as any); break
          case 'array': ok = Array.isArray(v) || isObj(v); break
          case 'email': ok = typeof v === 'string' && /^[^\s@"(),:;<>[\\\]]+@[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)+$/.test(v) && !/\.\./.test(v); break
          case 'url': ok = typeof v === 'string' && /^(https?|ftp|ftps|sftp|ssh|ws|wss|file|mailto|tel):\/\/?[^\s/?#]+([/?#]\S*)?$/i.test(v); break
          case 'uuid': ok = typeof v === 'string' && /^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/i.test(v); break
          case 'alpha': ok = isStrNum(v) && /^[\p{L}\p{M}]+$/u.test(String(v)); break
          case 'alpha_num': ok = isStrNum(v) && /^[\p{L}\p{M}\p{N}]+$/u.test(String(v)); break
          case 'alpha_dash': ok = isStrNum(v) && /^[\p{L}\p{M}\p{N}_-]+$/u.test(String(v)); break
          case 'date': ok = isStrNum(v) && !Number.isNaN(Date.parse(String(v))); break
          case 'min': ok = size(v) >= Number(args[0]); rep = { min: args[0] }; break
          case 'max': ok = size(v) <= Number(args[0]); rep = { max: args[0] }; break
          case 'between': ok = size(v) >= Number(args[0]) && size(v) <= Number(args[1]); rep = { min: args[0], max: args[1] }; break
          case 'size': ok = size(v) === Number(args[0]); rep = { size: args[0] }; break
          case 'in': ok = Array.isArray(v) ? v.every((x) => args.includes(String(x))) : args.includes(String(v)); break
          case 'not_in': ok = !args.includes(String(v)); break
          case 'regex': {
            const m = /^\/(.*)\/([a-z]*)$/s.exec(args[0] || '')
            if (!m) throw new Error('regex: pattern must look like /abc/i')
            ok = isStrNum(v) && new RegExp(m[1], m[2].replace(/[^imsu]/g, '')).test(String(v)); break
          }
          case 'confirmed': { const c = get(input, field + '_confirmation'); ok = c.exists && JSON.stringify(c.value) === JSON.stringify(v); break }
          case 'same': { const o = get(input, args[0]); ok = o.exists && JSON.stringify(o.value) === JSON.stringify(v); rep = { other: attr(args[0]) }; break }
          case 'different': { const o = get(input, args[0]); ok = !(o.exists && JSON.stringify(o.value) === JSON.stringify(v)); rep = { other: attr(args[0]) }; break }
          case 'digits': ok = /^\d+$/.test(String(v)) && String(v).length === Number(args[0]); rep = { digits: args[0] }; break
          case 'exists': case 'unique': {
            const [table, col0, ignore, idCol = 'id'] = args
            const col = !col0 || col0 === 'NULL' ? field.split('.').pop()! : col0
            const rows = db[table]
            if (!rows) throw new Error(`simulated table "${table}" not found (have: ${Object.keys(db).join(', ')})`)
            const n = rows.filter((r) => String(r[col]) === String(v) && !(name === 'unique' && ignore && String(r[idCol]) === ignore)).length
            ok = name === 'exists' ? n > 0 : n === 0; break
          }
        }
        let message: string | undefined
        if (!ok) {
          const t = MSG[name]
          let s = typeof t === 'string' ? t : t[typeOf()]
          s = s.replace(':attribute', attr(field))
          for (const [k, x] of Object.entries(rep)) s = s.replace(':' + k, x)
          message = s; failed = true; (errors[field] ||= []).push(s)
        }
        res.checks.push({ rule: args.length ? name + ':' + args.join(',') : name, ok, message })
      }
      void ruleSetsOf
    }
  } catch (e: any) { return { valid: false, errors: {}, fields, body: null, error: e.message } }
  const all = Object.values(errors).flat()
  const n = all.length
  const body = n ? { message: all[0] + (n > 1 ? ` (and ${n - 1} more error${n - 1 === 1 ? '' : 's'})` : ''), errors } : null
  return { valid: n === 0, errors, fields, body }
}
