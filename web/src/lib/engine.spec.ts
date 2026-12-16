import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { get } from 'svelte/store'
import type { Character, CharacterSpell, Feat } from './character.types'

const wire = vi.hoisted(() => {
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

  return {
    updates: [] as Array<{ id: string, character: Character, revision?: number }>,
    items: [] as Array<{ route: string, id: string, revision: number, body?: unknown }>,
    refuse: false,
    stale: 0,
    stored: 4
  }
})

vi.mock('./api', () => {
  class ApiError extends Error {
    constructor(public status: number, message: string) {
      super(message)
    }
  }
  const answer = (route: string, id: string, revision: number, body?: unknown) => {
    if (wire.stale > 0) {
      wire.stale -= 1
      return Promise.reject(new ApiError(409, 'The sheet changed since you opened it'))
    }
    wire.items.push({ route, id, revision, body })
    return Promise.resolve({ revision: revision + 1 })
  }
  return {
    ApiError,
    putCharacter: (id: string, character: Character, revision: number) => {
      if (wire.refuse) return Promise.reject(new Error('permission-denied'))
      if (wire.stale > 0) return answer('sheet', id, revision)
      wire.updates.push({ id, character, revision })
      return Promise.resolve({ revision: revision + 1 })
    },
    getCharacter: () => Promise.resolve({ revision: wire.stored }),
    postCharacterInventory: (id: string, item: unknown, revision: number) => answer('add', id, revision, item),
    putCharacterInventory: (id: string, itemId: string, change: unknown, revision: number) => answer('set', id, revision, { itemId, change }),
    deleteCharacterInventory: (id: string, itemId: string, revision: number) => answer('remove', id, revision, itemId),
    putCharacterCurrency: (id: string, currency: unknown, revision: number) => answer('currency', id, revision, currency),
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
import type { RuleSystem, RuleSystemOverlay } from './rules/spec.types'
import cosmicOmen from '../../public/sources/systems/stars-cosmic-omen.json'
import { getMergedSystem } from './rules/system'
import {
  getHeldAfterOmens,
  getOmenReading,
  getRestOmens,
  applyStateToCharacter,
  characterWriteError,
  deleteCondition,
  deleteItem,
  getCharacterStore,
  getEmptyCharacter,
  deleteHeld,
  getCastDice,
  getCastingLines,
  getConcentrationDc,
  getFeatLeft,
  getHeld,
  getHeldAfterCast,
  getLeast,
  getRestedFeats,
  getSpellCasting,
  getSpentFeats,
  getRouteItem,
  getStampedEntries,
  getCountedEntry,
  getUseLine,
  getStatisticLines,
  putFeatureSpent,
  putStatistics,
  postSpell,
  getWrittenInventory,
  isActionReady,
  postCast,
  postFeatureUse,
  postTurn,
  putActionUsed,
  putNotes,
  putSpell,
  rollConcentration,
  postItem,
  postItemCast,
  putEquipped,
  putLoadedCharacter,
  postItemUse,
  postLongRest,
  postRecharge,
  postShortRest,
  putCondition,
  putDamage,
  putDeathSave,
  putDeathSaves,
  getHeldAfterLongRest,
  getHitDieHealing,
  putHealing,
  putItem,
  putSlots,
  putTemporaryHitPoints,
  setCharacterReadOnly,
  getRollLog,
  postSaveCall,
  putSuperCrit,
  rollAttack,
  rollDamage,
  superCrits,
  rollTally,
  putRollTally,
  deleteRollLog
} from './engine'

const vault = (): Character => {
  const character = getEmptyCharacter()
  character.info.name = 'Testy'
  character.info.hp = { current: 22, max: 30, temporary: 0 }
  return character
}

let sheet = 0

const opened = () => {
  sheet += 1
  const store = getCharacterStore(`char-${sheet}`, vault())
  applyStateToCharacter(vault(), true)
  return { id: `char-${sheet}`, store }
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
  getCharacterStore('local')
  wire.updates.length = 0
  wire.items.length = 0
  wire.refuse = false
  wire.stale = 0
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('a sheet edit reaching the character document', () => {
  it('writes nothing while the sheet is only opening', () => {
    getCharacterStore('char-opening', vault())
    vi.advanceTimersByTime(2000)

    expect(wire.updates).toEqual([])
  })

  it('writes nothing back for the document the sheet was loaded from', () => {
    opened()
    vi.advanceTimersByTime(2000)

    expect(wire.updates).toEqual([])
  })

  it('writes one document for one slider drag, carrying the value the drag settled on', () => {
    const { id, store } = opened()

    for (const current of [21, 19, 16, 14, 12]) {
      store.info.update((info) => ({ ...info, hp: { ...info.hp, current } }))
      vi.advanceTimersByTime(100)
    }
    expect(wire.updates).toEqual([])

    vi.advanceTimersByTime(600)

    expect(wire.updates).toHaveLength(1)
    expect(wire.updates[0].id).toBe(id)
    expect(wire.updates[0].character.info.hp.current).toBe(12)
    expect(wire.updates[0].character.info.name).toBe('Testy')
  })

  it('writes the whole character, so the second browser reads every part back', () => {
    const { store } = opened()

    store.info.update((info) => ({ ...info, ac: 15 }))
    vi.advanceTimersByTime(600)

    expect(Object.keys(wire.updates[0].character).sort()).toEqual(Object.keys(getEmptyCharacter()).sort())
    expect(wire.updates[0].character.info.ac).toBe(15)
  })

  it('writes a state once, not again on the next settle', async () => {
    const { store } = opened()

    store.info.update((info) => ({ ...info, ac: 15 }))
    await vi.advanceTimersByTimeAsync(600)
    store.info.update((info) => ({ ...info, ac: 15 }))
    await vi.advanceTimersByTimeAsync(600)

    expect(wire.updates).toHaveLength(1)
  })

  it('flushes a pending edit before the sheet turns to another character', () => {
    const { id, store } = opened()

    store.info.update((info) => ({ ...info, ac: 15 }))
    getCharacterStore('char-next', vault())

    expect(wire.updates.map((entry) => entry.id)).toEqual([id])
  })

  it('never writes a sheet held read only, and writes again once the next sheet opens', () => {
    const { store } = opened()
    setCharacterReadOnly(true)

    store.info.update((info) => ({ ...info, ac: 15 }))
    vi.advanceTimersByTime(2000)
    expect(wire.updates).toEqual([])

    const next = opened()
    next.store.info.update((info) => ({ ...info, ac: 16 }))
    vi.advanceTimersByTime(600)

    expect(wire.updates.map((entry) => entry.id)).toEqual([next.id])
  })

  it('never writes the local sheet, which lives in this browser alone', () => {
    const store = getCharacterStore('local')

    store.info.update((info) => ({ ...info, ac: 15 }))
    vi.advanceTimersByTime(2000)

    expect(wire.updates).toEqual([])
  })

  it('raises the alarm when the vault refuses the write, and clears it when the next lands', async () => {
    const { store } = opened()

    wire.refuse = true
    store.info.update((info) => ({ ...info, ac: 15 }))
    await vi.advanceTimersByTimeAsync(600)
    expect(get(characterWriteError)).toBe('That change did not reach the vault. The next change tries again.')

    wire.refuse = false
    store.info.update((info) => ({ ...info, ac: 16 }))
    await vi.advanceTimersByTimeAsync(600)

    expect(get(characterWriteError)).toBe('')
    expect(wire.updates).toHaveLength(1)
    expect(wire.updates[0].character.info.ac).toBe(16)
  })
})

const system = dnd5e as unknown as RuleSystem

const rules = (store: ReturnType<typeof getCharacterStore>) => {
  const character = Object.fromEntries(
    Object.entries(store).filter(([key]) => key !== 'unsubscribe').map(([key, value]) => [key, get(value as any)])
  ) as unknown as Character
  return getResolvedCharacter(system, getSheet(character, system))
}

const hp = (store: ReturnType<typeof getCharacterStore>) => get(store.info).hp

describe('hit points taken and given back', () => {
  it('eats temporary hit points before the current ones', () => {
    const { store } = opened()
    putTemporaryHitPoints(5)
    putDamage(8)

    expect(hp(store)).toMatchObject({ current: 19, temporary: 0 })
  })

  it('never drops below zero', () => {
    const { store } = opened()
    putDamage(100)

    expect(hp(store).current).toBe(0)
  })

  it('caps healing at the maximum and clears the death saves', () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, hp: { ...info.hp, current: 0, deathSaves: { successes: 2, failures: 1 } } }))
    putHealing(100)

    expect(hp(store)).toMatchObject({ current: 30, deathSaves: { successes: 0, failures: 0 } })
  })

  it('keeps the higher temporary hit points rather than stacking them', () => {
    const { store } = opened()
    putTemporaryHitPoints(6)
    putTemporaryHitPoints(4)
    expect(hp(store).temporary).toBe(6)

    putTemporaryHitPoints(9)
    expect(hp(store).temporary).toBe(9)
  })

  it('ends concentration when damage takes the character to zero, temporary hit points first', () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, held: [{ id: 'heroism', title: 'Heroism', kind: 'concentration' }, { id: 'starryDragon', title: 'Dragon', kind: 'form' }] }))
    putTemporaryHitPoints(5)
    putDamage(26)
    expect(hp(store).current).toBe(1)
    expect(get(store.info).held?.[0]).toMatchObject({ id: 'heroism', damage: 26 })

    putDamage(1)
    expect(hp(store).current).toBe(0)
    expect(get(store.info).held).toEqual([{ id: 'starryDragon', title: 'Dragon', kind: 'form' }])
  })
})

describe('a death save rolled at zero hit points', () => {
  const dying = () => {
    const opening = opened()
    opening.store.info.update((info) => ({ ...info, hp: { ...info.hp, current: 0 } }))
    return opening.store
  }

  it('counts ten or more as a success and less as a failure', () => {
    const store = dying()
    putDeathSave(10, rules(store).scope)
    putDeathSave(9, rules(store).scope)

    expect(hp(store).deathSaves).toEqual({ successes: 1, failures: 1 })
  })

  it('counts a natural one as two failures and stops at three', () => {
    const store = dying()
    putDeathSave(1, rules(store).scope)
    putDeathSave(1, rules(store).scope)

    expect(hp(store).deathSaves).toEqual({ successes: 0, failures: 3 })
  })

  it('brings the character back with one hit point on a natural twenty', () => {
    const store = dying()
    putDeathSave(5, rules(store).scope)
    putDeathSave(20, rules(store).scope)

    expect(hp(store)).toMatchObject({ current: 1, deathSaves: { successes: 0, failures: 0 } })
  })

  it('sets the saves by hand within the most the system allows', () => {
    const store = dying()
    putDeathSaves(2, 5, rules(store).scope)

    expect(hp(store).deathSaves).toEqual({ successes: 2, failures: 3 })
  })
})

describe('hit dice and the rests', () => {
  it('heals the roll and Constitution per die, doubled when an item grants the doubling', () => {
    const { store } = opened()
    store.abilities.set([{ id: 'con', title: 'Constitution', score: 14, modifier: 2 }])
    const plain = rules(store).scope
    expect(getHitDieHealing(7, 2, plain)).toBe(11)

    expect(plain['derived.hitDieMultiplier']).toBe(1)

    const doubled = getResolvedCharacter(system, { systems: ['dnd5e'], level: 1, attributes: { con: 14 }, proficiencies: {}, pools: {}, bonuses: { hitDieDoubling: 1 }, reaches: {} }).scope
    expect(doubled['derived.hitDieMultiplier']).toBe(2)
    expect(getHitDieHealing(7, 2, doubled)).toBe(22)
  })

  it('ends concentration and forms on a long rest and keeps what lasts on its own', () => {
    expect(getHeldAfterLongRest([
      { id: 'heroism', title: 'Heroism', kind: 'concentration' },
      { id: 'starryDragon', title: 'Dragon', kind: 'form' },
      { id: 'mageArmor', title: 'Mage Armor', kind: 'spell' },
      { id: 'omen', title: 'Cosmic Omen: Weal', kind: 'omen' }
    ]).map((one) => one.id)).toEqual(['mageArmor', 'omen'])
  })
})

describe('spell slots spent and restored', () => {
  const caster = () => {
    const opening = opened()
    opening.store.info.update((info) => ({ ...info, spells: { modifier: 'wis', slots: { 1: 2, 2: 1 } } }))
    return opening.store
  }

  it('spends one slot of the level a spell is cast at, and refuses when none is left', async () => {
    const store = caster()
    const spell = { id: 'bless', title: 'Bless', level: 1, prepared: true }

    expect(await postCast(spell, 2, null)).toBe(true)
    expect(await postCast(spell, 2, null)).toBe(false)
    expect(get(store.info).spells?.expended).toEqual({ 2: 1 })
  })

  it('spends no slot for a cantrip', async () => {
    const store = caster()

    expect(await postCast({ id: 'light', title: 'Light', level: 0, prepared: true }, 0, null)).toBe(true)
    expect(get(store.info).spells?.expended).toBeUndefined()
  })

  it('clamps a pip toggle between none and the level maximum', () => {
    const store = caster()
    putSlots(5, 1)
    expect(get(store.info).spells?.expended?.[1]).toBe(2)
    putSlots(-1, 1)
    expect(get(store.info).spells?.expended?.[1]).toBe(0)
  })

  it('reads the save DC and the attack bonus off the spellcasting ability', () => {
    const store = caster()
    store.abilities.set([{ id: 'wisdom', title: 'Wisdom', score: 16, modifier: 3 }])
    const { scope } = rules(store)

    expect(scope['derived.spellSaveDc']).toBe(13)
    expect(scope['derived.spellAttack']).toBe(5)
  })
})

describe('resting', () => {
  const tired = () => {
    const opening = opened()
    opening.store.info.update((info) => ({
      ...info,
      level: 4,
      class: { name: 'Cleric', hitDice: { amount: 4, die: 8 } },
      hp: { current: 5, max: 30, temporary: 3, hitDiceSpent: 3, deathSaves: { successes: 1, failures: 1 } },
      spells: { modifier: 'wis', slots: { 1: 4 }, expended: { 1: 3 } },
      slots: { title: 'Pact', description: '', amount: 2, expended: 2, regainedAt: 'short rest' }
    }))
    opening.store.special.set({ name: 'Channel Divinity', regain: 'Short rest', current: 0, max: 1 })
    return opening.store
  }

  it('spends hit dice on a short rest, never more than remain, and heals what they roll', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => '6\n' })))
    const store = tired()
    const { spend, healing } = await postShortRest(3, rules(store))
    vi.unstubAllGlobals()

    expect(spend).toBe(1)
    expect(healing).toBe(6)
    expect(hp(store)).toMatchObject({ current: 11, hitDiceSpent: 4 })
    expect(get(store.info).slots?.expended).toBe(0)
    expect(get(store.info).spells?.expended).toEqual({ 1: 3 })
    expect(get(store.special).current).toBe(1)
  })

  it('restores hit points, slots and half the hit dice on a long rest', () => {
    const store = tired()
    postLongRest(rules(store))

    expect(hp(store)).toMatchObject({ current: 30, temporary: 0, hitDiceSpent: 1, deathSaves: { successes: 0, failures: 0 } })
    expect(get(store.info).spells?.expended).toEqual({})
    expect(get(store.info).slots?.expended).toBe(0)
    expect(get(store.special).current).toBe(1)
  })
})

describe('conditions and items', () => {
  it('sets an exhaustion level on the one condition and removes it by title', () => {
    const { store } = opened()
    putCondition({ title: 'Exhaustion', level: 1 })
    putCondition({ title: 'Exhaustion', level: 2 })
    expect(get(store.info).conditions).toEqual([{ title: 'Exhaustion', level: 2 }])

    deleteCondition('exhaustion')
    expect(get(store.info).conditions).toEqual([])
  })

  it('removes an item by its id, or once its quantity reaches zero', () => {
    const { store } = opened()
    const item = {
      id: 'rope', title: 'Rope', type: 'misc', rarity: 'common' as const, attributes: [], description: '',
      value: { amount: 1, currency: 'gp' as const }, weight: 10, quantity: 2, equippable: true, equipped: false
    }
    postItem(item)
    postItem({ ...item, id: 'torch', title: 'Torch' })
    putItem({ ...item, quantity: 1 })
    expect(get(store.inventory).map((one) => [one.id, one.quantity])).toEqual([['rope', 1], ['torch', 2]])

    putItem({ ...item, quantity: 0 })
    deleteItem('torch')
    expect(get(store.inventory)).toEqual([])
  })
})

describe('a druid and cleric casting through two classes', () => {
  const george = () => {
    const opening = opened()
    opening.store.info.update((info) => ({
      ...info,
      level: 9,
      spells: {
        modifier: 'wis',
        slots: { 1: 4, 2: 3, 3: 3, 4: 3, 5: 1 },
        classes: [
          { id: 'druid', title: 'Druid', ability: 'wis' },
          { id: 'cleric', title: 'Cleric', ability: 'wis', bonus: 1, note: 'Amulet of the Devout' }
        ]
      }
    }))
    opening.store.abilities.set([
      { id: 'con', title: 'Constitution', score: 14, modifier: 2 },
      { id: 'wis', title: 'Wisdom', score: 19, modifier: 4 }
    ])
    return opening.store
  }

  it('reads a save DC and an attack for each class, the amulet raising the cleric alone', () => {
    const store = george()
    const lines = getCastingLines(get(store.info).spells, rules(store))

    expect(lines.map(({ id, saveDc, attack }) => ({ id, saveDc, attack }))).toEqual([
      { id: 'druid', saveDc: 16, attack: 8 },
      { id: 'cleric', saveDc: 17, attack: 9 }
    ])
  })

  it('casts a spell with its class, and a spell of no class with the one the system derives', () => {
    const store = george()
    const resolved = rules(store)
    const lines = getCastingLines(get(store.info).spells, resolved)

    expect(getSpellCasting({ class: 'cleric' }, lines, resolved.scope)).toEqual({ saveDc: 17, attack: 9 })
    expect(getSpellCasting({}, lines, resolved.scope)).toEqual({ saveDc: 16, attack: 8 })
  })

  it('adds the higher level dice once for each slot level above the spell', () => {
    const cure = [{ amount: 1, dice: 8, type: '', bonus: 4 }]
    const higher = [{ amount: 1, dice: 8, type: '', bonus: 0 }]

    expect(getCastDice(cure, higher, 1, 5)).toEqual([{ amount: 5, dice: 8, type: '', bonus: 4 }])
    expect(getCastDice(cure, higher, 1, 1)).toEqual(cure)
    expect(getCastDice(cure, undefined, 1, 5)).toEqual(cure)
  })

  it('spends a slot of the level picked, not the spell level', async () => {
    const store = george()
    const bolt = { id: 'guiding-bolt', title: 'Guiding Bolt', level: 1, prepared: true }

    expect(await postCast(bolt, 3, null)).toBe(true)
    expect(get(store.info).spells?.expended).toEqual({ 3: 1 })
  })

  it('keeps an always prepared spell prepared', () => {
    const store = george()
    const sanctuary = { id: 'sanctuary', title: 'Sanctuary', level: 1, prepared: true, alwaysPrepared: true }
    store.spells.set([sanctuary])
    putSpell({ ...sanctuary, prepared: false })

    expect(get(store.spells)[0].prepared).toBe(true)
  })
})

describe('concentration held and lost', () => {
  const heroism = { id: 'heroism', title: 'Heroism', level: 1, prepared: true, concentration: true }
  const bless = { id: 'bless', title: 'Bless', level: 1, prepared: true, concentration: true }

  it('holds one concentration spell, the next cast ending the one before', () => {
    const held = getHeldAfterCast(getHeldAfterCast([], heroism), bless)

    expect(held).toEqual([{ id: 'bless', title: 'Bless', kind: 'concentration' }])
  })

  it('keeps a lasting spell beside concentration, and leaves the held list alone for an instant spell', () => {
    const shillelagh = { id: 'shillelagh', title: 'Shillelagh', level: 0, prepared: true, lasts: true }
    const held = getHeldAfterCast(getHeldAfterCast([], heroism), shillelagh)

    expect(held.map((one) => one.kind)).toEqual(['concentration', 'spell'])
    expect(getHeldAfterCast(held, { id: 'guidance', title: 'Guidance', level: 0, prepared: true })).toBe(held)
  })

  it('sets the DC at 10 or half the damage, whichever is higher', () => {
    

    expect(getConcentrationDc(system, 14)).toBe(10)
    expect(getConcentrationDc(system, 23)).toBe(11)
    expect(getConcentrationDc(system, 30)).toBe(15)
  })

  it('drops the spell by hand', () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, held: [{ id: 'heroism', title: 'Heroism', kind: 'concentration' }] }))
    deleteHeld('heroism')

    expect(get(store.info).held).toEqual([])
  })

  it('waits on a save after damage, and drops the spell when a 7 plus Constitution misses DC 10', async () => {
    const { store } = opened()
    store.abilities.set([{ id: 'con', title: 'Constitution', score: 14, modifier: 2 }])
    store.info.update((info) => ({ ...info, held: [{ id: 'heroism', title: 'Heroism', kind: 'concentration' }] }))
    putDamage(14)
    expect(get(store.info).held?.[0].damage).toBe(14)

    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => '7\n' })))
    const kept = await rollConcentration(rules(store))
    vi.unstubAllGlobals()

    expect(kept).toBe(false)
    expect(get(store.info).held).toEqual([])
  })

  it('keeps the spell in Dragon form, where the 7 counts as 10', async () => {
    const { store } = opened()
    store.abilities.set([{ id: 'con', title: 'Constitution', score: 14, modifier: 2 }])
    store.info.update((info) => ({
      ...info,
      held: [
        { id: 'heroism', title: 'Heroism', kind: 'concentration', damage: 14 },
        { id: 'starryDragon', title: 'Dragon', kind: 'form', until: Date.now() + 60000 }
      ]
    }))

    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => '7\n' })))
    const kept = await rollConcentration(rules(store))
    vi.unstubAllGlobals()

    expect(kept).toBe(true)
    expect(get(store.info).held?.[0]).toEqual({ id: 'heroism', title: 'Heroism', kind: 'concentration' })
  })
})

describe('limited features spent and regained', () => {
  const feats = (): Feat[] => [
    { id: 'wild-shape', level: 2, source: 'class', title: 'Wild Shape', description: '', uses: { max: 2, spent: 0, recharge: 'shortRest' } },
    {
      id: 'starry-form', level: 2, source: 'subclass', title: 'Starry Form', description: '',
      uses: { max: 0, spent: 0, recharge: 'shortRest', pool: 'wild-shape', options: [{ id: 'dragon', title: 'Dragon', form: 'starryDragon' }] }
    },
    {
      id: 'firbolg-magic', level: 1, source: 'base', title: 'Firbolg Magic', description: '',
      uses: { max: 0, spent: 0, recharge: 'shortRest', options: [{ id: 'detect-magic', title: 'Detect Magic', max: 1, spent: 0 }, { id: 'disguise-self', title: 'Disguise Self', max: 1, spent: 0 }] }
    },
    { id: 'hidden-step', level: 1, source: 'base', title: 'Hidden Step', description: '', uses: { max: 4, spent: 3, recharge: 'longRest' } }
  ]

  it('spends a use until none is left', () => {
    const once = getSpentFeats(feats(), 'hidden-step')!

    expect(getFeatLeft(once, once[3])).toBe(0)
    expect(getSpentFeats(once, 'hidden-step')).toBeNull()
  })

  it('spends a Wild Shape use when Starry Form is taken', () => {
    const next = getSpentFeats(feats(), 'starry-form', 'dragon')!

    expect(next[0].uses?.spent).toBe(1)
    expect(getFeatLeft(next, next[1])).toBe(1)
  })

  it('spends an option of its own uses apart from its sibling', () => {
    const next = getSpentFeats(feats(), 'firbolg-magic', 'detect-magic')!
    const [detect, disguise] = next[2].uses!.options!

    expect(getFeatLeft(next, next[2], detect)).toBe(0)
    expect(getFeatLeft(next, next[2], disguise)).toBe(1)
    expect(getSpentFeats(next, 'firbolg-magic', 'detect-magic')).toBeNull()
  })

  it('brings back short rest features on a short rest and every feature on a long rest', () => {
    const recharges = (system).recharges ?? []
    const spent = getSpentFeats(getSpentFeats(feats(), 'wild-shape')!, 'firbolg-magic', 'disguise-self')!

    const short = getRestedFeats(spent, 'short', recharges)
    expect(short[0].uses?.spent).toBe(0)
    expect(short[2].uses?.options?.[1].spent).toBe(0)
    expect(short[3].uses?.spent).toBe(3)

    expect(getRestedFeats(spent, 'long', recharges)[3].uses?.spent).toBe(0)
  })

  it('regains the uses on the rests the engine runs', () => {
    const { store } = opened()
    store.feats.set(getSpentFeats(feats(), 'hidden-step')!)
    postLongRest(rules(store))

    expect(get(store.feats)[3].uses?.spent).toBe(0)
  })

  it('takes Dragon form for ten minutes on a Wild Shape use, lifting a Wisdom check of 9 to 10', () => {
    const { store } = opened()
    store.feats.set(feats())
    
    vi.setSystemTime(new Date('2026-11-30T12:00:00Z'))

    expect(postFeatureUse('starry-form', 'dragon', system)).toBe(true)
    const held = getHeld(get(store.info), Date.now())

    expect(held).toEqual([{ id: 'starryDragon', title: 'Dragon', kind: 'form', until: Date.now() + 600000 }])
    expect(get(store.feats)[0].uses?.spent).toBe(1)
    expect(getLeast(system, held, 'check.wis', {})).toBe(10)
    expect(getLeast(system, held, 'check.str', {})).toBe(0)
    expect(getHeld(get(store.info), Date.now() + 600001)).toEqual([])
  })
})

describe('the action cards', () => {
  it('readies an action only while what it requires is held', () => {
    const shot = { requires: 'starryArcher' }

    expect(isActionReady(shot, [])).toBe(false)
    expect(isActionReady(shot, [{ id: 'starryArcher', title: 'Archer', kind: 'form' }])).toBe(true)
    expect(isActionReady({}, [])).toBe(true)
  })

  it('marks an action used this turn until the next turn', () => {
    const { store } = opened()
    putActionUsed('Produce Flame', true)
    putActionUsed('Thorn Whip', true)
    putActionUsed('Thorn Whip', false)
    expect(get(store.info).used).toEqual(['Produce Flame'])

    postTurn()
    expect(get(store.info).used).toEqual([])
  })
})

describe('the notes', () => {
  it('keeps what the player writes on the character', () => {
    const { store } = opened()
    putNotes('Ask Pip about the gate.')

    expect(get(store.info).notes).toBe('Ask Pip about the gate.')
  })
})

describe('charges and what an item does when used', () => {
  const core = dnd5e as RuleSystem
  const dice = (...faces: number[]) => vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => faces.join('\n') + '\n' })))
  const wand = (spent: number) => ({
    id: 'wand', title: 'Wand of Magic Missiles', type: 'wand', rarity: 'uncommon' as const, attributes: [], description: '',
    value: { amount: 0, currency: 'gp' as const }, weight: 1, quantity: 1, equippable: true, equipped: true, spent,
    grants: getItemGrants({ spells: [{ name: 'Magic Missile', level: 1, charges: 1 }], charges: { max: 7, regain: '1d6 + 1', at: 'dawn' } })
  })
  const potion = (use: { roll: string, effect: string }) => ({
    id: 'potion', title: 'Potion of Healing', type: 'potion', rarity: 'common' as const, attributes: [], description: '',
    value: { amount: 50, currency: 'gp' as const }, weight: 0.5, quantity: 2, equippable: false, equipped: false, consumable: true,
    properties: { use }
  })
  const charged = (store: ReturnType<typeof getCharacterStore>) => get(store.inventory)[0].spent

  it('spends one charge of seven casting Magic Missile from the wand, and refuses a cast with none left', async () => {
    const { store } = opened()
    postItem(wand(0))
    expect(await postItemCast(wand(0), { name: 'Magic Missile', level: 1, charges: 1, note: '' })).toBe(true)
    expect(charged(store)).toBe(1)

    store.inventory.set([wand(7)])
    expect(await postItemCast(wand(7), { name: 'Magic Missile', level: 1, charges: 1, note: '' })).toBe(false)
    expect(charged(store)).toBe(7)
  })

  it('regains 1d6 + 1 at dawn: a roll of 4 gives back five, so three spent are all back and never past the seven', async () => {
    const { store } = opened()
    postItem(wand(3))
    dice(4)
    await postRecharge(['dawn'])
    vi.unstubAllGlobals()
    expect(charged(store)).toBe(0)
  })

  it('regains nothing for a dawn item on a short rest', async () => {
    const { store } = opened()
    postItem(wand(3))
    await postRecharge(['shortRest'])
    expect(charged(store)).toBe(3)
  })

  it('heals a Potion of Healing\'s 2d4 + 2, rolled 2 and 3, from 22 to 29 of 30, and spends one of the two', async () => {
    const { store } = opened()
    postItem(potion({ roll: '2d4 + 2', effect: 'heal' }))
    dice(2, 3)
    await postItemUse(potion({ roll: '2d4 + 2', effect: 'heal' }), core)
    vi.unstubAllGlobals()
    expect(hp(store).current).toBe(29)
    expect(get(store.inventory)[0].quantity).toBe(1)
  })

  it('grants temporary hit points with a temporary use, and takes them with a damage use', async () => {
    const { store } = opened()
    postItem(potion({ roll: '1d4', effect: 'temporary' }))
    dice(3)
    await postItemUse(potion({ roll: '1d4', effect: 'temporary' }), core)
    expect(hp(store).temporary).toBe(3)

    dice(4)
    await postItemUse(potion({ roll: '1d4', effect: 'damage' }), core)
    vi.unstubAllGlobals()
    expect(hp(store)).toMatchObject({ temporary: 0, current: 21 })
  })
})

describe('a carried item written through its own route', () => {
  const rope = {
    id: 'rope', title: 'Rope', type: 'misc', rarity: 'common' as const, attributes: [], description: '',
    value: { amount: 1, currency: 'gp' as const }, weight: 10, quantity: 2, equippable: true, equipped: false
  }
  const flush = async () => {
    for (let at = 0; at < 60; at += 1) await Promise.resolve()
  }
  const loaded = () => {
    const opening = opened()
    putLoadedCharacter(vault(), 0)
    return opening
  }

  it('adds, changes and removes an item one route each, sending the revision the last answer gave', async () => {
    const { id } = loaded()
    postItem(rope)
    putEquipped(rope, true)
    deleteItem('rope')
    await flush()

    expect(wire.items.map(({ route, revision }) => [route, revision])).toEqual([['add', 0], ['set', 1], ['remove', 2]])
    expect(wire.items[1].body).toEqual({ itemId: 'rope', change: { equipped: true } })
    expect(wire.items.every((one) => one.id === id)).toBe(true)
    vi.advanceTimersByTime(2000)
    expect(wire.updates).toEqual([])
  })

  it('reloads a sheet whose write was stale and sends the write once more against the revision it read', async () => {
    loaded()
    wire.stale = 1
    postItem(rope)
    await flush()

    expect(wire.items).toEqual([{ route: 'add', id: expect.any(String), revision: 4, body: { ...rope, created_at: expect.any(String) } }])
  })

  it('stops after a second stale answer rather than overwriting', async () => {
    const { store } = loaded()
    wire.stale = 2
    postItem(rope)
    await flush()

    expect(wire.items).toEqual([])
    expect(get(characterWriteError)).not.toBe('')
    expect(get(store.inventory)).toEqual([{ ...rope, created_at: expect.any(String) }])
  })

  it('equips an item through its route and carries its body slot on the next sheet write, never as a remove and an add', async () => {
    loaded()
    postItem(rope)
    await flush()
    putEquipped(rope, true, 'belt')
    await flush()

    expect(wire.items.map(({ route }) => route)).toEqual(['add', 'set'])
    expect(wire.items[1].body).toEqual({ itemId: 'rope', change: { equipped: true } })
    vi.advanceTimersByTime(2000)
    await flush()
    expect(wire.updates.at(-1)?.character.inventory[0]).toMatchObject({ equipped: true, slot: 'belt' })
  })

  it('changes only a body slot with one sheet write and no item route', async () => {
    loaded()
    postItem(rope)
    await flush()
    putItem({ ...rope, slot: 'pack' })
    await flush()

    expect(wire.items.map(({ route }) => route)).toEqual(['add'])
    vi.advanceTimersByTime(2000)
    await flush()
    expect(wire.updates.map((one) => one.character.inventory[0].slot)).toEqual(['pack'])
  })
})

describe('what the item routes leave for the sheet write', () => {
  const rope = {
    id: 'rope', title: 'Rope', type: 'misc', rarity: 'common' as const, attributes: [], description: '',
    value: { amount: 1, currency: 'gp' as const }, weight: 10, quantity: 2, equippable: true, equipped: false
  }

  it('drops the body slot from what an item route compares', () => {
    expect(getRouteItem({ ...rope, slot: 'belt' })).toEqual(rope)
  })

  it('counts a route write as written but keeps the slot as it was last written, so the sheet write still owes it', () => {
    expect(getWrittenInventory([rope], [{ ...rope, quantity: 3, slot: 'belt' }])).toEqual([{ ...rope, quantity: 3 }])
    expect(getWrittenInventory([{ ...rope, slot: 'pack' }], [{ ...rope, equipped: true }])).toEqual([{ ...rope, equipped: true, slot: 'pack' }])
  })

  it('counts an item new to the sheet as written whole, since its route carried all of it', () => {
    expect(getWrittenInventory([], [{ ...rope, slot: 'belt' }])).toEqual([{ ...rope, slot: 'belt' }])
  })
})

describe('the statistics an entry keeps', () => {
  const at = '2026-12-11T14:30:00.000Z'
  const later = '2026-12-12T09:05:00.000Z'
  const bless: CharacterSpell = { id: 'bless', title: 'Bless', level: 1, prepared: true }
  const dice = (...faces: number[]) => vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => faces.join('\n') + '\n' })))

  it('stamps an entry new to the list with when it was made, and keeps a stamp it already carries', () => {
    expect(getStampedEntries([], [bless], at)).toEqual([{ ...bless, created_at: at }])
    expect(getStampedEntries([], [{ ...bless, created_at: later }], at)[0].created_at).toBe(later)
  })

  it('stamps when an entry changed, and not when only its statistics moved', () => {
    const made = { ...bless, created_at: at }
    expect(getStampedEntries([made], [{ ...made, prepared: false }], later)).toEqual([{ ...made, prepared: false, updated_at: later }])
    expect(getStampedEntries([made], [{ ...made, click_count: 4 }], later)).toEqual([{ ...made, click_count: 4 }])
  })

  it('counts a use with its time, and adds rolls, damage and healing to what is held', () => {
    const once = getCountedEntry(bless, { use: 1, roll: 1, damage: 7 }, at)
    expect(once).toEqual({ ...bless, use_count: 1, last_used_at: at, roll_count: 1, damage_total: 7 })
    expect(getCountedEntry(once, { roll: 1, healing: 5, click: 2 }, later)).toEqual({ ...once, roll_count: 2, healing_total: 5, click_count: 2 })
  })

  it('writes the quiet line as the last use and the count, or that it is not used yet', () => {
    expect(getUseLine(bless)).toBe('Not used yet')
    expect(getUseLine({ last_used_at: new Date(2026, 11, 11, 14, 30).toISOString(), use_count: 3 })).toBe('Last used 11 Dec 2026, 14:30 · 3 uses')
    expect(getUseLine({ last_used_at: new Date(2026, 11, 11, 14, 30).toISOString(), use_count: 1 })).toBe('Last used 11 Dec 2026, 14:30 · 1 use')
  })

  it('lists only the statistics an entry holds in its detail', () => {
    expect(getStatisticLines(bless)).toEqual([])
    expect(getStatisticLines({ use_count: 2, damage_total: 13 })).toEqual([{ label: 'Uses', value: '2' }, { label: 'Damage dealt', value: '13' }])
  })

  it('stamps a spell added through the store and counts its cast with its time', async () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, spells: { modifier: 'wis', slots: { 1: 2 } } }))
    vi.setSystemTime(new Date(at))
    postSpell(bless)
    expect(get(store.spells)[0].created_at).toBe(at)

    vi.setSystemTime(new Date(later))
    expect(await postCast(get(store.spells)[0], 1, null)).toBe(true)
    expect(get(store.spells)[0]).toMatchObject({ created_at: at, use_count: 1, last_used_at: later })
  })

  it('counts each slot spent at its level, by a cast or a pip, and never a slot given back', async () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, spells: { modifier: 'wis', slots: { 1: 3, 2: 1 } } }))
    await postCast(bless, 1, null)
    await postCast(bless, 2, null)
    putSlots(3, 1)
    putSlots(0, 1)
    expect(get(store.info).spells?.slots_spent).toEqual({ 1: 3, 2: 1 })
  })

  it('counts a feature used from its button and from its pips, and not a use given back', () => {
    const { store } = opened()
    store.feats.set([{ id: 'hidden-step', level: 1, source: 'base', title: 'Hidden Step', description: '', uses: { max: 4, spent: 0, recharge: 'longRest' } }])
    postFeatureUse('hidden-step')
    putFeatureSpent('hidden-step', 3)
    putFeatureSpent('hidden-step', 1)
    expect(get(store.feats)[0]).toMatchObject({ use_count: 3, uses: { spent: 1 } })
  })

  it('adds the healing a potion rolled, 2 and 3 plus 2, to the potion with one roll and one use', async () => {
    const { store } = opened()
    const potion = {
      id: 'potion', title: 'Potion of Healing', type: 'potion', rarity: 'common' as const, attributes: [], description: '',
      value: { amount: 50, currency: 'gp' as const }, weight: 0.5, quantity: 2, equippable: false, equipped: false,
      properties: { use: { roll: '2d4 + 2', effect: 'heal' } }
    }
    store.inventory.set([potion])
    dice(2, 3)
    await postItemUse(potion, system)
    vi.unstubAllGlobals()
    expect(get(store.inventory)[0]).toMatchObject({ use_count: 1, roll_count: 1, healing_total: 7 })
  })

  it('counts presses on an entry outside the change log, so undo never steps through them', () => {
    const { store } = opened()
    store.spells.set([bless])
    putStatistics({ part: 'spells', id: 'bless' }, { click: 1 })
    putStatistics({ part: 'spells', id: 'bless' }, { click: 1 })
    expect(get(store.spells)[0].click_count).toBe(2)
  })
})

describe('the omen a rest reads', () => {
  const stars = getMergedSystem(dnd5e as RuleSystem, cosmicOmen as RuleSystemOverlay)
  const omen = stars.omens![0]
  const druid = [{ id: 'cosmic-omen', title: 'Cosmic Omen' } as Feat]

  it('reads Weal on an odd roll of the d6 and Woe on an even one', () => {
    expect([1, 3, 5].map((roll) => getOmenReading(omen, roll)?.title)).toEqual(['Weal', 'Weal', 'Weal'])
    expect([2, 4, 6].map((roll) => getOmenReading(omen, roll)?.title)).toEqual(['Woe', 'Woe', 'Woe'])
  })

  it('reads a ranged reading by the least and the most it covers', () => {
    const ranged = { ...omen, readings: [{ when: [1, 3] as [number, number], title: 'Low', tone: 'bad' as const, text: '' }, { when: [4, 6] as [number, number], title: 'High', tone: 'good' as const, text: '' }] }

    expect([3, 4].map((roll) => getOmenReading(ranged, roll)?.title)).toEqual(['Low', 'High'])
  })

  it('rolls on a long rest for a character with the feature, and never on a short rest or without it', () => {
    expect(getRestOmens(stars, 'long', druid).map((one) => one.id)).toEqual(['cosmic-omen'])
    expect(getRestOmens(stars, 'short', druid)).toEqual([])
    expect(getRestOmens(stars, 'long', [])).toEqual([])
    expect(getRestOmens(dnd5e as RuleSystem, 'long', druid)).toEqual([])
  })

  it('holds the new reading in place of the one before and keeps what else is held', () => {
    const before = [
      { id: 'cosmic-omen', title: 'Cosmic Omen: Woe', kind: 'omen' as const, tone: 'bad' as const },
      { id: 'bless', title: 'Bless', kind: 'concentration' as const }
    ]
    const held = getHeldAfterOmens(before, [{ omen, reading: omen.readings[0] }])

    expect(held.map((one) => one.title)).toEqual(['Bless', 'Cosmic Omen: Weal'])
    expect(held[1]).toMatchObject({ kind: 'omen', tone: 'good' })
  })
})

describe('spells kept prepared through their classes', () => {
  const spell = (over: Partial<CharacterSpell>): CharacterSpell => ({ id: crypto.randomUUID(), title: 'Spell', level: 1, prepared: true, ...over })
  const classes = [
    { id: 'druid', title: 'Druid', ability: 'wis', level: 7, prepares: 2, cantrips: 1 },
    { id: 'cleric', title: 'Cleric', ability: 'wis', level: 2 }
  ]

  it('counts the prepared spells and the cantrips of each class, leaving out the always prepared and the unprepared', async () => {
    const { getPreparedCounts } = await import('./engine')
    const counts = getPreparedCounts([
      spell({ class: 'druid' }),
      spell({ class: 'druid', alwaysPrepared: true }),
      spell({ class: 'druid', prepared: false }),
      spell({ class: 'druid', level: 0 }),
      spell({ class: 'cleric' })
    ], classes)

    expect(counts).toEqual([
      { id: 'druid', title: 'Druid', level: 7, prepared: 1, prepares: 2, cantrips: 1, cantripsMax: 1 },
      { id: 'cleric', title: 'Cleric', level: 2, prepared: 1, cantrips: 0 }
    ])
  })

  it('refuses a spell to a full class, takes it to the next class that names it, and leaves a class without a limit open', async () => {
    const { getPreparedCounts, getPreparingClass, hasPreparedRoom } = await import('./engine')
    const counts = getPreparedCounts([spell({ class: 'druid' }), spell({ class: 'druid' }), spell({ class: 'druid', level: 0 })], classes)

    expect(hasPreparedRoom(counts[0], 1)).toBe(false)
    expect(hasPreparedRoom(counts[0], 0)).toBe(false)
    expect(getPreparingClass(counts, ['Druid'], 1)).toBeNull()
    expect(getPreparingClass(counts, ['druid', 'Cleric'], 1)).toBe('cleric')
    expect(getPreparingClass(counts, ['Wizard'], 1)).toBeUndefined()
  })

  it('dates a spell when it is prepared, keeps the date while it stays prepared and drops it when unprepared', async () => {
    const { getPreparedSpell, getPreparedLine } = await import('./engine')
    const fresh = getPreparedSpell(spell({ prepared: true }), undefined, '2026-12-16T15:03:00.000Z')
    const kept = getPreparedSpell({ ...fresh, title: 'Renamed' }, fresh, '2026-12-17T10:00:00.000Z')
    const dropped = getPreparedSpell({ ...kept, prepared: false }, kept)

    expect(fresh.prepared_at).toBe('2026-12-16T15:03:00.000Z')
    expect(kept.prepared_at).toBe('2026-12-16T15:03:00.000Z')
    expect(dropped).not.toHaveProperty('prepared_at')
    expect(getPreparedLine(fresh)).toMatch(/^Prepared 16 Dec 2026/)
    expect(getPreparedLine(dropped)).toBe('')
  })

  it('casts a ritual with no slot spent', async () => {
    const { postCast } = await import('./engine')
    const { store } = opened()
    store.info.update((info) => ({ ...info, spells: { modifier: 'wis', slots: { 1: 2 }, expended: {} } }))

    expect(await postCast(spell({ title: 'Detect Magic', ritual: true }), 0, null)).toBe(true)
    expect(get(store.info).spells?.expended?.[1] ?? 0).toBe(0)
  })
})

describe('the attack cards rolling as one', () => {
  const dice = (...faces: number[]) => vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, text: async () => faces.join('\n') + '\n' })))
  const { rollStore } = getRollLog()
  const logged = () => get(rollStore).map((one) => one.text)

  beforeEach(() => {
    rollStore.set([])
    superCrits.set([])
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('answers the natural roll of the d20 to hit', async () => {
    dice(20)
    expect(await rollAttack('Quarterstaff', 5)).toBe(20)
    dice(7)
    expect(await rollAttack('Quarterstaff', 5)).toBe(7)
  })

  it('adds the maximum of the dice to a super crit and says so in the log', async () => {
    dice(3, 4)
    await rollDamage('Quarterstaff', 6, 2, 2, undefined, true)

    expect(get(rollStore).at(-1)).toMatchObject({ total: 21, text: 'Rolled Quarterstaff damage 2d6, super crit plus 12' })
  })

  it('marks an attack for a super crit and clears it again', () => {
    putSuperCrit('Thorn Whip', true)
    putSuperCrit('Thorn Whip', true)
    expect(get(superCrits)).toEqual(['Thorn Whip'])

    putSuperCrit('Thorn Whip', false)
    expect(get(superCrits)).toEqual([])
  })

  it('calls the save and its DC into the log', () => {
    postSaveCall('Toll the Dead', 16, 'WIS')

    expect(get(rollStore).at(-1)).toMatchObject({ type: 'save', total: 16, text: 'Toll the Dead: DC 16, the target makes a WIS save. Damage follows.' })
  })

  it('calls the save of a save spell before its damage', async () => {
    const { store } = opened()
    store.info.update((info) => ({ ...info, spells: { modifier: 'wis', slots: {}, expended: {} } }))
    dice(5)
    await postCast({ id: 'sacred-flame', title: 'Sacred Flame', level: 0, prepared: true, save: 'dex', damage: [{ dice: 8, amount: 1, bonus: 0, type: 'radiant' }] } as CharacterSpell, 0, rules(store))

    expect(logged()[0]).toMatch(/^Sacred Flame: DC \d+, the target makes a DEX save\. Damage follows\.$/i)
    expect(logged()[1]).toBe('Rolled Sacred Flame damage 1d8')
  })

  it('rolls the dice of a feature option and calls its save when it is used', async () => {
    const { store } = opened()
    store.feats.set([{
      id: 'channel-divinity', level: 2, source: 'class', title: 'Channel Divinity', description: '',
      uses: { max: 2, spent: 0, recharge: 'shortRest', options: [{ id: 'balm', title: 'Balm of Peace', roll: '2d6 + 4' }, { id: 'turn', title: 'Turn Undead', save: 'wis' }] }
    }])
    dice(3, 5)

    expect(postFeatureUse('channel-divinity', 'balm', system)).toBe(true)
    await vi.waitFor(() => expect(logged()).toHaveLength(1))
    expect(get(rollStore)[0]).toMatchObject({ text: 'Rolled Channel Divinity: Balm of Peace 2d6+4', total: 12 })

    expect(postFeatureUse('channel-divinity', 'turn', system)).toBe(true)
    expect(logged()[1]).toMatch(/^Channel Divinity: Turn Undead: DC \d+, the target makes a WIS save\. Damage follows\.$/i)
  })
})

describe('the tally this device keeps beside the log', () => {
  it('adds damage taken, slots and uses spent, and clears with the log', () => {
    deleteRollLog()
    putRollTally({ taken: 7 })
    putRollTally({ spells: 1, features: 2 })

    expect(get(rollTally)).toEqual({ taken: 7, spells: 1, features: 2 })

    deleteRollLog()
    expect(get(rollTally)).toEqual({ taken: 0, spells: 0, features: 0 })
  })
})
