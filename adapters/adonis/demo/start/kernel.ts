import router from '@adonisjs/core/services/router'
import server from '@adonisjs/core/services/server'

server.errorHandler(() => import('#exceptions/handler'))
server.use([() => import('#middleware/container_bindings_middleware'), () => import('laneshift-adonis/request_middleware')])
router.use([
  () => import('@adonisjs/core/bodyparser_middleware'),
  // As a lane next to another origin, sessions, CSRF and auth are the origin's: Adonis's own
  // must not run, or they would set cookies and reject the origin's tokens.
  ...(process.env.SESSION_ORIGIN === 'laravel'
    ? []
    : [
        () => import('@adonisjs/session/session_middleware'),
        () => import('@adonisjs/shield/shield_middleware'),
        () => import('@adonisjs/auth/initialize_auth_middleware'),
      ]),
])
