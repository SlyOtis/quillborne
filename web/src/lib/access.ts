import { ACCESS_OWNER, ACCESS_READ, ACCESS_WRITE, type AccessClaim } from './api/generated_auth'

const VERBS: Record<string, number> = { read: ACCESS_READ, write: ACCESS_WRITE, owner: ACCESS_OWNER }

/** Whether the access a reader holds on a row carries the verb a tool names, `read`, `write` or `owner`. */
export function holds(access: AccessClaim | null | undefined, verb: string): boolean {
  const bit = VERBS[verb] ?? 0
  return bit !== 0 && ((access?.access ?? 0) & bit) === bit
}
