import { get, writable } from 'svelte/store'
import { erroneousRoute, resolvedRoute, type RouteGuard } from 'sly-svelte-location-router'
import type { AccessClaim } from './api/generated_auth'
import { holds } from './access'
import { getAbsent, getServiceFailure, pageGuard, type ServiceFailure } from './api'

/** A row as a guard reads it: what the api answered, with the access it answered when asked for it; nothing when the api refused or found nothing. */
export type GuardedRow = { access?: AccessClaim | null } | null

/** Where a guard sends the reader: `open` lets the route open, `missing` is the router's not-found, a path is the row's read view. */
export type GuardAnswer = 'open' | 'missing' | string

let kept: { key: string; row: unknown } | null = null

/** What a guard's read failed with when the service answered neither the row nor 404 or 403; the app draws it in place of the route. */
export const routeError = writable<ServiceFailure | null>(null)

/** What a guard answers for a row the route opens: a row the api did not answer is missing, and a route that only edits needs write on it, else it goes to the row's read view. */
export function getRowGuard(row: GuardedRow, verb: 'read' | 'write', away = ''): GuardAnswer {
  if (!row) return 'missing'
  if (verb === 'read' || holds(row.access, 'write')) return 'open'
  return away || 'missing'
}

/** The row a guard read for the route on screen, handed to its page once so the page does not ask again. */
export function takeGuardRow<T>(key: string): T | null {
  if (!kept || kept.key !== key) return null
  const row = kept.row as T
  kept = null
  return row
}

/** The segments of the path the router is resolving. */
export function getRouteSteps(): string[] {
  return get(resolvedRoute).path.split('/').filter(Boolean)
}

/** Runs a guard's read and answers the router: null opens the route, a path redirects, and a row the api answered 404 or 403 for draws the router's not-found; any other failure is drawn as `routeError` and thrown, never read as a missing row. */
export async function getGuard(key: string, read: () => Promise<GuardedRow>, verb: 'read' | 'write', away = ''): Promise<string | null> {
  const row = await read()
    .catch((error: unknown) => getAbsent(error, null))
    .catch((error: unknown) => {
      routeError.set(getServiceFailure(error))
      throw error
    })
  const answer = getRowGuard(row, verb, away)
  if (answer === 'missing') {
    erroneousRoute.set({ error: 'Not found', path: get(resolvedRoute).path })
    return null
  }
  if (answer !== 'open') return answer
  kept = { key, row }
  return null
}

/** Runs a route's guard, then the page guard for the page it opens: a page whose every read answered no access the last time it ran draws the router's not-found as a denied row does, else the page is entered so its reads are counted under it. */
export function guardPage(page: () => string, guard: RouteGuard): RouteGuard {
  return async () => {
    const answer = await guard()
    if (answer || get(erroneousRoute)) return answer
    const key = page()
    if ((await pageGuard.check(key)) === 'blocked') {
      erroneousRoute.set({ error: 'Not found', path: get(resolvedRoute).path })
      return null
    }
    pageGuard.enter(key)
    return null
  }
}
