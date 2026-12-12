/**
 * Turns config/laneshift.ts into the JSON laneshift-proxy reads (ARCHITECTURE.md §1).
 * AdonisJS is the proxy's `origin`, under the lane name "node": it serves whatever no
 * route matches.
 */
export function toProxyConfig({ app_url: appUrl, lanes = {}, routes = [], ...rest }) {
  const origin = rest.origin ?? 'node'
  const all = { ...lanes, [origin]: { url: appUrl } }

  for (const [name, lane] of Object.entries(all)) {
    if (!/^https?:\/\/[^/]+/.test(lane?.url ?? '')) {
      throw new Error(`lane "${name}" has an invalid url "${lane?.url}" (check app_url and lanes)`)
    }
  }
  for (const [i, route] of routes.entries()) {
    if (!/^[/*]/.test(route.path ?? '')) throw new Error(`route ${i}: path must start with / or *`)
    if (!Object.hasOwn(all, route.lane)) {
      throw new Error(`route ${i} (${route.path}): unknown lane "${route.lane}"`)
    }
    // The proxy skips its response cache for cookies named *_session, which
    // `adonis-session` is not: without this, one user's page is served to the next.
    if (route.cache && !route.cache.vary?.some((name) => name.toLowerCase() === 'cookie')) {
      throw new Error(`route ${i} (${route.path}): cache needs vary: ['Cookie'] on AdonisJS`)
    }
  }
  const fallback = rest.fallback_lane ?? origin
  if (!Object.hasOwn(all, fallback)) throw new Error(`fallback_lane: unknown lane "${fallback}"`)

  return { ...rest, origin, lanes: all, routes, fallback_lane: fallback }
}
