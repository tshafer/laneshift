import { BaseSchema } from '@adonisjs/lucid/schema'
import hash from '@adonisjs/core/services/hash'

export default class extends BaseSchema {
  async up() {
    this.schema.createTable('users', (table) => {
      table.increments('id')
      table.string('email', 254).notNullable().unique()
      table.string('password').notNullable()
    })
    // The demo login.
    this.defer(async (db) => {
      await db
        .table('users')
        .insert({ email: 'demo@example.com', password: await hash.make('secret-password') })
    })
  }

  async down() {
    this.schema.dropTable('users')
  }
}
