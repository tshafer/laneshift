import env from '#start/env'
import { defineConfig } from '@adonisjs/redis'

export default defineConfig({
  connection: 'main',
  connections: {
    main: {
      host: env.get('REDIS_HOST'),
      port: env.get('REDIS_PORT'),
      db: env.get('REDIS_DB'),
      keyPrefix: env.get('REDIS_KEY_PREFIX'),
    },
  },
})

declare module '@adonisjs/redis/types' {
  export interface RedisConnections {
    main: import('@adonisjs/redis/types').RedisConnectionConfig
  }
}
