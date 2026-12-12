export interface LaneshiftRoute {
  path: string
  lane: string
  methods?: string[]
  shadow?: boolean
  rate_limit?: { max: number; window: number }
  canary?: Record<string, unknown>
  cache?: { ttl: number; vary?: string[]; tags?: string[] }
}
export interface LaneshiftConfig {
  /** Where AdonisJS itself listens */
  app_url: string
  lanes?: Record<string, { url: string }>
  routes?: LaneshiftRoute[]
  fallback_lane?: string
  [key: string]: unknown
}
export declare function defineConfig(config: LaneshiftConfig): LaneshiftConfig
export declare function toProxyConfig(config: LaneshiftConfig): Record<string, unknown>
export declare const stubsRoot: string
export declare function configure(command: unknown): Promise<void>
