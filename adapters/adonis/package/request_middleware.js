import { requestHeaders } from './trace.js'

/**
 * Server middleware: continues the proxy's request id and trace, and answers the health
 * check before the router middleware, so probes never create a session.
 */
export default class LaneshiftRequestMiddleware {
  handle({ request, response }, next) {
    const headers = requestHeaders(request.headers())
    for (const [name, value] of Object.entries(headers)) {
      request.request.headers[name] = value
      response.header(name, value)
    }
    if (request.url() === '/__laneshift/health') {
      return response.json({ ok: true, lane: process.env.LANESHIFT_LANE ?? 'node' })
    }
    return next()
  }
}
