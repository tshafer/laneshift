import app from '@adonisjs/core/services/app'
import { ExceptionHandler, type HttpContext } from '@adonisjs/core/http'
import { errors } from '@adonisjs/shield'
import { lane } from '#app/lane'

export default class HttpExceptionHandler extends ExceptionHandler {
  protected debug = !app.inProduction

  async handle(error: unknown, ctx: HttpContext) {
    // Shield redirects back to the form. A fetch() follows that and sees a 200, so tell
    // JSON callers no, the same way the Rust and Go lanes do.
    const json = ctx.request.accepts(['html', 'json']) === 'json'
    if (json && error instanceof errors.E_BAD_CSRF_TOKEN) {
      return ctx.response.forbidden({ lane, message: 'Invalid CSRF token.' })
    }
    return super.handle(error, ctx)
  }
}
