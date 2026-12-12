// Tiny hand-rolled highlighter for the widget code panels: php / rust / go / json / shell / yaml. One regex per language, first alternative that
// matches at a position wins; group index -> token class. Not a parser: good enough to colour what the widgets print.
export type Lang = 'php' | 'rust' | 'go' | 'json' | 'shell' | 'yaml' | 'html' | 'text'
const kw = (s: string) => `\\b(?:${s.trim().split(/\s+/).join('|')})\\b`
const L: Record<Exclude<Lang, 'text'>, [string, string][]> = {
  php: [['c', '//[^\\n]*|#[^\\n]*|/\\*[\\s\\S]*?\\*/'], ['s', `'(?:[^'\\\\]|\\\\.)*'|"(?:[^"\\\\]|\\\\.)*"`], ['v', '\\$\\w+'], ['k', kw('function fn return if else elseif foreach for while match new use namespace class extends implements static public private protected const echo throw try catch null true false array abstract final')], ['t', '\\b[A-Z]\\w*(?=::|\\s*\\(|\\b)'], ['f', '\\b\\w+(?=\\()'], ['n', '\\b\\d[\\d_.]*\\b'], ['p', '->|=>|::']],
  rust: [['c', '//[^\\n]*|/\\*[\\s\\S]*?\\*/'], ['s', `b?"(?:[^"\\\\]|\\\\.)*"|'(?:[^'\\\\]|\\\\.)'`], ['k', kw('fn let mut pub use mod struct enum impl trait for in if else match return async await move ref self Self crate where const static as loop while break continue unsafe dyn true false None Some Ok Err')], ['t', '\\b[A-Z]\\w*\\b|\\b(?:u8|u16|u32|u64|usize|i32|i64|f64|bool|str|String|Vec|Option|Result)\\b'], ['f', '\\b\\w+(?=\\(|!)'], ['n', '\\b\\d[\\d_.]*\\b'], ['p', '->|=>|::|\\?']],
  go: [['c', '//[^\\n]*|/\\*[\\s\\S]*?\\*/'], ['s', '`[^`]*`|"(?:[^"\\\\]|\\\\.)*"'], ['k', kw('func package import return if else for range switch case default go defer chan map struct interface type var const select nil true false break continue')], ['t', '\\b[A-Z]\\w*\\b|\\b(?:string|int|int64|uint|bool|byte|error|any|float64)\\b'], ['f', '\\b\\w+(?=\\()'], ['n', '\\b\\d[\\d_.]*\\b'], ['p', ':=|<-|\\.\\.\\.']],
  json: [['key', '"(?:[^"\\\\]|\\\\.)*"(?=\\s*:)'], ['s', '"(?:[^"\\\\]|\\\\.)*"'], ['n', '-?\\b\\d[\\d.eE+-]*\\b'], ['k', '\\b(?:true|false|null)\\b']],
  shell: [['c', '(?:^|\\s)#[^\\n]*'], ['s', `'[^']*'|"(?:[^"\\\\]|\\\\.)*"`], ['v', '\\$\\{?\\w+\\}?'], ['f', '^(?:\\$ )?(?:curl|php|artisan|redis-cli|cargo|go|npm|git|laneshift\\S*)\\b'], ['k', '\\s--?[A-Za-z][\\w-]*'], ['n', '\\b\\d+\\b'], ['p', '\\||&&|>>?']],
  html: [['c', '<!--[\\s\\S]*?-->'], ['t', '<!DOCTYPE[^>]*>'], ['k', '</?[A-Za-z][\\w:-]*'], ['f', '\\s[\\w:@.-]+(?==)'], ['s', `"[^"]*"|'[^']*'`], ['p', '/?>'], ['v', '&[#\\w]+;']],
  yaml: [['c', '#[^\\n]*'], ['key', '^[ \\t-]*[\\w.\\-/*]+(?=:)'], ['s', `'[^']*'|"(?:[^"\\\\]|\\\\.)*"`], ['n', '\\b\\d[\\d.]*\\b'], ['k', '\\b(?:true|false|null|yes|no)\\b']],
}
const RE = Object.fromEntries(Object.entries(L).map(([k, v]) => [k, new RegExp(v.map(([, p]) => `(${p})`).join('|'), 'gm')])) as Record<string, RegExp>
const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

/** pick a language from an explicit hint (tab id / lane / file name / lang) or sniff the text */
export function guess(hint: string | undefined, text: string): Lang {
  const h = (hint || '').toLowerCase()
  if (/\.php|^php$|blade/.test(h)) return 'php'
  if (/\.rs|^rust$/.test(h)) return 'rust'
  if (/\.go$|^go$/.test(h)) return 'go'
  if (/json/.test(h)) return 'json'
  if (/\.html?$|^html$/.test(h)) return 'html'
  if (/ya?ml|compose/.test(h)) return 'yaml'
  if (/^(sh|shell|bash|curl|redis|redis-cli|cli|artisan|env)$/.test(h)) return 'shell'
  const t = text.trimStart()
  if (/^<!doctype html|^<html|^<(?:div|p|ul|section|body|head|form|span|a|svg|script)\b/i.test(t)) return 'html'
  if (/^[{[]/.test(t) && /["\]}]\s*$/.test(t.trimEnd())) return 'json'
  if (/^<\?php|\$\w+\s*=|::\w+\(|->\w+\(/m.test(t)) return 'php'
  if (/\bfn \w+|let mut |::new\(|\bimpl\b|\.await/.test(t)) return 'rust'
  if (/\bfunc \w*\(|:= |\bpackage \w+/.test(t)) return 'go'
  if (/^(\$ )?(curl|redis-cli|php artisan|cargo|go |npm|GET |SET |TTL |ZRANGE|HGETALL|SMEMBERS|LRANGE)/m.test(t)) return 'shell'
  if (/^[\w-]+:( |$)/m.test(t) && !/[;{]/.test(t)) return 'yaml'
  return 'text'
}

export function highlight(text: string, lang: Lang): string {
  if (lang === 'text') return esc(text)
  const re = RE[lang], names = L[lang].map(([c]) => c)
  let out = '', last = 0
  re.lastIndex = 0
  for (let m: RegExpExecArray | null; (m = re.exec(text)); ) {
    if (m[0] === '') { re.lastIndex++; continue }
    const i = m.findIndex((x, j) => j > 0 && x !== undefined) - 1
    out += esc(text.slice(last, m.index)) + `<span class="tk-${names[i]}">${esc(m[0])}</span>`
    last = m.index + m[0].length
  }
  return out + esc(text.slice(last))
}

/** JSON that is valid gets two-space indentation; anything else (or JSON Lines) is left alone. */
export function prettyJson(text: string): string {
  const t = text.trim()
  if (!/^[{[]/.test(t)) return text
  try { const o = JSON.stringify(JSON.parse(t), null, 2); return t.includes('\\/') ? o.replace(/\//g, '\\/') : o } catch { return text }  // keeps PHP's escaped slashes when the input had them
}

/** what the panel shows: valid JSON pretty-printed, and JSON inside <script type="...json"> blocks pretty-printed and indented one level */
export function format(text: string, lang: Lang): string {
  if (lang === 'json') return prettyJson(text)
  if (lang !== 'html') return text
  return text.replace(/(<script\b[^>]*json[^>]*>)([\s\S]*?)(<\/script>)/gi, (m, open, body, close) => {
    const p = prettyJson(body)
    return p === body ? m : `${open}\n${p.split('\n').map((l) => '  ' + l).join('\n')}\n${close}`
  })
}

/** highlight, colouring the JSON inside json <script> blocks as JSON and the rest as HTML */
export function highlightAny(text: string, lang: Lang): string {
  if (lang !== 'html') return highlight(text, lang)
  const re = /(<script\b[^>]*json[^>]*>)([\s\S]*?)(<\/script>)/gi
  let out = '', last = 0
  for (let m: RegExpExecArray | null; (m = re.exec(text)); ) {
    out += highlight(text.slice(last, m.index), 'html') + highlight(m[1], 'html') + highlight(m[2], 'json') + highlight(m[3], 'html')
    last = m.index + m[0].length
  }
  return out + highlight(text.slice(last), 'html')
}
