import { beforeEach, describe, expect, it, vi } from 'vitest'

const wire = vi.hoisted(() => ({
  steps: [] as string[],
  stored: {} as Record<string, Array<Record<string, unknown>>>,
  spells: {} as Record<string, unknown[]>,
  puts: [] as Array<{ id: string, values: Record<string, unknown> }>
}))

vi.mock('./api', () => ({
  getSpells: (filter: { owner_id?: string } = {}) => Promise.resolve(wire.spells[filter.owner_id ?? 'mine'] ?? []),
  getResources: (owner: { at: string, id: string }, kind: string) =>
    Promise.resolve(wire.stored[`${owner.at}/${owner.id}/${kind}`] ?? []),
  getReachedResources: (kind: string) => Promise.resolve(wire.stored[`reach/${kind}`] ?? []),
  putResource: (id: string, values: Record<string, unknown>) => {
    wire.puts.push({ id, values })
    return Promise.resolve()
  },
  deleteResource: (id: string) => {
    wire.steps.push(`delete ${id}`)
    return Promise.resolve()
  },
  isCampaignPage: (row: { owner_id?: string, share_campaigns?: string[] }, campaignId: string) => row.owner_id === campaignId || Boolean(row.share_campaigns?.includes(campaignId)),
  getReachedCampaignId: (row: { owner_id?: string, share_campaigns?: string[] }, campaigns: { id: string }[]) => {
    const held = new Set(campaigns.map((one) => one.id))
    if (row.owner_id && held.has(row.owner_id)) return row.owner_id
    return row.share_campaigns?.find((id) => held.has(id)) ?? null
  },
  isStoredFile: (address: string) => address.startsWith('file:'),
  deleteFile: (address: string) => {
    wire.steps.push(`file ${address}`)
    return Promise.resolve()
  }
}))

vi.mock('./collab', () => ({
  dropDoc: (owner: { at: string, id: string }, part: string, id: string) => {
    wire.steps.push(`drop ${owner.at}/${owner.id}/${part}/${id}`)
    return Promise.resolve()
  }
}))

import dnd5e from '../../public/sources/systems/dnd5e.json'
import type { RuleSystem } from './rules/spec.types'
import type { Spell } from './api/types'
import {
  deleteOne,
  deleteResources,
  getBlank,
  getCarriedItem,
  getCarriedItems,
  getDamageLine,
  getEntryRoom,
  getCarriedSpell,
  getCastingKind,
  getEmptySpellFilter,
  getGivenItem,
  getGrantLines,
  getItemAddress,
  getItemGrants,
  getItemLine,
  getReachedSpells,
  getSpellLevel,
  getSpellWords,
  getStartingInventory,
  isSpellShown,
  type Item,
  type Resource
} from './resources'


const one = (fields: Partial<Resource> = {}): Resource => ({ ...getBlank('entries', 'lars'), id: 'res-1', ...fields })

beforeEach(() => {
  wire.steps.length = 0
  wire.puts.length = 0
  wire.stored = {}
  wire.spells = {}
})

describe('deleteOne', () => {
  it('drops the shared document first, then the stored pictures, then the resource, at the stored collection', async () => {
    const held = one({ id: 'entry-1', image: 'file:a', images: ['file:a', 'file:b', 'https://example.test/c.png'] })

    await deleteOne({ at: 'campaign', id: 'camp-1' }, 'entries', held)

    expect(wire.steps).toEqual([
      'drop campaign/camp-1/entries/entry-1',
      'file file:a',
      'file file:b',
      'delete entry-1'
    ])
  })
})

describe('deleteResources', () => {
  it('deletes only what the named owner wrote, on every roll', async () => {
    wire.stored['campaign/camp-1/locations'] = [{ id: 'place-1', user_id: 'lars' }, { id: 'place-2', user_id: 'dis' }]
    wire.stored['campaign/camp-1/sessions'] = [{ id: 'session-1', user_id: 'lars' }]

    const count = await deleteResources({ at: 'campaign', id: 'camp-1' }, 'lars')

    expect(count).toBe(2)
    expect(wire.steps.filter((step) => step.startsWith('delete'))).toEqual([
      'delete place-1',
      'delete session-1'
    ])
  })
})

describe('getItemLine', () => {
  it('writes the type, the subtype, the rarity and who may attune, the way D&D Beyond does', () => {
    const lantern = { category: 'wondrous item', subtype: 'lantern', rarity: 'uncommon', attunement: true, attuned_by: 'by a wizard' } as const

    expect(getItemLine(lantern)).toBe('Wondrous item (lantern), uncommon (requires attunement by a wizard)')
    expect(getItemLine({ ...lantern, attuned_by: '' })).toBe('Wondrous item (lantern), uncommon (requires attunement)')
    expect(getItemLine({ ...lantern, subtype: '', attunement: false })).toBe('Wondrous item, uncommon')
  })
})

describe('getItemGrants', () => {
  it('reads every kind of grant, keeps a free named proficiency, and drops the rows that name nothing', () => {
    const grants = getItemGrants({
      attributes: [{ id: 'con', mode: 'bonus', value: '2', max: 20 }, { mode: 'set', value: 19 }],
      bonuses: [{ id: 'armorClass', value: 1 }],
      proficiencies: [{ name: 'longbow', tier: 'proficient' }, { tier: 'proficient' }],
      advantages: [{ id: 'skill.stealth', name: 'ignored', note: 'when moving silently' }],
      defences: [{ id: 'resistance', damage: 'poison' }, { id: 'immunity' }],
      senses: [{ id: 'darkvision', value: 60 }],
      speeds: [{ id: 'swim', value: 40 }],
      damage: [{ dice: '1d6', damage: 'poison' }, { damage: 'fire' }],
      spells: [{ name: 'Web', level: 2, charges: 2, dc: 15, attack: null }, { level: 1 }],
      features: [{ name: 'Crumbles', text: 'On a 1 it turns to dust.' }],
      charges: { max: 10, regain: '1d6 + 4', at: 'dusk', last: 'roll a d20' }
    })

    expect(grants).toEqual({
      attributes: [{ id: 'con', mode: 'bonus', value: 2, max: 20 }],
      bonuses: [{ id: 'armorClass', value: 1 }],
      proficiencies: [{ id: '', name: 'longbow', tier: 'proficient' }],
      advantages: [{ id: 'skill.stealth', name: '', note: 'when moving silently' }],
      defences: [{ id: 'resistance', damage: 'poison' }],
      senses: [{ id: 'darkvision', value: 60 }],
      speeds: [{ id: 'swim', value: 40 }],
      damage: [{ dice: '1d6', damage: 'poison', note: '' }],
      spells: [{ name: 'Web', level: 2, charges: 2, dc: 15, note: '' }],
      features: [{ name: 'Crumbles', text: 'On a 1 it turns to dust.' }],
      charges: { max: 10, regain: '1d6 + 4', at: 'dusk', last: 'roll a d20' }
    })
    expect(getItemGrants('not grants')).toEqual(getItemGrants({}))
  })

  it('writes the grants out with the names the system gives its ids', () => {
    const grants = getItemGrants({
      attributes: [{ id: 'str', mode: 'set', value: 19 }],
      bonuses: [{ id: 'saves', value: 1 }],
      defences: [{ id: 'resistance', damage: 'fire' }],
      spells: [{ name: 'Web', level: 2, charges: 2, dc: 15 }],
      charges: { max: 10, regain: '1d6 + 4', at: 'dusk' }
    })

    expect(getGrantLines(grants, dnd5e as RuleSystem)).toEqual([
      { label: 'Strength', value: 'Becomes 19' },
      { label: 'Saving Throws', value: '+1' },
      { label: 'Resistance', value: 'Fire' },
      { label: 'Web', value: 'Level 2, 2 charges, save DC 15' },
      { label: 'Charges', value: '10, regains 1d6 + 4 at dusk' }
    ])
  })
})

const spell = (fields: Partial<Spell> = {}): Spell => ({
  id: 'spell-1',
  user_id: 'testy',
  is_public: false,
  name: 'Fireball',
  level: 3,
  casting_time: '1 action',
  range_area: '150 ft (20 ft sphere)',
  components: ['V', 'S', 'M'],
  material: 'A tiny ball of bat guano and sulfur',
  duration: 'Instantaneous',
  is_concentration: false,
  is_ritual: false,
  is_homebrew: false,
  school: 'Evocation',
  attack_save: 'DEX Save',
  damage_effect: 'Fire (8d6)',
  description: 'A bright streak flashes.',
  higher_levels: '1d6 more per slot level above 3rd.',
  tags: ['Damage'],
  classes: ['Sorcerer', 'Wizard'],
  source: "Player's Handbook",
  source_page: 241,
  source_url: '',
  owner_id: 'knights',
  created_at: '',
  updated_at: '',
  ...fields
})

describe('getItemAddress', () => {
  it('opens an item under the campaign named when that campaign holds it', () => {
    expect(getItemAddress({ id: 'it-1', locked: false, owner_id: 'lars', share_campaigns: ['camp-2'] }, [{ id: 'camp-1' }], 'camp-2')).toBe('/main/campaign/camp-2/items/it-1')
  })

  it('opens an item under the first table the reader reaches it through when no campaign is named', () => {
    expect(getItemAddress({ id: 'it-1', locked: false, owner_id: 'lars', share_campaigns: ['camp-3', 'camp-1'] }, [{ id: 'camp-1' }])).toBe('/main/campaign/camp-1/items/it-1')
  })

  it('opens an item no table of the reader keeps on its own page', () => {
    expect(getItemAddress({ id: 'it-1', locked: false, owner_id: 'lars', share_campaigns: [] }, [{ id: 'camp-1' }])).toBe('/main/items/it-1')
  })

  it('gives a locked head no page', () => {
    expect(getItemAddress({ id: 'it-1', locked: true, owner_id: 'camp-1', share_campaigns: [] }, [{ id: 'camp-1' }])).toBeNull()
  })
})

describe('getReachedSpells', () => {
  it('lists the reader own spells and each campaign spells once, by level and then by name', async () => {
    wire.spells = {
      mine: [spell({ id: 'a', name: 'Shield', level: 1 }), spell({ id: 'b', name: 'Fireball', level: 3 })],
      'camp-1': [spell({ id: 'c', name: 'Bless', level: 1, owner_id: 'camp-1' }), spell({ id: 'b', name: 'Fireball', level: 3 })]
    }

    const found = await getReachedSpells([{ id: 'camp-1' }])

    expect(found.map((one) => one.id)).toEqual(['c', 'a', 'b'])
  })

  it('answers the reader own spells alone when they sit at no campaign', async () => {
    wire.spells = { mine: [spell({ id: 'a' })] }

    expect((await getReachedSpells([])).map((one) => one.id)).toEqual(['a'])
  })
})

describe('getEntryRoom', () => {
  it('lists every page the reader reaches, wherever it is kept, by its name', async () => {
    wire.stored['reach/entries'] = [
      { id: 'b', name: 'Tobrin', sa_owner_id: 'camp-1' },
      { id: 'a', name: 'Ember Road', sa_owner_id: 'home', parent_id: 'b' }
    ]

    const found = await getEntryRoom()

    expect(found.map((one) => [one.id, one.parent_id])).toEqual([['a', 'b'], ['b', '']])
  })

  it('answers nothing when the reader reaches no page', async () => {
    wire.stored['reach/entries'] = []

    expect(await getEntryRoom()).toEqual([])
  })

  it('lists only the pages a campaign keeps when one is named', async () => {
    wire.stored['reach/entries'] = [{ id: 'x', name: 'Elsewhere', sa_owner_id: 'camp-2' }]
    wire.stored['campaign/camp-1/entries'] = [{ id: 'b', name: 'Tobrin', sa_owner_id: 'camp-1' }, { id: 'a', name: 'Ember Road', sa_owner_id: 'camp-1' }]

    expect((await getEntryRoom('camp-1')).map((one) => one.id)).toEqual(['a', 'b'])
  })
})

describe('getSpellLevel', () => {
  it('writes a levelled spell by its level', () => {
    expect(getSpellLevel(3)).toBe('Level 3')
  })

  it('writes level 0 as a cantrip', () => {
    expect(getSpellLevel(0)).toBe('Cantrip')
  })
})

describe('getCastingKind', () => {
  it('reads an action, a bonus action, a reaction with its trigger, and a minute as longer', () => {
    expect(getCastingKind('1 Action')).toBe('action')
    expect(getCastingKind('1 Bonus Action')).toBe('bonus')
    expect(getCastingKind('1 Reaction, which you take when you see a creature within 60 feet of you casting a spell')).toBe('reaction')
    expect(getCastingKind('1 minute')).toBe('longer')
  })

  it('reads no kind from an empty casting time', () => {
    expect(getCastingKind('  ')).toBe('')
  })
})

describe('getSpellWords', () => {
  it('lists the classes the spells carry once each, in order', () => {
    const words = getSpellWords([spell({ classes: ['Wizard', 'Sorcerer'] }), spell({ classes: ['Cleric', 'wizard'] })], 'classes')

    expect(words).toEqual(['Cleric', 'Sorcerer', 'Wizard'])
  })

  it('leaves out an empty school', () => {
    expect(getSpellWords([spell({ school: '' }), spell({ school: ' Abjuration ' })], 'school')).toEqual(['Abjuration'])
  })
})

describe('isSpellShown', () => {
  it('shows a spell that answers to its level, its school and one of its classes whatever their case', () => {
    expect(isSpellShown(spell(), { ...getEmptySpellFilter(), name: 'fire', level: '3', school: 'evocation', class: 'WIZARD' })).toBe(true)
  })

  it('hides a cantrip from the level 3 filter and a spell no class it is not available for', () => {
    expect(isSpellShown(spell({ level: 0 }), { ...getEmptySpellFilter(), level: '3' })).toBe(false)
    expect(isSpellShown(spell(), { ...getEmptySpellFilter(), class: 'Cleric' })).toBe(false)
  })
})

describe('getCarriedSpell', () => {
  const system = dnd5e as unknown as RuleSystem

  it('carries Fireball prepared, with its spell_id, a Dexterity save and 8d6 fire', () => {
    const carried = getCarriedSpell(spell(), system)

    expect(carried).toMatchObject({
      spell_id: 'spell-1',
      title: 'Fireball',
      level: 3,
      school: 'Evocation',
      prepared: true,
      attack: false,
      save: 'dex',
      damage: [{ amount: 8, dice: 6, bonus: 0, type: 'fire' }]
    })
    expect(carried.id).not.toBe('spell-1')
  })

  it('carries concentration and the dice a higher slot adds', () => {
    expect(getCarriedSpell(spell({ is_concentration: true }), system)).toMatchObject({
      concentration: true,
      higherLevel: [{ amount: 1, dice: 6, bonus: 0, type: '' }]
    })
    expect(getCarriedSpell(spell({ higher_levels: '' }), system)).toMatchObject({ concentration: false, higherLevel: [] })
  })

  it('carries a ritual so it can be cast without a slot, and leaves the key off a spell that is none', () => {
    expect(getCarriedSpell(spell({ is_ritual: true }), system).ritual).toBe(true)
    expect(getCarriedSpell(spell({ is_ritual: false }), system)).not.toHaveProperty('ritual')
  })

  it('carries a spell attack with its bonus and no save, and no damage when the effect names no dice', () => {
    expect(getCarriedSpell(spell({ attack_save: 'Ranged spell attack', damage_effect: '2d10 + 3 force' }), system)).toMatchObject({
      attack: true,
      save: '',
      damage: [{ amount: 2, dice: 10, bonus: 3, type: 'force' }]
    })
    expect(getCarriedSpell(spell({ attack_save: 'None', damage_effect: 'Buff' }), system)).toMatchObject({ save: '', damage: [] })
  })
})

describe('an item handed over at a table', () => {
  const ring = (share_campaigns: string[]): Item => ({
    ...(getBlank('items', 'testy') as unknown as Item),
    id: 'ring',
    title: 'Plain Iron Ring',
    description: 'A ring that lets its wearer fall like a leaf.',
    category: 'ring',
    rarity: 'rare',
    value: 200,
    owner_id: 'ember',
    share_campaigns,
    grants: getItemGrants({ features: [{ name: 'Feather Fall', text: 'Falls slowly.' }] })
  })

  it('lands whole in the sheet when the table reads its page', () => {
    expect(getGivenItem(ring(['ember']), 'ember')).toMatchObject({ title: 'Plain Iron Ring', description: 'A ring that lets its wearer fall like a leaf.', grants: ring([]).grants })
  })

  it('lands as its head alone, unidentified, when the table is kept from it, giving none of its grants, prose or worth away', () => {
    const given = getGivenItem(ring([]), 'ember')
    expect(given).toMatchObject({ title: 'Plain Iron Ring', type: 'ring', rarity: 'rare', unidentified: true, origin: { source: 'homebrew', id: 'ring' } })
    expect(given.grants).toBeUndefined()
    expect(given.description).toBe('')
    expect(given.value.amount).toBe(0)
    expect(getCarriedItem(ring([])).unidentified).toBeUndefined()
  })
})

describe('the damage line of an item', () => {
  it('names the damage type by the system and writes nothing for no damage', () => {
    const system = { damageTypes: [{ id: 'slashing', title: 'Slashing' }] }
    expect(getDamageLine({ amount: 1, dice: 8, type: 'slashing' }, system)).toBe('1d8 slashing')
    expect(getDamageLine({ amount: 2, dice: 6, type: '' }, system)).toBe('2d6')
    expect(getDamageLine(undefined, system)).toBe('')
  })
})

describe('equipment that unpacks', () => {
  const item = (id: string, extra: Partial<Item> = {}): Item => ({ ...(getBlank('items', '') as unknown as Item), id, title: id, source: 'general', ...extra })
  const backpack = item('backpack', { category: 'container', properties: { capacity: 30 } })
  const torch = item('torch')
  const pack = item('explorers-pack', { pack: [{ id: 'backpack', quantity: 1 }, { id: 'torch', quantity: 10 }] })
  const chainMail = item('chain-mail', { category: 'armor' })
  const leather = item('leather-armor', { category: 'armor' })
  const room = [backpack, torch, pack, chainMail, leather]

  it('unpacks an explorer\'s pack into a backpack holding ten torches', () => {
    const [bag, torches] = getCarriedItems(pack, room)
    expect([bag.title, torches.title, torches.quantity, torches.inside]).toEqual(['backpack', 'torch', 10, bag.id])
  })

  it('unpacks into a party as loot given at its table, a homebrew item the table is kept from landing unidentified', () => {
    const kept = item('lantern', { source: 'homebrew', description: 'Burns blue.' })
    const [bag, lantern] = getCarriedItems(item('kit', { pack: [{ id: 'backpack', quantity: 1 }, { id: 'lantern', quantity: 1 }] }), [...room, kept], 'ember')
    expect([bag.unidentified, lantern.unidentified, lantern.description, lantern.inside]).toEqual([undefined, true, '', bag.id])
  })

  it('starts a fighter with what every member gets and the first option of each choice', () => {
    const inventory = getStartingInventory({ fixed: [{ id: 'explorers-pack', quantity: 1 }], choices: [{ options: [[{ id: 'chain-mail', quantity: 1 }], [{ id: 'leather-armor', quantity: 1 }]] }] }, room)
    expect(inventory.map((one) => one.title)).toEqual(['backpack', 'torch', 'chain-mail'])
  })
})
