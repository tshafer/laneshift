import { dirname } from 'node:path'
import { mkdir, rename, writeFile } from 'node:fs/promises'
import { BaseCommand, flags } from '@adonisjs/core/ace'
import { toProxyConfig } from '../proxy_config.js'

export default class ExportConfig extends BaseCommand {
  static commandName = 'laneshift:export-config'
  static description = 'Export config/laneshift.ts to the JSON file laneshift-proxy reads'
  static options = { startApp: true }

  static {
    flags.string({ description: 'Output file (default tmp/laneshift/config.json)' })(this.prototype, 'path')
  }

  async run() {
    const config = this.app.config.get('laneshift')
    if (!config) {
      this.logger.error('config/laneshift.ts is missing. Run: node ace configure laneshift-adonis')
      this.exitCode = 1
      return
    }

    let json
    try {
      json = toProxyConfig(config)
    } catch (error) {
      this.logger.error(error.message)
      this.exitCode = 1
      return
    }

    const path = this.path ?? this.app.tmpPath('laneshift/config.json')
    await mkdir(dirname(path), { recursive: true })
    // Write then rename: the proxy hot-reloads this file and must not see half of it.
    // 0600 because console.token may be in it.
    await writeFile(`${path}.tmp`, JSON.stringify(json, null, 2) + '\n', { mode: 0o600 })
    await rename(`${path}.tmp`, path)
    this.logger.success(`${json.routes.length} route(s) written to ${path}`)
  }
}
