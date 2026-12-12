import { defineConfig, store, drivers } from '@adonisjs/cache'

export default defineConfig({
  default: 'shared',
  stores: {
    // Redis only. A memory (L1) layer would keep serving Node's own copy after a lane writes.
    shared: store().useL2Layer(drivers.redis({ connectionName: 'main' })),
  },
})
