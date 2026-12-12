/**
 * Turns config/laneshift.ts into the JSON laneshift-proxy reads (ARCHITECTURE.md §1).
 *
 * The proxy calls its origin app "php" whatever it is written in. Adonis is exported
 * twice, as "php" (that slot) and "node" (the honest name), with "node" as the
 * fallback, so responses say `X-Laneshift-Lane: node` without changing the proxy.
 */
export function toProxyConfig({ app_url: appUrl, lanes = {}, routes = [], ...rest }) {
  const origin = { url: appUrl }
  const all = { ...lanes, php: origin, node: origin }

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
  const fallback = rest.fallback_lane ?? 'node'
  if (!Object.hasOwn(all, fallback)) throw new Error(`fallback_lane: unknown lane "${fallback}"`)

  return { ...rest, lanes: all, routes, fallback_lane: fallback }
}
