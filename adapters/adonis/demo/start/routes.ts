import router from '@adonisjs/core/services/router'
import hash from '@adonisjs/core/services/hash'
import cache from '@adonisjs/cache/services/main'
import User from '#models/user'
import env from '#start/env'
import { render } from '#app/render'
import { lane } from '#app/lane'

router.get('/', async ({ auth, request, response }) => {
  if (await auth.check()) return response.redirect('/console')
  const error = request.input('failed') ? 'Those credentials did not match.' : ''
  return render('login.html', { csrf: request.csrfToken, error })
})

router.post('/login', async ({ auth, request, response }) => {
  const user = await User.findBy('email', request.input('email', ''))
  if (!user || !(await hash.verify(user.password, request.input('password', '')))) {
    return response.redirect('/?failed=1', false)
  }
  await auth.use('web').login(user)
  return response.redirect('/console')
})

router.post('/logout', async ({ auth, response }) => {
  await auth.use('web').logout()
  return response.redirect('/')
})

router.get('/console', async ({ auth, request, response, session }) => {
  const started = performance.now()
  if (!(await auth.check())) return response.redirect('/')
  return render('page.html', {
    lane,
    runtime: `Node.js ${process.versions.node} · AdonisJS`,
    email: auth.user!.email,
    userId: String(auth.user!.id),
    sessionId: session.sessionId.slice(0, 8),
    driver: env.get('SESSION_DRIVER'),
    csrf: request.csrfToken,
    ms: (performance.now() - started).toFixed(1),
  })
})

router.get('/whoami', async ({ auth, request }) => {
  await auth.check()
  return {
    lane,
    userId: auth.user?.id ?? null,
    email: auth.user?.email ?? null,
    csrfToken: request.csrfToken,
  }
})

router.get('/cache/:key', async ({ params }) => {
  return { lane, value: (await cache.get({ key: params.key })) ?? null }
})

router.post('/cache/:key', async ({ params, request }) => {
  const tag = request.input('tag')
  await cache.set({
    key: params.key,
    value: request.input('value'),
    ttl: '5m',
    tags: tag ? [tag] : [],
  })
  return { lane, ok: true }
})

router.delete('/cache-tags/:tag', async ({ params }) => {
  await cache.deleteByTag({ tags: [params.tag] })
  return { lane, ok: true }
})
