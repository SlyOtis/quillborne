import { describe, expect, it, vi } from 'vitest'
import { get, writable } from 'svelte/store'

vi.mock('sly-svelte-location-router', () => ({
  erroneousRoute: writable(null),
  resolvedRoute: writable({ path: '/main/spells/s1', segments: ['main', 'spells', 's1'] })
}))

import { erroneousRoute } from 'sly-svelte-location-router'
import { ACCESS_MEMBER, ACCESS_OWNER, ACCESS_READ, ACCESS_WRITE } from './api/generated_auth'
import { getGuard, getRowGuard, routeError, takeGuardRow } from './guard'
import { ApiError } from './api'

const row = (access: number) => ({ id: 's1', access: { access } as never })
const holder = row(ACCESS_OWNER | ACCESS_WRITE | ACCESS_READ)
const reader = row(ACCESS_READ | ACCESS_MEMBER)

const KINDS = [
  { kind: 'campaign', away: '/main/campaign/s1' },
  { kind: 'character', away: '/main/character/s1' },
  { kind: 'vehicle', away: '/main/vehicles/s1' },
  { kind: 'monster', away: '/main/monsters/s1' },
  { kind: 'spell', away: '/main/spells/s1' },
  { kind: 'resource', away: '/main/entries/s1' },
  { kind: 'profile', away: '/main/player/s1' }
]

describe('the guard of a route that opens one row', () => {
  for (const { kind, away } of KINDS) {
    it(`opens the ${kind} for its holder and for a reader, and sends a stranger the api refused to not found`, () => {
      expect(getRowGuard(holder, 'read')).toBe('open')
      expect(getRowGuard(reader, 'read')).toBe('open')
      expect(getRowGuard(null, 'read', away)).toBe('missing')
    })

    it(`opens the edit route of the ${kind} only for a holder of write, and sends a reader to the row it reads`, () => {
      expect(getRowGuard(holder, 'write', away)).toBe('open')
      expect(getRowGuard(reader, 'write', away)).toBe(away)
      expect(getRowGuard(null, 'write', away)).toBe('missing')
    })
  }
})

describe('the guard as the router meets it', () => {
  it('lets a holder in and hands the row it read to the page once', async () => {
    expect(await getGuard('spell/s1', async () => holder, 'read')).toBeNull()
    expect(get(erroneousRoute)).toBeNull()
    expect(takeGuardRow('spell/s1')).toBe(holder)
    expect(takeGuardRow('spell/s1')).toBeNull()
  })

  it('draws the router not found for a row the api refused, whether it answered 404 or 403', async () => {
    expect(await getGuard('spell/s1', async () => null, 'read')).toBeNull()
    expect(get(erroneousRoute)).toEqual({ error: 'Not found', path: '/main/spells/s1' })
    erroneousRoute.set(null)
    for (const status of [404, 403]) {
      expect(await getGuard('spell/s1', () => Promise.reject(new ApiError(status, 'refused')), 'read')).toBeNull()
      expect(get(erroneousRoute)).toEqual({ error: 'Not found', path: '/main/spells/s1' })
      erroneousRoute.set(null)
    }
  })

  it('draws a 500 or a read that got no answer as the failure it is, never as a missing row', async () => {
    for (const failure of [new ApiError(500, 'broke'), new ApiError(0, 'Failed to fetch')]) {
      await expect(getGuard('spell/s1', () => Promise.reject(failure), 'read')).rejects.toBe(failure)
      expect(get(erroneousRoute)).toBeNull()
      expect(get(routeError)).toEqual({ status: failure.status, message: failure.message })
      routeError.set(null)
    }
  })

  it('sends a reader without write from the builder to the row it reads', async () => {
    expect(await getGuard('spell/s1', async () => reader, 'write', '/main/spells/s1')).toBe('/main/spells/s1')
    expect(takeGuardRow('spell/s1')).toBeNull()
  })
})
