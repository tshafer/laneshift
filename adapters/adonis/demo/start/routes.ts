import router from '@adonisjs/core/services/router'
import hash from '@adonisjs/core/services/hash'
import cache from '@adonisjs/cache/services/main'
import User from '#models/user'

router.get('/', async ({ auth, request }) => {
  const token = request.csrfToken
  const field = `<input type="hidden" name="_csrf" value="${token}">`
  if (!(await auth.check())) {
    return `<form method="post" action="/login">${field}
      <input name="email" value="demo@example.com" aria-label="Email">
      <input name="password" type="password" value="secret-password" aria-label="Password">
      <button>Log in</button></form>`
  }
  return `<p>Logged in on AdonisJS.</p>
    <ul><li><a href="/node/whoami">/node/whoami</a></li>
    <li><a href="/rust/whoami">/rust/whoami</a></li>
    <li><a href="/go/whoami">/go/whoami</a></li></ul>
    <form method="post" action="/logout">${field}<button>Log out</button></form>`
})

router.post('/login', async ({ auth, request, response }) => {
  const user = await User.findBy('email', request.input('email', ''))
  if (!user || !(await hash.verify(user.password, request.input('password', '')))) {
    return response.unauthorized('Invalid credentials')
  }
  await auth.use('web').login(user)
  return response.redirect('/')
})

router.post('/logout', async ({ auth, response }) => {
  await auth.use('web').logout()
  return response.redirect('/')
})

router.get('/node/whoami', async ({ auth, request }) => {
  await auth.check()
  return { lane: 'node', userId: auth.user?.id ?? null, csrfToken: request.csrfToken }
})

router.get('/node/cache/:key', async ({ params }) => {
  return { lane: 'node', value: (await cache.get({ key: params.key })) ?? null }
})

router.post('/node/cache/:key', async ({ params, request }) => {
  const tag = request.input('tag')
  await cache.set({
    key: params.key,
    value: request.input('value'),
    ttl: '5m',
    tags: tag ? [tag] : [],
  })
  return { lane: 'node', ok: true }
})

router.delete('/node/cache-tags/:tag', async ({ params }) => {
  await cache.deleteByTag({ tags: [params.tag] })
  return { lane: 'node', ok: true }
})
