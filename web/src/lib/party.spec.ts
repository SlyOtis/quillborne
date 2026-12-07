import { describe, expect, it, vi } from 'vitest'

const wire = vi.hoisted(() => ({ calls: [] as { route: string; revision: number }[], stash: { revision: 0, items: [] as { id: string }[], coin: { gp: 10 } } }))

vi.mock('./api', () => ({
  ApiError: class extends Error {},
  getStashStream: vi.fn(),
  putStash: vi.fn(async (_campaign: string, held: typeof wire.stash, revision: number) => {
    wire.calls.push({ route: 'put', revision })
    return (wire.stash = { ...wire.stash, ...held, revision: revision + 1 })
  }),
  postStashItem: vi.fn(async (_campaign: string, item: { id: string }, revision: number) => {
    wire.calls.push({ route: 'add', revision })
    return (wire.stash = { ...wire.stash, items: [...wire.stash.items, item], revision: revision + 1 })
  })
}))

vi.mock('./engine', () => ({ postStashMove: vi.fn() }))

import type { PartyStash } from './api'
import type { CharacterInventoryItem } from './character.types'
import { Party, getPurseChange, getShiftedPurse } from './party.svelte'

describe('a purse moved by coin typed in', () => {
  const coins = ['pp', 'gp', 'sp'] as const

  it('floors what is typed, leaves out coins of none, and never goes below zero', () => {
    expect(getPurseChange({ gp: 2.7, sp: 0, pp: -1 }, [...coins])).toEqual({ gp: 2 })
    expect(getShiftedPurse({ gp: 5, sp: 3 }, { gp: 2, sp: 9 }, -1, [...coins])).toEqual({ pp: 0, gp: 3, sp: 0 })
    expect(getShiftedPurse({ gp: 5 }, { pp: 1 }, 1, [...coins])).toEqual({ pp: 1, gp: 5, sp: 0 })
  })
})

describe('the party inventory of a campaign', () => {
  it('opens an unopened stash once, then adds each item on the revision the last answer gave', async () => {
    const party = new Party('ember')
    party.stash = { ...wire.stash, items: [], coin: { gp: 10 } } as unknown as PartyStash

    expect(await party.add([{ id: 'rope' }, { id: 'torch' }] as CharacterInventoryItem[], 'Added.')).toBe(true)
    expect(wire.calls).toEqual([
      { route: 'put', revision: 0 },
      { route: 'add', revision: 1 },
      { route: 'add', revision: 2 }
    ])
    expect(party.stash?.items.map((one) => one.id)).toEqual(['rope', 'torch'])
    expect([party.told, party.moving]).toEqual(['Added.', false])
  })
})
