// §18 feature flags. Evaluation order is the contract's: not enabled -> off; user in users -> on; lanes filter; percentage; guest -> off; crc32 bucket.
import { crc32 } from './hash.ts'
export interface Flag { enabled: boolean; percentage: number; users: string[]; lanes: string[] }
export type Who = { id: string | null }
export const bucket = (name: string, user: string) => crc32(`${name}:${user}`) % 100
export function evaluate(name: string, f: Flag, lane: string, who: Who): { on: boolean; reason: string; bucket?: number } {
  if (!f.enabled) return { on: false, reason: 'flag disabled' }
  if (who.id !== null && f.users.includes(who.id)) return { on: true, reason: 'user in users[]' }
  if (f.lanes.length && !f.lanes.includes(lane)) return { on: false, reason: `lane ${lane} not in lanes[]` }
  if (f.percentage >= 100) return { on: true, reason: 'percentage >= 100' }
  if (f.percentage <= 0) return { on: false, reason: 'percentage <= 0' }
  if (who.id === null) return { on: false, reason: 'guest never in a partial rollout' }
  const b = bucket(name, who.id)
  return { on: b < f.percentage, reason: `crc32("${name}:${who.id}") % 100 = ${b} ${b < f.percentage ? '<' : '>='} ${f.percentage}`, bucket: b }
}
export const phpArr = (f: Flag) => `['enabled' => ${f.enabled}, 'percentage' => ${f.percentage}, 'users' => [${f.users.map((u) => `'${u}'`).join(', ')}], 'lanes' => [${f.lanes.map((u) => `'${u}'`).join(', ')}]]`
