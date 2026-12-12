export declare class UndecodableSession extends Error {
  status: number
}
export interface LaravelSession {
  id: string
  data: Record<string, any>
  userId: string | null
  csrfToken: string
}
export interface LaravelOptions {
  appKey: string
  previousKeys?: string[]
  cookie?: string
  guard?: string
  /** An ioredis-like client, for redis sessions and the cache */
  redis?: {
    getBuffer(key: string): Promise<Buffer | null>
    set(...args: any[]): Promise<unknown>
    del(key: string): Promise<unknown>
  }
  /** The database driver: one row of the sessions table */
  readRow?: (id: string) => Promise<{ payload: string; last_activity: number } | undefined | null>
  /** config('cache.prefix'); required with redis (plus the redis prefix, if the client does not add it) */
  prefix?: string
  /** SESSION_LIFETIME in minutes */
  lifetime?: number
}
export declare function createLaravel(options: LaravelOptions): {
  session(cookieHeader: string | undefined): Promise<LaravelSession | null>
  verifyCsrf(
    request: { method: string; headers: Record<string, any>; body?: Record<string, any> },
    session: LaravelSession | null
  ): boolean
  decryptCookie(name: string, value: string): string | null
  cache: {
    get(key: string): Promise<any>
    put(key: string, value: unknown, seconds: number): Promise<void>
    forget(key: string): Promise<void>
  }
}
export declare function unserialize(input: string | Buffer, options?: { bytes?: boolean }): any
export declare function serialize(value: unknown): string
