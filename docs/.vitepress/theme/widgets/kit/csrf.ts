// POSTs to the PHP lane go through Laravel's web middleware: fetch the session CSRF token once (GET /lane/php/session) and send it as X-CSRF-TOKEN.
import { live } from './live'
let tok: Promise<string> | undefined
export const csrf = () => (tok ??= live('/lane/php/session').then((h) => h.json?.csrf_token ?? '').catch(() => ((tok = undefined), '')))
export const lh = async (lane: string): Promise<Record<string, string>> => (lane === 'php' ? { 'X-CSRF-TOKEN': await csrf() } : {})
