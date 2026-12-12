import env from '#start/env'
import { defineConfig } from 'laneshift-adonis'

export default defineConfig({
  app_url: env.get('APP_URL'),
  lanes: {
    rust: { url: 'http://127.0.0.1:18622' },
    go: { url: 'http://127.0.0.1:18623' },
  },
  // First match wins; everything else stays on AdonisJS.
  routes: [
    { path: '/rust/*', lane: 'rust' },
    { path: '/go/*', lane: 'go' },
  ],
})
