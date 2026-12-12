import type { HttpContext } from '@adonisjs/core/http'
import type { NextFn } from '@adonisjs/core/types/http'

export default class LaneshiftHealthMiddleware {
  handle(ctx: HttpContext, next: NextFn): unknown
}
