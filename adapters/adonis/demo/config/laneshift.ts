import env from '#start/env'
import { defineConfig } from 'laneshift-adonis'

// docs/ANY-TO-ANY.md §3: what each lane can take over.
const lane = ['health', 'request', 'session-read', 'csrf-verify', 'csrf-mint', 'cache']

export default defineConfig({
  app_url: env.get('APP_URL'),
  lanes: {
    rust: { url: 'http://127.0.0.1:18622', capabilities: lane },
    go: { url: 'http://127.0.0.1:18623', capabilities: lane },
  },
  // Every lane serves the same paths, so any of them can be moved to any lane:
  // { path: '/whoami', lane: 'go' }. First match wins; the rest goes to the visitor's lane.
  routes: [],
  // Only AdonisJS can write sessions, so these never move.
  pins: ['/', '/login', '/logout', '/cache-tags/*'].map((path) => ({ path, reason: 'origin' })),
  // The console page's switcher: one visitor picks which lane serves what is not pinned.
  fallback_cookie: 'laneshift_lane',
  // For the demo's "ask every runtime" table. Loopback callers only; leave off in production.
  allow_force_lane: true,
})
