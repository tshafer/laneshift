export interface LaneshiftRoute {
  path: string
  lane: string
  methods?: string[]
  shadow?: boolean
  rate_limit?: { max: number; window: number }
  canary?: Record<string, unknown>
  shadow_lane?: string
  cache?: { ttl: number; vary?: string[]; tags?: string[] }
}
export interface LaneshiftConfig {
  /** Where AdonisJS itself listens */
  app_url: string
  /** Any names; `capabilities` are docs/ANY-TO-ANY.md §3 keys. */
  lanes?: Record<string, { url: string; capabilities?: string[] }>
  /** The lane name AdonisJS has, default "node" */
  origin?: string
  /** Paths only the origin can serve (login, logout): they never move */
  pins?: { path: string; methods?: string[]; reason?: string }[]
  routes?: LaneshiftRoute[]
  fallback_lane?: string
  [key: string]: unknown
}
export declare function defineConfig(config: LaneshiftConfig): LaneshiftConfig
export declare function toProxyConfig(config: LaneshiftConfig): Record<string, unknown>
export declare const stubsRoot: string
export declare function configure(command: unknown): Promise<void>
