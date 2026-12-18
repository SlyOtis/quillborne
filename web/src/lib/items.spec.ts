import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { get } from 'svelte/store'
import type { Character } from './character.types'

vi.hoisted(() => {
  const values: Record<string, string> = {}
  ;(globalThis as any).localStorage = {
    getItem: (key: string) => values[key] ?? null,
    setItem: (key: string, value: string) => {
      values[key] = value
    },
    removeItem: (key: string) => {
      delete values[key]
    }
  }
})

vi.mock('./api', () => {
  const answer = (revision: number) => Promise.resolve({ revision: revision + 1 })
  return {
    ApiError: class extends Error {},
    putCharacter: (_id: string, _character: Character, revision: number) => answer(revision),
    getCharacter: () => Promise.resolve({ revision: 1 }),
    postCharacterInventory: (_id: string, _item: unknown, revision: number) => answer(revision),
    putCharacterInventory: (_id: string, _itemId: string, _change: unknown, revision: number) => answer(revision),
    deleteCharacterInventory: (_id: string, _itemId: string, revision: number) => answer(revision),
    putCharacterCurrency: (_id: string, _currency: unknown, revision: number) => answer(revision),
    postCampaignChat: () => Promise.resolve('entry-1'),
    getUserName: () => ''
  }
})

vi.mock('./dice', () => ({
  postThrow: () => Promise.resolve()
}))

import dnd5e from '../../public/sources/systems/dnd5e.json'
import { getResolvedCharacter } from './rules/derive'
import { getSheet } from './rules/sheet'
import { getItemGrants } from './resources'
import type { RuleSystem } from './rules/spec.types'
import { getReadPicture } from './ai'
import {
  applyStateToCharacter,
  getCharacterStore,
  getEmptyCharacter,
  getHighestSlot,
  getScrollDc,
  postItem,
  postScrollRead,
  postTrinketRoll,
  getRollLog,
  putTrinkets
} from './engine'

const system = dnd5e as RuleSystem

const druid = (): Character => {
  const character = getEmptyCharacter()
  character.info.name = 'George'
  character.abilities = [{ title: 'Wisdom', score: 18 } as Character['abilities'][number]]
  character.info.spells = { modifier: 'Wisdom', slots: { 1: 4, 2: 3, 3: 3, 4: 3, 5: 1 }, expended: {} } as Character['info']['spells']
  return character
}

let sheet = 0

const opened = () => {
  sheet += 1
  const store = getCharacterStore(`items-${sheet}`, druid())
  applyStateToCharacter(druid(), true)
  return store
}

const resolved = (store: ReturnType<typeof getCharacterStore>) => {
  const character = Object.fromEntries(
    Object.entries(store).filter(([key]) => key !== 'unsubscribe').map(([key, value]) => [key, get(value as any)])
  ) as unknown as Character
  return getResolvedCharacter(system, getSheet(character, system))
}

const dice = (...faces: number[]) => vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => faces.join('\n') + '\n' })))

const scroll = (level: number) => ({
  id: `scroll-${level}`, title: `Spell Scroll of level ${level}`, type: 'scroll', rarity: 'rare' as const, attributes: [], description: '',
  value: { amount: 0, currency: 'gp' as const }, weight: 0, quantity: 1, equippable: false, equipped: false, consumable: true,
  grants: getItemGrants({ spells: [{ name: level === 6 ? "Heroes' Feast" : 'Create Food and Water', level, charges: 0 }] })
})

beforeEach(() => {
  vi.useFakeTimers()
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
  getCharacterStore('local')
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('a spell read from a scroll', () => {
  it('needs no check for a spell within the slots, and a check of ten and its level above them', () => {
    expect(getHighestSlot({ slots: { 1: 4, 5: 1, 6: 0 } } as never)).toBe(5)
    expect(getHighestSlot(undefined)).toBe(0)
    expect(getScrollDc(3, 5)).toBe(0)
    expect(getScrollDc(6, 5)).toBe(16)
  })

  it('casts a 3rd level scroll with no roll and uses the scroll up', async () => {
    const store = opened()
    postItem(scroll(3))
    expect(await postScrollRead(scroll(3), scroll(3).grants.spells[0], resolved(store))).toBe(true)
    expect(get(store.inventory).some((one) => one.id === 'scroll-3')).toBe(false)
  })

  it("reads Heroes' Feast against DC 16 with Wisdom: 12 and +4 casts it, 11 and +4 crumbles it, and the scroll is gone both times", async () => {
    const store = opened()
    postItem(scroll(6))
    dice(12)
    expect(await postScrollRead(scroll(6), scroll(6).grants.spells[0], resolved(store))).toBe(true)
    expect(get(store.inventory).some((one) => one.id === 'scroll-6')).toBe(false)

    postItem(scroll(6))
    dice(11)
    expect(await postScrollRead(scroll(6), scroll(6).grants.spells[0], resolved(store))).toBe(false)
    expect(get(store.inventory).some((one) => one.id === 'scroll-6')).toBe(false)
  })
})

describe('the trinkets from the road', () => {
  it('rolls a die as large as the list and marks the trinket it lands on', async () => {
    const store = opened()
    putTrinkets([{ name: 'A broken shackle cuff' }, { name: 'A tin whistle' }, { name: 'A black crow feather' }])
    dice(2)
    await postTrinketRoll()
    expect(get(store.info).trinket).toBe(1)
    expect(get(getRollLog().rollStore).some((entry) => entry.text.includes('A tin whistle'))).toBe(true)
  })

  it('forgets the rolled trinket when it leaves the list', () => {
    const store = opened()
    putTrinkets([{ name: 'A' }, { name: 'B' }, { name: 'C' }])
    store.info.update((info) => ({ ...info, trinket: 2 }))
    putTrinkets([{ name: 'A' }, { name: 'B' }])
    expect(get(store.info).trinket).toBeUndefined()
  })

  it('keeps the mark on the same trinket when one before it is removed', () => {
    const store = opened()
    putTrinkets([{ name: 'A' }, { name: 'B' }, { name: 'C' }], 2)
    putTrinkets([{ name: 'B' }, { name: 'C' }], 1)
    expect(get(store.info).trinkets?.[get(store.info).trinket ?? -1].name).toBe('C')
  })

  it('marks the rolled trinket when it is added as the rolled one', () => {
    const store = opened()
    putTrinkets([{ name: 'A' }, { name: 'B', note: 'Found in a gate' }], 1)
    expect(get(store.info).trinket).toBe(1)
    expect(get(store.info).trinkets?.[1].note).toBe('Found in a gate')
  })
})

describe('a picture described by a model', () => {
  const clean = (word: string) => word.toLowerCase().trim().slice(0, 24)

  it('fills only what the picture lacks, unless told to, and keeps the tags it had', () => {
    const read = getReadPicture({ url: 'a', title: 'Mine', tags: ['dusk'] }, { title: 'Theirs', description: 'A firbolg at dusk', tags: ['Firbolg', 'dusk'] }, false, clean, 12)
    expect(read).toEqual({ url: 'a', title: 'Mine', description: 'A firbolg at dusk', tags: ['dusk', 'firbolg'] })
    expect(getReadPicture({ url: 'a', title: 'Mine' }, { title: 'Theirs' }, true, clean, 12).title).toBe('Theirs')
  })

  it('leads a map with the map tag and keeps no more tags than allowed', () => {
    const read = getReadPicture({ url: 'm', tags: ['old', 'map'] }, { isMap: true, tags: ['dungeon map', 'ink', 'stone'] }, false, clean, 3)
    expect(read.tags).toEqual(['map', 'old', 'dungeon map'])
  })
})
