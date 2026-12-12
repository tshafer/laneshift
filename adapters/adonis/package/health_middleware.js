/**
 * Server middleware, so health checks never reach the router middleware and
 * therefore never create a session.
 */
export default class LaneshiftHealthMiddleware {
  handle({ request, response }, next) {
    if (request.url() === '/__laneshift/health') return response.json({ ok: true, lane: 'node' })
    return next()
  }
}
