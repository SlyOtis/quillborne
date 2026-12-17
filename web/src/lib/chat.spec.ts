import { getCharacter, getVehicle } from './api'
import type { Campaign, CardKind, ChatEntry, Profile, SamnaUser } from './api/types'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { get } from 'svelte/store'
import type { Readable, Unsubscriber, Writable } from 'svelte/store'
import type { RollLogItem } from './types'
import type { ChatLog, ReplicateLogItem } from './chat'
import chatItemSource from '../components/chat/ChatItem.svelte?raw'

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
    posted: [] as Array<{ campaignId: string, entry: Record<string, unknown> }>,
    listeners: [] as Array<{ campaignId: string, onChange: (entries: ChatEntry[]) => void }>,
    stopped: [] as string[],
    deleted: [] as string[]
  }
})

vi.mock('sly-svelte-location-router', async () => {
  const { writable } = await import('svelte/store')
  return { currentRoute: writable(null) }
})

vi.mock('./api', async (original) => ({
  getCampaignId: (await original<typeof import('./api')>()).getCampaignId,
  postCampaignChat: (campaignId: string, entry: Record<string, unknown>) => {
    wire.posted.push({ campaignId, entry })
    return Promise.resolve('entry-1')
  },
  getCampaignChatStream: (campaignId: string, onChange: (entries: ChatEntry[]) => void) => {
    wire.listeners.push({ campaignId, onChange })
    return () => wire.stopped.push(campaignId)
  },
  getCharacter: () => Promise.resolve({ owner_id: 'home' }),
  getVehicle: (id: string) => Promise.resolve(id === 'ship-1' ? { owner_id: 'camp-9' } : null),
  getCsrfHeaders: () => ({}),
  getCampaignChat: () => Promise.resolve([{ id: 'mine', author_id: 'lars' }, { id: 'theirs', author_id: 'dis' }]),
  deleteCampaignChat: (campaignId: string, entryId: string) => {
    wire.deleted.push(`${campaignId}/${entryId}`)
    return Promise.resolve()
  }
}))

import { deleteChatLog, getCalc, getChatLog, getInputEdit, getRecallAt, getRollGroups, getRollStats, getSentLines, putInputEdit, putSentLine, rollFormula } from './chat'
import { detectAction, getBuildMessage, getCombatActionsMessage, getFeatRecommendations, getInventoryItem, getSpellsMessage, getStatsMessage, getUIActionBlock, getUnusedItems, getUnusedItemsMessage, postUIAction, setUIActionDispatcher, type SourceFeat, type UIAction } from './chat'
import dnd5e from '../../public/sources/systems/dnd5e.json'
import lars from './character.fixture'
import type { Character } from './character.types'
import { getResolvedCharacter } from './rules/derive'
import { getSheet } from './rules/sheet'
import type { RuleSystem } from './rules/spec.types'
import { currentCharacterId } from './stores/character.store'
import { getRollLog, writeRollLog } from './engine'
import { user, userProfile } from './stores/auth.store'
import { chatCampaignId, currentCampaignId, userCampaigns } from './stores/campaign.store'

const { rollStore } = getRollLog()

const stamp = (at: string) => at

const shared = (fields: Partial<ChatEntry>): ChatEntry => ({
  id: 'shared-1',
  owner_id: 'camp-1',
  author_id: 'dis',
  author_name: 'Dis',
  kind: 'roll',
  body: 'Dis rolls perception',
  query: '',
  is_hidden: false,
  roll_kind: 'skill',
  formula: '1d20+5',
  dice: [13],
  roll: 13,
  total: 18,
  created_at: stamp('2026-09-06T10:00:00.000Z'),
  updated_at: stamp('2026-09-06T10:00:00.000Z'),
  ...fields
})

const rolled = (rolledAt: string, text: string): RollLogItem => ({
  type: 'skill',
  text,
  formula: '1d20+3',
  roll: 14,
  total: 17,
  details: '14',
  rolledAt
})

const items = (store: Readable<ChatLog>) =>
  get(store) as unknown as Array<{ createdAt: Date, type: string, data: RollLogItem }>

const signedIn = (userId: string, name: string) => {
  user.set({ id: userId, user_id: userId, email: '', profile: null } as unknown as SamnaUser)
  userProfile.set({ display_name: name } as unknown as Profile)
}

const card = (fields: Partial<ChatEntry>): ChatEntry =>
  shared({
    id: 'shared-card',
    kind: 'message',
    body: '**Longsword**\n\nVersatile (1d10), 15 gp.',
    query: 'Lookup Item: longsword',
    roll_kind: '',
    formula: '',
    dice: [],
    roll: 0,
    total: 0,
    ...fields
  })

const chats = (store: Readable<ChatLog>) =>
  get(store) as unknown as Array<{ createdAt: Date, type: string, data: ReplicateLogItem }>

const streamed = (entry: ChatEntry) => {
  signedIn('lars', 'Lars')
  const log = getChatLog()
  close = log.unsubscribeChat

  currentCampaignId.set('camp-1')
  wire.listeners[0].onChange([entry])

  return chats(log.chatStore)[0]
}

let close: Unsubscriber | null = null

beforeEach(() => {
  wire.posted.length = 0
  wire.listeners.length = 0
  wire.stopped.length = 0
  rollStore.set([])
  currentCampaignId.set(null)
  userCampaigns.set([])
  chatCampaignId.set(null)
  user.set(null)
  userProfile.set(null)
})

afterEach(() => {
  close?.()
  close = null
})

describe('the shared roll log inside a campaign', () => {
  it('streams the campaign chat collection the rules open', () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')

    expect(wire.listeners.map((listener) => listener.campaignId)).toEqual(['camp-1'])
  })

  it('puts a roll another member made into this member log the moment it arrives, without a reload', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    expect(get(log.chatStore)).toEqual([])

    wire.listeners[0].onChange([shared({})])

    expect(get(log.chatStore)).toEqual([
      {
        createdAt: new Date('2026-09-06T10:00:00.000Z'),
        type: 'roll',
        data: {
          type: 'skill',
          text: 'Dis rolls perception',
          author: 'Dis',
          formula: '1d20+5',
          roll: 13,
          total: 18,
          details: '13',
          rolledAt: '2026-09-06T10:00:00.000Z'
        }
      }
    ])
  })

  it('holds both members rolls in the order the stream delivers them', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    wire.listeners[0].onChange([
      shared({ id: 'shared-1', author_id: 'lars', author_name: 'Lars', body: 'Lars rolls initiative' }),
      shared({
        id: 'shared-2',
        author_id: 'dis',
        author_name: 'Dis',
        body: 'Dis rolls initiative',
        created_at: stamp('2026-09-06T10:01:00.000Z'),
        updated_at: stamp('2026-09-06T10:01:00.000Z')
      })
    ])

    expect(items(log.chatStore).map((item) => [item.data.author, item.data.text])).toEqual([
      ['Lars', 'Lars rolls initiative'],
      ['Dis', 'Dis rolls initiative']
    ])
  })

  it('publishes a local roll with the author id the create rule tests', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    writeRollLog('skill', 'Lars rolls stealth', '1d20+3', 14, 17, '14')

    expect(wire.posted).toHaveLength(1)
    expect(wire.posted[0].campaignId).toBe('camp-1')
    expect(get(rollStore)).toEqual([])
    expect(wire.posted[0].entry).toEqual({
      author_id: 'lars',
      author_name: 'Lars',
      kind: 'roll',
      body: 'Lars rolls stealth',
      query: '',
      is_hidden: false,
      roll_kind: 'skill',
      formula: '1d20+3',
      dice: [14],
      roll: 14,
      total: 17
    })
  })

  it('sends a plain line to the table as a message, never to the AI', async () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    await detectAction('Ready when you are')

    expect(wire.posted.map((one) => [one.entry.kind, one.entry.query, one.entry.body])).toEqual([['message', 'Ready when you are', '']])
  })

  it('writes a /calc sum to the table as a calc entry', async () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    await detectAction('/c 2 * (3 + 4)')

    expect(wire.posted.map((one) => [one.entry.kind, one.entry.roll_kind, one.entry.total])).toEqual([['roll', 'calc', 14]])
  })

  it('publishes a roll once and shows it through the stream, never twice', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    writeRollLog('skill', 'Lars rolls stealth', '1d20+3', 14, 17, '14')

    expect(wire.posted).toHaveLength(1)
    expect(get(log.chatStore)).toEqual([])

    wire.listeners[0].onChange([shared({ author_id: 'lars', author_name: 'Lars', body: 'Lars rolls stealth' })])

    expect(get(log.chatStore)).toHaveLength(1)
  })

  it('republishes nothing when the local store grows inside a campaign', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    rollStore.set([rolled('2026-09-06T10:02:00.000Z', 'Lars rolls stealth')])

    expect(wire.posted).toEqual([])
    expect(get(log.chatStore)).toEqual([])
  })

  it('subscribes once per campaign and stops the stream when the player leaves the campaign', () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    currentCampaignId.set('camp-1')
    expect(wire.listeners).toHaveLength(1)

    currentCampaignId.set(null)
    userCampaigns.set([])
    expect(wire.stopped).toEqual(['camp-1'])
    expect(wire.listeners).toHaveLength(1)
  })
})

describe('the roll log outside a campaign', () => {
  it('writes nothing to the api, which takes a roll only at a campaign table', () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    rollStore.set([rolled('2026-09-06T10:03:00.000Z', 'Lars rolls alone')])

    expect(wire.posted).toEqual([])
    expect(wire.listeners).toEqual([])
  })

  it('clears only your own entries at a campaign table', async () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat
    wire.deleted.length = 0

    currentCampaignId.set('camp-1')
    await deleteChatLog()

    expect(wire.deleted).toEqual(['camp-1/mine'])
  })

  it('clears the rolls kept on the device', () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    rollStore.set([rolled('2026-09-06T10:03:00.000Z', 'Lars rolls alone')])
    deleteChatLog()

    expect(get(log.chatStore)).toEqual([])
  })

  it('keeps showing the local roll log', () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    rollStore.set([rolled('2026-09-06T10:03:00.000Z', 'Lars rolls alone')])

    expect(items(log.chatStore).map((item) => item.data.text)).toEqual(['Lars rolls alone'])
  })

  it('drops back to the local log when the player leaves the campaign', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    wire.listeners[0].onChange([shared({})])
    expect(get(log.chatStore)).toHaveLength(1)

    rollStore.set([rolled('2026-09-06T10:04:00.000Z', 'Lars rolls alone')])
    currentCampaignId.set(null)
    userCampaigns.set([])

    expect(items(log.chatStore).map((item) => item.data.text)).toEqual(['Lars rolls alone'])
  })

  it('keeps the campaign log on a page that names no campaign', () => {
    signedIn('lars', 'Lars')
    const log = getChatLog()
    close = log.unsubscribeChat

    currentCampaignId.set('camp-1')
    wire.listeners[0].onChange([shared({})])
    currentCampaignId.set(null)

    expect(get(log.chatStore)).toHaveLength(1)
    expect(wire.stopped).toEqual([])
  })

  it("opens the player's one campaign when the page names none", () => {
    const log = getChatLog()
    close = log.unsubscribeChat

    userCampaigns.set([{ id: 'camp-7' } as unknown as Campaign])

    expect(wire.listeners.map((one) => one.campaignId)).toEqual(['camp-7'])
  })
})

describe('the card payload another member reads off the shared log', () => {
  it('rebuilds the item card payload the card treatment is bound to', () => {
    expect(streamed(card({ card_kind: 'item_card' }))).toEqual({
      createdAt: new Date('2026-09-06T10:00:00.000Z'),
      type: 'chat',
      data: {
        sentAt: new Date('2026-09-06T10:00:00.000Z'),
        returnedAt: new Date('2026-09-06T10:00:00.000Z'),
        hidden: false,
        author: 'Dis',
        query: 'Lookup Item: longsword',
        response: '**Longsword**\n\nVersatile (1d10), 15 gp.',
        message: '**Longsword**\n\nVersatile (1d10), 15 gp.',
        data: { type: 'item_card' }
      }
    })
  })

  it('rebuilds the npc card payload the same way', () => {
    const item = streamed(
      card({
        card_kind: 'npc_card',
        body: '**Goblin**\n\nAC 15, 7 hp.',
        query: 'Lookup NPC: goblin'
      })
    )

    expect(item.type).toBe('chat')
    expect(item.data.data).toEqual({ type: 'npc_card' })
  })

  it('carries the kind alone, never the item or npc blob the sender held', () => {
    const item = streamed(card({ card_kind: 'item_card' }))

    expect(Object.keys(item.data.data)).toEqual(['type'])
  })

  it('leaves a message that is no card without a payload, so it renders plain', () => {
    const item = streamed(card({ card_kind: '' }))

    expect(item.type).toBe('chat')
    expect(item.data.data).toBeUndefined()
  })

  it('leaves an entry written before the kind was stored without a payload', () => {
    expect(streamed(card({})).data.data).toBeUndefined()
  })

  it('narrows a kind the treatment does not know to no payload', () => {
    const item = streamed(card({ card_kind: 'monster_card' as unknown as CardKind }))

    expect(item.data.data).toBeUndefined()
  })

  it('keeps a roll off the card path, whatever the entry carries', () => {
    const item = streamed(shared({ card_kind: 'item_card' }))

    expect(item.type).toBe('roll')
  })

  it('binds the card class to the payload the rebuilt entry hands the item', () => {
    expect(chatItemSource.replace(/\s+/g, ' ')).toContain(
      "class:card={logItem.data.data?.type === 'item_card' || logItem.data.data?.type === 'npc_card'}"
    )
  })
})

describe('the dice the search command rolls', () => {
  const dieFalls = (...throws: number[][]) => {
    const answers = [...throws]
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({ ok: true, text: () => Promise.resolve((answers.shift() ?? []).join('\n') + '\n') })))
  }

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('writes one roll into the log for the formula it is handed', async () => {
    dieFalls([7])

    const rolled = await rollFormula('1d20')

    expect(rolled).toMatchObject({ func: 'rollDice', args: { formula: '1d20', rolled: [[7]], total: 7 } })
    expect(get(rollStore)).toMatchObject([{ type: 'roll', formula: '1d20', roll: 7, total: 7, details: '7' }])
  })

  it('carries the modifier into the total and every die into the details', async () => {
    dieFalls([3, 4])

    await rollFormula('2d6+3')

    expect(get(rollStore)).toMatchObject([{ formula: '2d6+3', roll: 7, total: 10, details: '3,4' }])
  })

  it('adds and takes away every term of a mixed formula', async () => {
    dieFalls([5, 2], [3])

    await rollFormula('2d8 - 1d4 + 2')

    expect(get(rollStore)).toMatchObject([{ formula: '2d8-1d4+2', roll: 4, total: 6, details: '5,2,3' }])
  })

  it('keeps the highest or lowest dice a formula asks for', async () => {
    dieFalls([6, 1, 4, 3])

    await rollFormula('4d6kh3')

    expect(get(rollStore)).toMatchObject([{ formula: '4d6kh3', roll: 13, total: 13, details: '6,1,4,3' }])
  })

  it('reads advantage and disadvantage off the end of a lone d20', async () => {
    dieFalls([4, 17], [4, 17])

    await rollFormula('1d20+2 adv')
    await rollFormula('d20+2 dis')

    expect(get(rollStore)).toMatchObject([
      { formula: '2d20kh1+2', roll: 17, total: 19 },
      { formula: '2d20kl1+2', roll: 4, total: 6 }
    ])
  })

  it('rolls nothing for a formula that names no die the tray can throw', async () => {
    dieFalls([7])

    expect(await rollFormula('bones')).toBeUndefined()
    expect(await rollFormula('1d7')).toBeUndefined()
    expect(await rollFormula('3')).toBeUndefined()
    expect(await rollFormula('21d6')).toBeUndefined()
    expect(await rollFormula('2d6kh3')).toBeUndefined()
    expect(get(rollStore)).toEqual([])
    expect(fetch).not.toHaveBeenCalled()
  })

  it('says so when random.org does not answer, and logs nothing', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('offline'))))

    await expect(rollFormula('1d20')).rejects.toThrow('random.org did not answer, so no dice were rolled: offline')
    expect(get(rollStore)).toEqual([])
  })

  it('posts the roll to the campaign in scope instead of the local log', async () => {
    dieFalls([7])
    signedIn('lars', 'Lars')
    currentCampaignId.set('camp-1')

    await rollFormula('1d20')

    expect(wire.posted).toMatchObject([{ campaignId: 'camp-1', entry: { kind: 'roll', formula: '1d20', dice: [7], roll: 7, total: 7, is_hidden: false } }])
    expect(get(rollStore)).toEqual([])
  })
})

describe('ui actions', () => {
  afterEach(() => {
    setUIActionDispatcher(null)
    currentCharacterId.set(null)
  })

  it('opens the theme and the sources anywhere, and holds the character actions until a sheet is open', () => {
    expect(getUIActionBlock('openThemeDialog', null)).toBe('')
    expect(getUIActionBlock('openSourceImport', null)).toBe('')
    expect(getUIActionBlock('openLevelUpDialog', null)).toBe('Open a character first.')
    expect(getUIActionBlock('openFrameDialog', null)).toBe('Open a character first.')
    expect(getUIActionBlock('exportCharacter', null)).toBe('Open a character first.')
    expect(getUIActionBlock('exportCharacter', 'sheet-1')).toBe('')
  })

  it('routes an action to the dispatcher by the one name, and says why when it cannot', () => {
    const opened: UIAction[] = []
    expect(postUIAction('openThemeDialog')).toBe('The dialogs are not mounted.')

    setUIActionDispatcher((action) => opened.push(action))
    expect(postUIAction('openThemeDialog')).toBe('')
    expect(postUIAction('exportCharacter')).toBe('Open a character first.')

    currentCharacterId.set('sheet-1')
    expect(postUIAction('exportCharacter')).toBe('')
    expect(opened).toEqual(['openThemeDialog', 'exportCharacter'])
  })

  it('opens the level up dialog from the chat command under the name the dialogs listen for', async () => {
    const opened: UIAction[] = []
    setUIActionDispatcher((action) => opened.push(action))
    currentCharacterId.set('sheet-1')

    await detectAction('level up')

    expect(opened).toEqual(['openLevelUpDialog'])
  })
})

describe('character answers', () => {
  const core = dnd5e as unknown as RuleSystem
  const resolve = (character: Character) => getResolvedCharacter(core, getSheet(character, core))

  it('reads the stats off the resolved sheet rather than a canned card', () => {
    const message = getStatsMessage(lars, resolve(lars))

    expect(message).toContain('Armor Class: 15')
    expect(message).toContain('Hit Points: 42/42')
    expect(message).toContain('Initiative: 4')
    expect(message).toContain('Dexterity 18 (+4)')
    expect(message).not.toContain('45/45')
  })

  it('calls an item unused when it is neither equipped nor behind an action, heaviest first', () => {
    const unused = getUnusedItems({
      ...lars,
      actions: [...lars.actions, { name: 'Pick a lock', layout: 'Special', type: 'Action', itemId: 'thieves-tools' }]
    })

    expect(unused.map((item) => item.id)).toEqual(['explorers-pack', 'ammunition'])
    expect(getUnusedItemsMessage(lars)).toContain("Explorer's Pack")
  })

  it('lists the combat actions from the sheet, grouped by the action they cost', () => {
    const message = getCombatActionsMessage(lars)

    expect(message).toContain('**Hand Cannon Attack** — +7 to hit, 1d8+4 piercing, 60/180 ft')
    expect(message.indexOf('**Bonus Actions**')).toBeLessThan(message.indexOf('**Reactions**'))
    expect(message).toContain('**Covering Fire**')
  })

  it('lists the spells by level with the slots still left', () => {
    const caster: Character = {
      ...lars,
      info: { ...lars.info, spells: { modifier: 'Intelligence', slots: { 1: 2, 2: 1 }, expended: { 2: 1 } } },
      spells: [
        { id: 'bolt', title: 'Fire Bolt', level: 0, prepared: true, attack: true },
        { id: 'shield', title: 'Shield', level: 1, prepared: true },
        { id: 'web', title: 'Web', level: 2, prepared: false }
      ]
    }

    const message = getSpellsMessage(caster)

    expect(message).toContain('• Level 1: 2/2')
    expect(message).toContain('• Level 2: 0/1')
    expect(message).toContain('**Level 2 (no slots left)**')
    expect(message).toContain('**Web** *(not prepared)*')
    expect(getSpellsMessage(lars)).toContain('has no spells on the sheet')
  })

  it('recommends only feats the character lacks and qualifies for, the ones that fit first', () => {
    const feats: SourceFeat[] = [
      { id: 'tough', name: 'Tough', type: 'feat', description: 'More HP', prerequisites: [], tags: ['feat', 'hp'] },
      { id: 'sharpshooter', name: 'Sharpshooter', type: 'feat', description: 'Far shots', prerequisites: [], tags: ['feat', 'ranged'] },
      { id: 'war_caster', name: 'War Caster', type: 'feat', description: 'Casts in melee', prerequisites: [{ type: 'feature', value: 'spellcasting' }], tags: ['feat', 'spellcasting'] },
      { id: 'asi', name: 'Ability Score Improvement', type: 'feat', description: '+2', prerequisites: [], tags: ['core'] },
      { id: 'lucky', name: 'Lucky', type: 'feat', description: 'Rerolls', prerequisites: [], tags: ['feat'] }
    ]

    const picks = getFeatRecommendations({ ...lars, feats: [...lars.feats, { id: 'lucky', level: 4, source: 'optional', title: 'Lucky', description: '' }] }, feats)

    expect(picks.map((one) => one.feat.name)).toEqual(['Sharpshooter', 'Tough'])
    expect(picks[0].reason).toBe('you attack at range')
  })

  it('names the scores one point short of a better modifier by the system formula', () => {
    const odd: Character = { ...lars, abilities: lars.abilities.map((one) => (one.id === 'str' ? { ...one, score: 13 } : one)) }

    expect(getBuildMessage(odd, resolve(odd))).toContain('One point from a better modifier:** Strength 13')
    expect(getBuildMessage(lars, resolve(lars))).toContain('No score sits one point from a better modifier.')
    const fourth: Character = { ...lars, info: { ...lars.info, level: 4 } }
    expect(getBuildMessage(fourth, resolve(fourth))).toContain('**Level 5** raises the proficiency bonus to +3.')
    expect(getBuildMessage(lars, resolve(lars))).not.toContain('raises the proficiency bonus')
  })

  it('finds an inventory item by its exact title before a partial one', () => {
    const inventory = [
      { ...lars.inventory[2], id: 'arrows-magic', title: 'Ammunition +1' },
      lars.inventory[2]
    ]

    expect(getInventoryItem(inventory, 'ammunition')?.id).toBe('ammunition')
    expect(getInventoryItem(inventory, '+1')?.id).toBe('arrows-magic')
    expect(getInventoryItem(inventory, '  ')).toBeUndefined()
  })
})

describe('the roll log aboard a vehicle', () => {
  it('rolls into the campaign the vessel sails in', async () => {
    const { currentRoute } = await import('sly-svelte-location-router')
    const log = getChatLog()
    close = log.unsubscribeChat

    userProfile.set({ owner_id: 'home' } as unknown as Profile)
    ;(currentRoute as unknown as Writable<unknown>).set({ path: '/main/vehicles/ship-1', params: { id: 'ship-1' } })
    await Promise.resolve()
    await Promise.resolve()

    expect(get(currentCampaignId)).toBe('camp-9')
    ;(currentRoute as unknown as Writable<unknown>).set(null)
  })
})

const logged = (author: string | undefined, fields: Partial<RollLogItem> = {}): ChatLog[number] => ({
  createdAt: new Date('2026-12-16T10:00:00.000Z'),
  type: 'roll',
  data: { type: 'skill', text: 'A roll', formula: '1d20+3', roll: 14, total: 17, details: '14', rolledAt: '2026-12-16T10:00:00.000Z', author, ...fields }
})

const said = (query: string, author?: string): ChatLog[number] => ({
  createdAt: new Date('2026-12-16T10:00:00.000Z'),
  type: 'chat',
  data: { sentAt: new Date('2026-12-16T10:00:00.000Z'), returnedAt: new Date('2026-12-16T10:00:00.000Z'), query, message: 'Rolled 1d20 for 20', author }
})

describe('the roll stats of one author', () => {
  it('counts only the rolls of the author it is asked about', () => {
    const log = [logged('Dis'), logged('Lars'), logged('Dis'), logged('Lars'), logged('Dis')]

    expect(getRollStats(log, 'Dis').entries).toBe(3)
  })

  it('counts a local roll with no author as the player own', () => {
    expect(getRollStats([logged(undefined), logged('Lars')], 'Dis').entries).toBe(1)
  })

  it('averages the d20 faces alone, to one decimal', () => {
    const log = [
      logged('Dis', { formula: '1d20+5', roll: 13 }),
      logged('Dis', { formula: '1d20+3', roll: 14 }),
      logged('Dis', { formula: '1d20', roll: 11 }),
      logged('Dis', { type: 'damage', formula: '2d6', roll: 9, total: 9 })
    ]
    const stats = getRollStats(log, 'Dis')

    expect(stats.d20s).toBe(3)
    expect(stats.average).toBe(12.7)
  })

  it('names a 20 a crit and a 1 a fail, on a d20 alone', () => {
    const log = [
      logged('Dis', { formula: '1d20', roll: 20 }),
      logged('Dis', { formula: '2d20kl1', roll: 1 }),
      logged('Dis', { formula: '1d20', roll: 7 }),
      logged('Dis', { formula: '1d4', roll: 1 })
    ]
    const stats = getRollStats(log, 'Dis')

    expect(stats.crits).toBe(1)
    expect(stats.fails).toBe(1)
  })

  it('sums damage dealt and healing done by the total', () => {
    const log = [
      logged('Dis', { type: 'damage', formula: '2d6', total: 9 }),
      logged('Dis', { type: 'damage', formula: '1d12', total: 12 }),
      logged('Dis', { type: 'heal', formula: '2d8', total: 7 }),
      logged('Dis', { type: 'skill', total: 18 })
    ]
    const stats = getRollStats(log, 'Dis')

    expect(stats.dealt).toBe(21)
    expect(stats.healed).toBe(7)
  })

  it('gives an average of 0 and no crits to an author with no d20 roll', () => {
    const stats = getRollStats([logged('Dis', { type: 'damage', formula: '2d6', roll: 12, total: 12 })], 'Dis')

    expect(stats).toEqual({ entries: 1, d20s: 0, average: 0, crits: 0, fails: 0, dealt: 12, healed: 0 })
  })

  it('ignores chat items whatever they carry', () => {
    expect(getRollStats([said('/roll 1d20'), said('Hello')], 'Dis').entries).toBe(0)
  })
})

describe('the author runs of the log', () => {
  it('gathers consecutive rolls by one author into one run', () => {
    const groups = getRollGroups([logged('Dis'), logged('Dis'), logged('Lars')])

    expect(groups.map((group) => group.items.length)).toEqual([2, 1])
    expect(groups.map((group) => group.author)).toEqual(['Dis', 'Lars'])
  })

  it('keeps a message in the run of its author, between their rolls', () => {
    const groups = getRollGroups([logged('Dis'), said('Hello', 'Dis'), logged('Dis')])

    expect(groups.map((group) => group.items.length)).toEqual([3])
  })

  it('gathers consecutive messages by one author into one run', () => {
    expect(getRollGroups([said('Hello', 'Dis'), said('Again', 'Dis')])).toHaveLength(1)
  })

  it('starts a new run at every change of author', () => {
    const groups = getRollGroups([logged('Dis'), said('Hello', 'Lars'), logged('Dis')])

    expect(groups.map((group) => group.author)).toEqual(['Dis', 'Lars', 'Dis'])
  })
})

describe('the calculator of the chat', () => {
  it('reads a sum with brackets, powers and the order a player expects', () => {
    expect(getCalc('2 + 3 * (4 - 1)')).toBe(11)
    expect(getCalc('2^3^2')).toBe(512)
    expect(getCalc('-7 % 3 + 10 / 4')).toBe(1.5)
  })

  it('reads nothing that is not a sum', () => {
    expect(getCalc('2 + x')).toBeNull()
    expect(getCalc('(2 + 3')).toBeNull()
    expect(getCalc('1 / 0')).toBeNull()
    expect(getCalc('')).toBeNull()
  })
})

describe('the lines a player sent from the composer', () => {
  it('keeps each sent line once, in order, per player', () => {
    putSentLine('history-a', '/r 1d20')
    putSentLine('history-a', '/r 1d20')
    putSentLine('history-a', 'Ready')
    putSentLine('history-b', 'Elsewhere')

    expect(getSentLines('history-a')).toEqual(['/r 1d20', 'Ready'])
    expect(getSentLines('history-b')).toEqual(['Elsewhere'])
  })

  it('keeps no blank line in a player\'s history', () => {
    putSentLine('history-blank', 'Ready')
    putSentLine('history-blank', '  ')

    expect(getSentLines('history-blank')).toEqual(['Ready'])
  })

  it('keeps only a player\'s last hundred sent lines', () => {
    for (let at = 0; at < 101; at++) putSentLine('history-full', `line ${at}`)

    const held = getSentLines('history-full')
    expect(held).toHaveLength(100)
    expect(held[0]).toBe('line 1')
  })

  it('reads a stored history that is not a list of lines as no history', () => {
    localStorage.setItem('chat_sent:history-odd', '{"line":1}')
    localStorage.setItem('chat_sent:history-torn', 'not json')

    expect(getSentLines('history-odd')).toEqual([])
    expect(getSentLines('history-torn')).toEqual([])
  })

  it('walks up to the oldest line and down back to the draft, never past either end', () => {
    expect(getRecallAt(2, 2, -1)).toBe(1)
    expect(getRecallAt(2, 0, -1)).toBe(0)
    expect(getRecallAt(2, 1, 1)).toBe(2)
    expect(getRecallAt(2, 2, 1)).toBe(2)
    expect(getRecallAt(0, 0, -1)).toBe(0)
  })
})

describe('the edits of the composer input', () => {
  it('undoes an edit and a recall, then redoes them in order', () => {
    let edits = putInputEdit({ past: [], future: [] }, '')
    edits = putInputEdit(edits, 'Hel')

    const back = getInputEdit(edits, '/r 2d6', true)
    expect(back?.text).toBe('Hel')
    const further = getInputEdit(back!.edits, 'Hel', true)
    expect(further?.text).toBe('')
    expect(getInputEdit(further!.edits, '', true)).toBeNull()

    const again = getInputEdit(further!.edits, '', false)
    expect(again?.text).toBe('Hel')
    expect(getInputEdit(again!.edits, 'Hel', false)?.text).toBe('/r 2d6')
  })

  it('clears what could be redone once a new edit is made', () => {
    const back = getInputEdit(putInputEdit({ past: [], future: [] }, 'one'), 'two', true)
    expect(putInputEdit(back!.edits, 'one').future).toEqual([])
  })

  it('records an unchanged text as one edit, not two', () => {
    const edits = putInputEdit(putInputEdit({ past: [], future: [] }, 'same'), 'same')

    expect(edits.past).toEqual(['same'])
  })

  it('redoes nothing when nothing was undone', () => {
    expect(getInputEdit({ past: ['a'], future: [] }, 'b', false)).toBeNull()
  })
})
