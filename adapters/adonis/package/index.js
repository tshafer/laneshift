export { toProxyConfig } from './proxy_config.js'
export const stubsRoot = import.meta.dirname + '/stubs'
export const defineConfig = (config) => config

/** `node ace configure laneshift-adonis` */
export async function configure(command) {
  const codemods = await command.createCodemods()
  await codemods.makeUsingStub(stubsRoot, 'config/laneshift.stub', {})
  await codemods.updateRcFile((rc) => rc.addCommand('laneshift-adonis/commands'))
  await codemods.registerMiddleware('server', [{ path: 'laneshift-adonis/request_middleware' }])
}
