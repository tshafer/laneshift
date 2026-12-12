// Same matcher as proxy/config.go globToRegexp and Laneshift\RouteMap::match: `*` = any chars incl. `/`, rest literal.
export const globRe = (g: string) => new RegExp('^' + g.split('*').map((p) => p.replace(/[.+?^${}()|[\]\\]/g, '\\$&')).join('.*') + '$')
export const globMatch = (g: string, path: string) => globRe(g).test(path)
