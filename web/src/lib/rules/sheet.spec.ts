import { describe, expect, it } from 'vitest'
import belt from '../../../public/sources/items/belt-of-dwarvenkind.json'
import cloak from '../../../public/sources/items/cloak-of-protection.json'
import gauntlets from '../../../public/sources/items/gauntlets-of-ogre-power.json'
import dnd5e from '../../../public/sources/systems/dnd5e.json'
import barbarian from '../../../public/sources/systems/barbarian-unarmored-defence.json'
import defense from '../../../public/sources/systems/fighting-style-defense.json'
import monk from '../../../public/sources/systems/monk-unarmored-defence.json'
import natural from '../../../public/sources/systems/natural-armor.json'
import type { Character, CharacterInventoryItem } from '../character.types'
import lars from '../character.fixture'
import { getCarriedItem, getItemGrants, type Item } from '../resources'
import acid from '../../../public/sources/items/acid.json'
import arrows from '../../../public/sources/items/arrows.json'
import chainMail from '../../../public/sources/items/chain-mail.json'
import explorersPack from '../../../public/sources/items/explorers-pack.json'
import longswordDocument from '../../../public/sources/items/longsword.json'
import potion from '../../../public/sources/items/potion-of-healing.json'
import shieldDocument from '../../../public/sources/items/shield.json'
import { getResolvedCharacter } from './derive'
import { getAmmunition, getAmmunitionType, getAppliedItems, getArmorClassBreakdown, getAttackActions, getAttackReach, getAttributeId, getAttunedInventory, getAttunement, getCarriedWeight, getChargesLeft, getCoinShares, getCoinValue, getCoinWeight, getContainers, getEncumbrance, getGlossaryEntry, getInventoryValue, getItemFilter, getItemSlot, getRecharging, getReplacedAttunement, getRestRecharges, getRollBreakdown, getSaveNotes, getSheet, getSkillId, getSlotPins, getSpentInventory, getTierId, getWeaponAttacks, getWornSlots, isActionShown } from './sheet'
import type { RuleSystem, RuleSystemOverlay } from './spec.types'
import { getMergedSystem } from './system'

const core = dnd5e as RuleSystem

describe('identifier mapping', () => {
  it('maps an ability title to its system id', () => {
    expect(getAttributeId('Strength')).toBe('str')
    expect(getAttributeId('  dexterity ')).toBe('dex')
  })

  it('maps a skill name to a camel case id', () => {
    expect(getSkillId('Animal Handling')).toBe('animalHandling')
    expect(getSkillId('Sleight of Hand')).toBe('sleightOfHand')
    expect(getSkillId('Perception')).toBe('perception')
  })

  it('maps a proficiency multiplier to a tier id', () => {
    expect(getTierId(core.proficiencyTiers, 0)).toBe('none')
    expect(getTierId(core.proficiencyTiers, 0.5)).toBe('half')
    expect(getTierId(core.proficiencyTiers, 1)).toBe('proficient')
    expect(getTierId(core.proficiencyTiers, 2)).toBe('expertise')
  })
})

describe('getSheet on the sample character', () => {
  const sheet = getSheet(lars, core)
  const resolved = getResolvedCharacter(core, sheet)

  it('carries the level', () => {
    expect(sheet.level).toBe(lars.info.level)
  })

  it('carries every ability score under its system id', () => {
    for (const ability of lars.abilities) {
      expect(sheet.attributes[getAttributeId(ability.title)]).toBe(ability.score)
    }
  })

  it('reproduces the stored initiative through the engine', () => {
    expect(resolved.derived.find((entry) => entry.id === 'initiative')?.value).toBe(lars.info.initiative)
  })

  it('reproduces the stored maximum hit points through the engine', () => {
    expect(resolved.pools.find((entry) => entry.id === 'hitPoints')?.max).toBe(lars.info.hp.max)
  })

  it('reproduces the stored speed through the engine', () => {
    const speed = resolved.derived.find((entry) => entry.id === 'speed')?.value
    expect(speed).toBe(Number.parseInt(lars.info.speed, 10))
  })

  it('reproduces the stored darkvision of 60 ft through the engine', () => {
    expect(resolved.senses.find((entry) => entry.id === 'darkvision')?.value).toBe(60)
  })

  it('reaches nothing from a stored sense whose range is not a number', () => {
    const keen = getResolvedCharacter(core, getSheet({ ...lars, senses: [{ title: 'Darkvision', score: 'keen' }] }, core))
    expect(keen.senses.find((entry) => entry.id === 'darkvision')?.value).toBe(0)
  })

  it('reproduces every stored skill modifier through the engine', () => {
    for (const skill of lars.skills) {
      const id = getSkillId(skill.name)
      const derived = resolved.skills.find((entry) => entry.id === id)
      if (!derived) continue
      expect([id, derived.value]).toEqual([id, skill.modifier])
    }
  })

  it('reproduces every stored saving throw through the engine', () => {
    for (const save of lars.savingThrows) {
      const id = getAttributeId(save.title)
      const derived = resolved.saves.find((entry) => entry.id === id)
      if (!derived) continue
      expect([id, derived.value]).toEqual([id, save.modifier])
    }
  })

  it('carries damage taken as spent hit points', () => {
    const pool = resolved.pools.find((entry) => entry.id === 'hitPoints')
    expect(pool?.spent).toBe(lars.info.hp.max - lars.info.hp.current)
    expect(pool?.remaining).toBe(lars.info.hp.current)
  })

  it('carries the custom resource pool the character owns', () => {
    expect(sheet.pools[getSkillId(lars.special.name)]).toBe(lars.special.max - lars.special.current)
  })
})

describe('what a character wears', () => {
  const held = (document: typeof cloak | typeof gauntlets | typeof belt, equipped: boolean, attuned: boolean): CharacterInventoryItem => ({
    id: document.name,
    title: document.name,
    type: 'misc',
    rarity: 'uncommon',
    attributes: [],
    description: '',
    value: { amount: 0, currency: 'gp' },
    weight: 0,
    quantity: 1,
    equippable: true,
    equipped,
    attunement: { required: document.attunement, attuned },
    grants: getItemGrants(document.grants)
  })
  const resolve = (...inventory: CharacterInventoryItem[]) => getResolvedCharacter(core, getSheet({ ...lars, inventory }, core))
  const bare = resolve()
  const armorClass = (resolved: typeof bare) => resolved.derived.find((entry) => entry.id === 'armorClass')?.value
  const strength = (resolved: typeof bare) => resolved.attributes.find((entry) => entry.id === 'str')?.score

  it('sets Strength to 19 with Gauntlets of Ogre Power equipped and attuned, and not before they are attuned', () => {
    expect(strength(resolve(held(gauntlets, true, true)))).toBe(19)
    expect(strength(resolve(held(gauntlets, true, false)))).toBe(strength(bare))
  })

  it('raises armor class and every save by 1 with a Cloak of Protection equipped and attuned, counting it once', () => {
    const warded = resolve(held(cloak, true, true))
    expect(armorClass(warded)).toBe(15)
    expect(warded.saves.map((save) => save.value)).toEqual(bare.saves.map((save) => save.value + 1))
  })

  it('changes nothing with a Cloak of Protection carried', () => {
    const carried = resolve(held(cloak, false, true))
    expect(armorClass(carried)).toBe(14)
    expect(carried.saves).toEqual(bare.saves)
  })

  it('notes the advantage on Constitution saves against poison under a Belt of Dwarvenkind, and the Cloak of Protection as one +1 for every save', () => {
    const notes = getSaveNotes(getAppliedItems([held(belt, true, true), held(cloak, true, true)], core), core)
    expect(notes).toEqual([
      { kind: 'advantage', title: 'Constitution', note: 'against poison' },
      { kind: 'bonus', title: 'Saving Throws', value: 1 }
    ])
  })

  it('writes how a save is made, the Cloak of Protection as its own line and the lines summing to the bonus', () => {
    const cloaked = held(cloak, true, true)
    const warded = resolve(cloaked)
    const breakdown = getRollBreakdown('save', 'wis', getAppliedItems([cloaked], core), warded)
    expect(breakdown?.total).toBe(warded.saves.find((save) => save.id === 'wis')?.value)
    expect(breakdown?.lines.at(-1)).toEqual({ title: cloak.name, value: 1 })
    expect(breakdown?.lines.reduce((all, line) => all + line.value, 0)).toBe(breakdown?.total)
  })

  it('notes a skill held at no tier as not proficient', () => {
    const skill = bare.skills.find((one) => one.multiplier === 0)!
    expect(getRollBreakdown('skill', skill.id, [], bare)?.lines[0].note).toBe('not proficient')
  })

  it('notes no save for an advantage that names none', () => {
    const vague = { ...held(belt, true, true), grants: { ...getItemGrants(belt.grants), advantages: [{ id: '', name: 'Saves against spells', note: '' }] } }
    expect(getSaveNotes(getAppliedItems([vague], core), core)).toEqual([])
  })

  it('refuses a fourth attunement', () => {
    const attuned = [held(cloak, true, true), { ...held(gauntlets, true, true), id: 'left' }, { ...held(gauntlets, false, true), id: 'right' }]
    const { slots } = getAttunement(attuned, bare)
    expect(slots).toBe(3)
    expect(getAttunedInventory([...attuned, { ...held(cloak, false, false), id: 'fourth' }], 'fourth', true, slots)).toBeNull()
    expect(getAttunedInventory(attuned, cloak.name, false, slots)?.filter((item) => item.attunement?.attuned)).toHaveLength(2)
  })

  it('equips what it attunes to, and leaves it equipped when attunement ends', () => {
    const loose = { ...held(cloak, false, false), id: 'loose' }
    const attuned = getAttunedInventory([loose], 'loose', true, 3)?.[0]
    expect(attuned).toMatchObject({ equipped: true, attunement: { attuned: true } })
    expect(getAttunedInventory([attuned!], 'loose', false, 3)?.[0]).toMatchObject({ equipped: true, attunement: { attuned: false } })
  })

  it('attunes a fourth in place of one of three, and never past the slots', () => {
    const attuned = [held(cloak, true, true), { ...held(gauntlets, true, true), id: 'left' }, { ...held(gauntlets, false, true), id: 'right' }]
    const fourth = { ...held(cloak, false, false), id: 'fourth' }
    const { slots } = getAttunement(attuned, bare)
    const replaced = getReplacedAttunement([...attuned, fourth], 'left', 'fourth', slots)
    expect(replaced?.filter((item) => item.attunement?.attuned).map((item) => item.id)).toEqual([cloak.name, 'right', 'fourth'])
    expect(getReplacedAttunement([...attuned, fourth], 'fourth', 'fourth', slots)).toBeNull()
  })
})

describe('what a character carries', () => {
  const carried = (id: string, type: CharacterInventoryItem['type'], weight: number, quantity: number, amount: number, extra: Partial<CharacterInventoryItem> = {}): CharacterInventoryItem => ({
    id,
    title: id,
    type,
    rarity: 'common',
    attributes: [],
    description: '',
    value: { amount, currency: 'gp' },
    weight,
    quantity,
    equippable: true,
    equipped: false,
    ...extra
  })

  it('weighs two handaxes at 2 lb each and twenty arrows at 0.05 lb each as 5 lb', () => {
    expect(getCarriedWeight([carried('handaxe', 'weapon', 2, 2, 5), carried('arrows', 'ammunition', 0.05, 20, 0.05)], {}, core)).toBeCloseTo(5)
  })

  it('prices every item, the first of each coin included, as many times as there are of it', () => {
    const potion = carried('potion', 'consumable', 0.5, 2, 50)
    const rope = { ...carried('rope', 'misc', 10, 1, 2), value: { amount: 2, currency: 'sp' as const } }
    expect(getInventoryValue([potion, rope])).toEqual({ gp: 100, sp: 2 })
  })

  it('spends arrows only for a weapon with the ammunition property, and never for a thrown or a melee weapon', () => {
    const arrows = carried('arrows', 'ammunition', 0.05, 20, 0.05, { equipped: true })
    const shortbow = carried('shortbow', 'weapon', 2, 1, 25, { attributes: ['ammunition', 'two-handed'] })
    const handaxe = carried('handaxe', 'weapon', 2, 1, 5, { attributes: ['light', 'thrown'] })
    const warhammer = carried('warhammer', 'weapon', 2, 1, 15, { attributes: ['versatile'] })
    const inventory = [arrows, shortbow, handaxe, warhammer]
    expect(getAmmunition(inventory, shortbow, core)?.id).toBe('arrows')
    expect(getAmmunitionType(handaxe, core)).toBe('')
    expect(getAmmunitionType(warhammer, core)).toBe('')
  })

  it('reads a melee weapon stored with a 5 ft range as melee, a handaxe as thrown, a shortbow and a spell as ranged', () => {
    const handaxe = carried('handaxe', 'weapon', 2, 1, 5, { attributes: ['light', 'thrown'] })
    const shortbow = carried('shortbow', 'weapon', 2, 1, 25, { attributes: ['ammunition'] })
    const warhammer = carried('warhammer', 'weapon', 2, 1, 15, { attributes: ['versatile'] })
    expect(getAttackReach({ normal: 5, max: 5 }, warhammer, core)).toBe('melee')
    expect(getAttackReach({ normal: 20, max: 60 }, handaxe, core)).toBe('thrown')
    expect(getAttackReach({ normal: 80, max: 320 }, shortbow, core)).toBe('ranged')
    expect(getAttackReach({ normal: 120, max: 120 }, undefined, core)).toBe('ranged')
  })

  it('holds what Strength 12 carries at 180 lb from the rules, whatever the sheet stored', () => {
    const resolved = getResolvedCharacter(core, getSheet({ ...lars, info: { ...lars.info, carry_capacity: 0 } }, core))
    expect(resolved.scope['derived.carryCapacity']).toBe(180)
  })

  it('finds no ammunition by its name: arrows carried as a consumable are not spent', () => {
    const shortbow = carried('shortbow', 'weapon', 2, 1, 25, { attributes: ['ammunition'] })
    expect(getAmmunition([carried('Arrows', 'consumable', 0.05, 20, 0.05, { equipped: true }), shortbow], shortbow, core)).toBeNull()
  })
})

describe('what a character wears and wields', () => {
  const brann = (score: Record<string, number>) => Object.entries(score).map(([title, value]) => ({ id: title, title, score: value, modifier: Math.floor((value - 10) / 2) }))
  const worn = (id: string, ac: CharacterInventoryItem['properties'], equipped = true, tags: string[] = []): CharacterInventoryItem => ({
    id,
    title: id,
    type: 'armor',
    rarity: 'common',
    attributes: tags,
    description: '',
    value: { amount: 0, currency: 'gp' },
    weight: 0,
    quantity: 1,
    equippable: true,
    equipped,
    properties: ac
  })
  const chainMail = worn('Chain Mail', { armor: 'heavy', strength: 13, ac: { base: 16, bonus: 0, dexModifier: false, maxDexBonus: 0 } })
  const shield = worn('Shield', { ac: { base: 0, bonus: 2, dexModifier: false, maxDexBonus: 0 } }, true, ['shield'])
  const leather = worn('Leather Armor', { armor: 'light', ac: { base: 11, bonus: 0, dexModifier: true, maxDexBonus: 0 } })
  const scale = worn('Scale Mail', { armor: 'medium', ac: { base: 14, bonus: 0, dexModifier: true, maxDexBonus: 2 } })
  const fighter = (dex: number, inventory: CharacterInventoryItem[], overlay: Character['overlay'] = null): Character => ({
    ...lars,
    info: { ...lars.info, level: 3, ac: 0, speed: '30 ft' },
    abilities: brann({ Strength: 16, Dexterity: dex, Constitution: 16 }),
    inventory,
    overlay
  })
  const armorClass = (character: Character, system = core) => getResolvedCharacter(system, getSheet(character, system)).scope['derived.armorClass']

  it('gives Brann in Chain Mail with a Shield armor class 18, his Dexterity left out', () => {
    expect(armorClass(fighter(12, [chainMail, shield]))).toBe(18)
  })

  it('gives Wren in Leather Armor 11 and her full Dexterity of 17, armor class 14', () => {
    expect(armorClass(fighter(17, [leather]))).toBe(14)
  })

  it('gives Maela in Scale Mail 14 and her Dexterity only up to 2, armor class 16, and 15 with Dexterity 12', () => {
    expect(armorClass(fighter(17, [scale]))).toBe(16)
    expect(armorClass(fighter(12, [scale]))).toBe(15)
  })

  it('gives armor carried but not worn nothing: Wren unarmored is 10 and her Dexterity, 13', () => {
    expect(armorClass(fighter(17, [{ ...leather, equipped: false }]))).toBe(13)
  })

  it('adds the bonus of a +1 Chain Mail, armor class 17', () => {
    expect(armorClass(fighter(12, [{ ...chainMail, properties: { ...chainMail.properties, ac: { ...chainMail.properties!.ac!, bonus: 1 } } }]))).toBe(17)
  })

  it('takes a class overlay of 13 and Dexterity for unarmored, 15 at Dexterity 15, and lets worn armor replace it again', () => {
    const resilience = { id: 'resilience', title: 'Draconic Resilience', version: '1.0.0', derived: [{ id: 'unarmored', title: 'Unarmored Defence', value: '13 + mod.dex', hidden: true }] }
    const system = getMergedSystem(core, resilience)
    expect(armorClass(fighter(15, [], resilience), system)).toBe(15)
    expect(armorClass(fighter(15, [chainMail], resilience), system)).toBe(16)
  })

  it('gives Lars in Leather Armor with Dexterity 18 the armor class 15 he has stored, from what he wears', () => {
    expect(getResolvedCharacter(core, getSheet(lars, core)).scope['derived.armorClass']).toBe(15)
  })

  it('slows a wearer of Chain Mail by 10 feet below Strength 13, and not at 13', () => {
    const speed = (strength: number) => getResolvedCharacter(core, getSheet({ ...fighter(12, [chainMail]), abilities: brann({ Strength: strength }) }, core)).scope['derived.speed']
    expect(speed(12)).toBe(20)
    expect(speed(13)).toBe(30)
  })

  describe('the armor class breakdown', () => {
    const cloakWorn: CharacterInventoryItem = {
      id: cloak.name, title: cloak.name, type: 'misc', rarity: 'uncommon', attributes: [], description: '', value: { amount: 0, currency: 'gp' },
      weight: 0, quantity: 1, equippable: true, equipped: true, attunement: { required: true, attuned: true }, grants: getItemGrants(cloak.grants)
    }
    const breakdown = (character: Character, system = core) => {
      const resolved = getResolvedCharacter(system, getSheet(character, system))
      const shown = getArmorClassBreakdown(character.inventory, resolved)
      expect(shown.total).toBe(resolved.scope['derived.armorClass'])
      expect(shown.lines.reduce((all, line) => all + line.value, 0)).toBe(shown.total)
      return { ...shown, lines: shown.lines.map(({ title, value }) => ({ title, value })), glyphs: shown.lines.map((line) => line.glyph) }
    }

    it('shows Brann at 20 as Chain Mail 16, Shield 2, Fighting Style: Defense 1 and Cloak of Protection 1, with no Dexterity', () => {
      const style = defense as RuleSystemOverlay
      const shown = breakdown(fighter(12, [chainMail, shield, cloakWorn], style), getMergedSystem(core, style))
      expect(shown.total).toBe(20)
      expect(shown.lines).toEqual([
        { title: 'Chain Mail', value: 16 },
        { title: 'Shield', value: 2 },
        { title: 'Fighting Style: Defense', value: 1 },
        { title: 'Cloak of Protection', value: 1 }
      ])
      expect(shown.categories.map((one) => one.id)).toEqual(['heavy', 'shield'])
    })

    it('shows Wren in Leather Armor at 14 as Leather Armor 11 and her full Dexterity of 3', () => {
      const shown = breakdown(fighter(17, [leather]))
      expect(shown.lines).toEqual([{ title: 'Leather Armor', value: 11 }, { title: 'Dexterity', value: 3 }])
      expect(shown.categories.map((one) => one.id)).toEqual(['light'])
    })

    it('shows Maela in Scale Mail at 16 as Scale Mail 14 and her Dexterity of 3 only up to +2', () => {
      const shown = breakdown(fighter(17, [scale]))
      expect(shown.lines).toEqual([{ title: 'Scale Mail', value: 14 }, { title: 'Dexterity, up to +2', value: 2 }])
      expect(shown.categories.map((one) => one.id)).toEqual(['medium'])
    })

    it('marks each line with the glyph of where it comes from: the category of the armor, Dexterity, the unarmored defence', () => {
      expect(breakdown(fighter(17, [scale])).glyphs).toEqual(['armor', 'wind'])
      expect(breakdown(fighter(17, [])).glyphs).toEqual(['character'])
    })

    it('shows a monk with Dexterity 16 and Wisdom 15 at 15 as one line of Unarmored Defence (Monk)', () => {
      const way = monk as RuleSystemOverlay
      const shown = breakdown({ ...fighter(16, [], way), abilities: brann({ Dexterity: 16, Wisdom: 15 }) }, getMergedSystem(core, way))
      expect(shown.lines).toEqual([{ title: 'Unarmored Defence (Monk)', value: 15 }])
      expect(shown.categories).toEqual([])
    })

    it('shows armor carried but not worn as nothing: Wren unarmored at 13 is one line of Unarmored Defence, and the Defense style adds no line', () => {
      expect(breakdown(fighter(17, [{ ...leather, equipped: false }])).lines).toEqual([{ title: 'Unarmored Defence', value: 13 }])
      const style = defense as RuleSystemOverlay
      expect(breakdown(fighter(12, [], style), getMergedSystem(core, style)).lines).toEqual([{ title: 'Unarmored Defence', value: 11 }])
    })
  })

  const weapon = (id: string, properties: CharacterInventoryItem['properties'], tags: string[] = []): CharacterInventoryItem => ({
    ...worn(id, properties, true, tags),
    type: 'weapon'
  })
  const longsword = weapon('Longsword', { weapon: 'martial', damage: { amount: 1, dice: 8, type: 'slashing', bonus: 0 }, versatile: { amount: 1, dice: 10, type: 'slashing', bonus: 0 } }, ['versatile'])
  const rapier = weapon('Rapier', { weapon: 'martial', damage: { amount: 1, dice: 8, type: 'piercing', bonus: 0 } }, ['finesse'])
  const longbow = weapon('Longbow', { weapon: 'martial', damage: { amount: 1, dice: 8, type: 'piercing', bonus: 0 }, range: { normal: 150, max: 600 } }, ['ammunition', 'heavy', 'two-handed'])
  const proficient = (...value: string[]) => [{ id: 'weapons', title: 'Weapons', value }]
  const attack = (character: Character, wielded: CharacterInventoryItem, proficients = proficient('Simple Weapons', 'Martial Weapons')) =>
    getWeaponAttacks([wielded], proficients, getResolvedCharacter(core, getSheet(character, core)))[0]

  it('hits with Brann\'s Longsword at Strength 16 and level 3 for +5 and 1d8 + 3, and 1d10 + 3 in two hands', () => {
    const swing = attack(fighter(12, []), longsword)
    expect(swing.toHit).toBe(5)
    expect([swing.damage?.[0].dice, swing.damage?.[0].bonus]).toEqual([8, 3])
    expect([swing.alternate?.damage[0].dice, swing.alternate?.damage[0].bonus]).toEqual([10, 3])
    expect([swing.description, swing.range]).toEqual(['Melee attack', { normal: 5, max: 5 }])
  })

  it('hits with Wren\'s Rapier by her higher Dexterity of 17, +5 and 1d8 + 3, though her Strength is 8', () => {
    const wren = { ...fighter(17, []), abilities: brann({ Strength: 8, Dexterity: 17 }) }
    const thrust = attack(wren, rapier, proficient('Rapiers'))
    expect([thrust.toHit, thrust.damage?.[0].bonus]).toEqual([5, 3])
  })

  it('adds no proficiency for a weapon the character is not proficient with: Wren\'s Longbow is +3', () => {
    const wren = { ...fighter(17, []), abilities: brann({ Strength: 8, Dexterity: 17 }) }
    const shot = attack(wren, longbow, proficient('Simple Weapons', 'Rapiers'))
    expect([shot.toHit, shot.damage?.[0].bonus, shot.description]).toEqual([3, 3, 'Ranged attack'])
  })

  it('adds a +1 weapon\'s bonus to hit and damage: +6 and 1d8 + 4', () => {
    const swing = attack(fighter(12, []), { ...longsword, properties: { ...longsword.properties, magic: 1 } })
    expect([swing.toHit, swing.damage?.[0].bonus]).toEqual([6, 4])
  })
})

describe('the attacks a sheet offers', () => {
  const resolved = getResolvedCharacter(core, getSheet(lars, core))
  const pistol = lars.inventory.find((item) => item.id === 'hand-cannon')!
  const armed = { ...pistol, properties: { ...pistol.properties, weapon: 'simple', damage: { amount: 1, dice: 8, type: 'piercing', bonus: 0 } } }
  const stored = { name: 'Hand Cannon', layout: 'Attack' as const, type: 'Action' as const, toHit: 9, itemId: 'hand-cannon' }
  const spell = { name: 'Fire Bolt', layout: 'Attack' as const, type: 'Action' as const, toHit: 7 }

  it('builds the attack of an equipped weapon in place of the stored one tied to it, and keeps a spell as stored', () => {
    const offered = getAttackActions([stored, spell], [armed], [], resolved)
    expect(offered.map((one) => [one.name, one.toHit])).toEqual([['Hand Cannon', 4], ['Fire Bolt', 7]])
  })

  it('keeps every stored action when the system builds no attacks', () => {
    expect(getAttackActions([stored, spell], [armed], [], { ...resolved, system: { ...core, items: { attunement: '3', applies: 'equipped' } } })).toEqual([stored, spell])
  })
})

describe('charges an item holds', () => {
  const wand: CharacterInventoryItem = {
    id: 'wand', title: 'Wand of Magic Missiles', type: 'wand', rarity: 'uncommon', attributes: [], description: '',
    value: { amount: 0, currency: 'gp' }, weight: 1, quantity: 1, equippable: true, equipped: true,
    grants: getItemGrants({ charges: { max: 7, regain: '1d6 + 1', at: 'dawn' } })
  }

  it('leaves four of seven charges after a cast at 3rd level spends three', () => {
    const spent = getSpentInventory([wand], 'wand', 3)
    expect(spent && getChargesLeft(spent[0])).toBe(4)
  })

  it('refuses a cast that needs four with three left', () => {
    expect(getSpentInventory([{ ...wand, spent: 4 }], 'wand', 4)).toBeNull()
  })

  it('brings short rest recharges about on a short rest, and short and long rest ones on a long rest, never dawn', () => {
    expect(getRestRecharges(core.recharges ?? [], 'short')).toEqual(['shortRest'])
    expect(getRestRecharges(core.recharges ?? [], 'long')).toEqual(['shortRest', 'longRest'])
    expect(getRecharging([{ ...wand, spent: 3 }], getRestRecharges(core.recharges ?? [], 'long'))).toEqual([])
    expect(getRecharging([{ ...wand, spent: 3 }], ['dawn'])).toHaveLength(1)
  })
})

describe('what a pack holds and what a load weighs', () => {
  const carried = (id: string, weight: number, quantity: number, properties?: CharacterInventoryItem['properties'], inside?: string): CharacterInventoryItem => ({
    id, title: id, type: properties?.capacity ? 'container' : 'misc', rarity: 'common', attributes: [], description: '',
    value: { amount: 0, currency: 'gp' }, weight, quantity, equippable: false, equipped: false,
    ...(properties ? { properties } : {}), ...(inside ? { inside } : {})
  })
  const backpack = carried('backpack', 5, 1, { capacity: 30 })
  const bag = carried('bag', 15, 1, { capacity: 500, weightless: true })

  it('weighs 31 gp at 50 coins to the pound as 0.62 lb', () => {
    expect(getCoinWeight({ gp: 31 }, core)).toBeCloseTo(0.62)
  })

  it('counts what sits in a backpack toward the load and nothing of what sits in a Bag of Holding but the bag', () => {
    const inventory = [backpack, bag, carried('rope', 10, 1, undefined, 'backpack'), carried('pouch', 1, 1, { capacity: 6 }, 'bag'), carried('anvil', 50, 1, undefined, 'pouch')]
    expect(getCarriedWeight(inventory, { gp: 50 }, core)).toBe(5 + 15 + 10 + 1)
  })

  it('offers every container but the item itself and those it holds', () => {
    const pouch = carried('pouch', 1, 1, { capacity: 6 }, 'backpack')
    expect(getContainers([backpack, bag, pouch], backpack).map((one) => one.id)).toEqual(['bag'])
    expect(getContainers([backpack, bag, pouch], pouch).map((one) => one.id)).toEqual(['backpack', 'bag'])
  })

  it('is unencumbered up to 15 times Strength 12, 180 lb, and over capacity past it', () => {
    const resolved = getResolvedCharacter(core, getSheet(lars, core))
    expect(getEncumbrance(180, resolved)).toBeNull()
    expect(getEncumbrance(181, resolved)?.id).toBe('overCapacity')
  })

  it('prices 2 pp, 3 gp, 1 ep, 4 sp and 5 cp at 23.95 gp', () => {
    expect(getCoinValue({ pp: 2, gp: 3, ep: 1, sp: 4, cp: 5 }, core)).toBe(23.95)
  })
})

describe('coin shared at a table', () => {
  it('splits 100 gp and 7 sp among three as 34, 33 and 33 gp and 3, 2 and 2 sp, losing none', () => {
    const shares = getCoinShares({ gp: 100, sp: 7 }, 3, core)
    expect(shares.map((one) => [one.gp, one.sp])).toEqual([[34, 3], [33, 2], [33, 2]])
    expect(shares.reduce((all, one) => all + (one.gp ?? 0), 0)).toBe(100)
  })

  it('shares nothing among nobody', () => {
    expect(getCoinShares({ gp: 10 }, 0, core)).toEqual([])
  })
})

describe('the quick filter an item falls under', () => {
  const carry = (document: Record<string, unknown>): CharacterInventoryItem =>
    getCarriedItem({
      id: String(document.name), title: String(document.name), description: '', tags: (document.tags as string[]) ?? [], facts: [], images: [], image: '', frame: '',
      content: '', group: false, group_id: '', parent_id: '', owner_id: '', user_id: '', share_campaigns: [], share_users: [], created_at: null,
      category: String(document.category), subtype: '', rarity: 'common', attunement: false, attuned_by: '', consumable: Boolean(document.consumable),
      weight: 0, value: 0, notes: '', system: 'dnd5e', grants: getItemGrants({}), source: 'general', book: '', locked: false,
      properties: (document.properties as Item['properties']) ?? {}, pack: []
    })
  const filter = (document: Record<string, unknown>) => getItemFilter(carry(document), core)

  it('files a staff, a wand, a rod and a ring each under its own filter, not Misc', () => {
    expect(['staff', 'wand', 'rod', 'ring'].map((category) => filter({ name: category, category }))).toEqual(['staffs', 'wands', 'rods', 'rings'])
    expect(filter({ name: 'Rope', category: 'adventuring gear' })).toBe('misc')
  })

  it("files Brann's Chain Mail under Armor", () => {
    expect(filter(chainMail)).toBe('armor')
  })

  it('files a Shield under Shield, not Armor', () => {
    expect(filter(shieldDocument)).toBe('shield')
  })

  it('files a shield known only by its shield tag under Shield', () => {
    expect(filter({ name: 'Shield', category: 'armor', tags: ['shield'], properties: { ac: { base: 0, bonus: 2, dexModifier: false, maxDexBonus: 0 } } })).toBe('shield')
  })

  it('files a Longsword under Weapon', () => {
    expect(filter(longswordDocument)).toBe('weapon')
  })

  it('files a Potion of Healing under Potions', () => {
    expect(filter(potion)).toBe('potions')
  })

  it('files Acid, a consumable, under Misc and not Potions', () => {
    expect(filter(acid)).toBe('misc')
  })

  it('files a Spell Scroll under Scrolls', () => {
    expect(filter({ name: 'Spell Scroll', category: 'scroll', consumable: true })).toBe('scrolls')
  })

  it("files a Cloak of Protection, an Explorer's Pack and Arrows under Misc", () => {
    expect([cloak, explorersPack, arrows].map((one) => filter(one))).toEqual(['misc', 'misc', 'misc'])
  })

  it('files an item whose category the system does not name under Misc', () => {
    expect(filter({ name: 'Odd thing', category: 'relic' })).toBe('misc')
  })
})

describe('armor class features carried by overlays', () => {
  const scores = (values: Record<string, number>) => Object.entries(values).map(([title, score]) => ({ id: title, title, score, modifier: Math.floor((score - 10) / 2) }))
  const piece = (id: string, properties: CharacterInventoryItem['properties'], tags: string[] = []): CharacterInventoryItem => ({
    id, title: id, type: 'armor', rarity: 'common', attributes: tags, description: '', value: { amount: 0, currency: 'gp' },
    weight: 0, quantity: 1, equippable: true, equipped: true, properties
  })
  const shield = piece('Shield', { armor: 'shield', ac: { base: 2, bonus: 0, dexModifier: false, maxDexBonus: 0 } })
  const chainMail = piece('Chain Mail', { armor: 'heavy', ac: { base: 16, bonus: 0, dexModifier: false, maxDexBonus: 0 } })
  const leather = piece('Leather Armor', { armor: 'light', ac: { base: 11, bonus: 0, dexModifier: true, maxDexBonus: 0 } })
  const ac = (overlay: object, abilities: Record<string, number>, inventory: CharacterInventoryItem[]) => {
    const system = getMergedSystem(core, overlay as RuleSystemOverlay)
    const character = { ...lars, abilities: scores(abilities), inventory, info: { ...lars.info, ac: 0 } }
    return getResolvedCharacter(system, getSheet(character, system)).scope['derived.armorClass']
  }

  it('gives a barbarian with Dexterity 14 and Constitution 16 armor class 15 unarmored, 17 with a shield, and leather armor its own 13', () => {
    expect(ac(barbarian, { Dexterity: 14, Constitution: 16 }, [])).toBe(15)
    expect(ac(barbarian, { Dexterity: 14, Constitution: 16 }, [shield])).toBe(17)
    expect(ac(barbarian, { Dexterity: 14, Constitution: 16 }, [leather])).toBe(13)
  })

  it('gives a monk with Dexterity 16 and Wisdom 15 armor class 15 unarmored, and loses the Wisdom with a shield, 15 then 15', () => {
    expect(ac(monk, { Dexterity: 16, Wisdom: 15 }, [])).toBe(15)
    expect(ac(monk, { Dexterity: 16, Wisdom: 15 }, [shield])).toBe(15)
    expect(ac(monk, { Dexterity: 16, Wisdom: 18 }, [shield])).toBe(15)
  })

  it('gives natural armor 13 and Dexterity, 15 at Dexterity 14, and lets worn armor replace it', () => {
    expect(ac(natural, { Dexterity: 14 }, [])).toBe(15)
    expect(ac(natural, { Dexterity: 14 }, [chainMail])).toBe(16)
  })

  it('raises Brann in Chain Mail with a Shield from 18 to 19 with the Defense style, and leaves him unarmored as he was', () => {
    expect(ac({ id: 'none', title: 'None', version: '1' }, { Dexterity: 12 }, [chainMail, shield])).toBe(18)
    expect(ac(defense, { Dexterity: 12 }, [chainMail, shield])).toBe(19)
    expect(ac(defense, { Dexterity: 12 }, [])).toBe(11)
  })
})

describe('what the actions tab shows under each filter', () => {
  it('shows attacks, other actions and limited use features alike under All', () => {
    expect([isActionShown('', 'attack', 'Action'), isActionShown('', 'special', 'Bonus'), isActionShown('', 'limited')]).toEqual([true, true, true])
  })

  it('shows attacks of every type and nothing else under Attack', () => {
    expect([isActionShown('attack', 'attack', 'Action'), isActionShown('attack', 'attack', 'Bonus'), isActionShown('attack', 'special', 'Action'), isActionShown('attack', 'limited', 'Action')]).toEqual([true, true, false, false])
  })

  it('shows a bonus attack, a bonus action and a bonus limited feature under Bonus action, and hides an Action attack', () => {
    expect([isActionShown('bonus', 'attack', 'Bonus'), isActionShown('bonus', 'special', 'Bonus'), isActionShown('bonus', 'limited', 'Bonus'), isActionShown('bonus', 'attack', 'Action')]).toEqual([true, true, true, false])
  })

  it('shows limited use features only under Limited use', () => {
    expect([isActionShown('limited', 'limited'), isActionShown('limited', 'attack', 'Action'), isActionShown('limited', 'special', 'Other')]).toEqual([true, false, false])
  })

  it('takes a filter it does not know as All, and a feature of no type as Other', () => {
    expect(isActionShown('sideways', 'special', 'Reaction')).toBe(true)
    expect([isActionShown('other', 'limited'), isActionShown('action', 'limited')]).toEqual([true, false])
  })
})

describe('the body slots an item is worn in', () => {
  const carried = (id: string, type: string, change: Partial<CharacterInventoryItem> = {}): CharacterInventoryItem => ({
    id,
    title: id,
    type,
    rarity: 'common',
    attributes: [],
    description: '',
    value: { amount: 0, currency: 'gp' },
    weight: 0,
    quantity: 1,
    equippable: true,
    equipped: true,
    ...change
  })
  const staff = carried('Old Smoulder', 'weapon')
  const hide = carried('Hide Armor', 'armor', { attributes: ['medium'] })
  const shield = carried('Shield', 'armor', { attributes: ['shield'] })
  const cloak = carried('Cloak of Protection', 'misc', { slot: 'back' })
  const potion = carried('Potion of Healing', 'potion', { equippable: false, equipped: false })

  it('wears a weapon in the main hand, body armor on the chest and a shield in the off hand by the system', () => {
    expect([getItemSlot(staff, core), getItemSlot(hide, core), getItemSlot(shield, core)]).toEqual(['mainhand', 'chest', 'offhand'])
  })

  it('keeps a slot the item names over its category, and names none for a kind the system gives none', () => {
    expect(getItemSlot({ ...staff, slot: 'back' }, core)).toBe('back')
    expect([getItemSlot(cloak, core), getItemSlot(potion, core)]).toEqual(['back', ''])
  })

  it('takes no slot the system does not declare', () => {
    expect(getItemSlot({ ...potion, slot: 'tail' }, core)).toBe('')
  })

  it('fills each slot with what is equipped in it, in the system order, and leaves a carried item out', () => {
    const slots = getWornSlots([staff, hide, shield, cloak, { ...carried('Spare Cloak', 'misc', { slot: 'back' }), equipped: false }], core)
    expect(slots.map((one) => one.slot.id)).toEqual(core.items!.slots!.map((one) => one.id))
    expect(slots.filter((one) => one.items.length).map((one) => `${one.slot.id}:${one.items.map((item) => item.title).join('+')}`)).toEqual([
      'back:Cloak of Protection',
      'chest:Hide Armor',
      'mainhand:Old Smoulder',
      'offhand:Shield'
    ])
  })

  it('stands the head, chest, main hand, wrists and legs to the left of the figure from top to bottom, and the rest to the right', () => {
    const pins = getSlotPins(core.items!.slots!)
    const side = (start: boolean) => pins.filter((one) => one.start === start).sort((a, b) => a.row - b.row).map((one) => one.id)
    expect(side(true)).toEqual(['head', 'chest', 'mainhand', 'wrists', 'legs'])
    expect(side(false)).toEqual(['neck', 'back', 'pack', 'belt', 'offhand', 'feet'])
    expect(pins.every((one) => one.rows === (one.start ? 5 : 6))).toBe(true)
  })

  it('stands a lone slot first of its side', () => {
    expect(getSlotPins([{ id: 'head', title: 'Head', x: 0.6, y: 0.1 }])).toEqual([{ id: 'head', start: false, row: 0, rows: 1 }])
  })
})

describe('trinkets', () => {
  const charm: CharacterInventoryItem = {
    id: 'charm', title: 'Crow Feather Charm', type: 'trinket', rarity: 'common', attributes: [], description: '',
    value: { amount: 0, currency: 'gp' }, weight: 0, quantity: 1, equippable: false, equipped: false
  }

  it('are a category of their own with the art of their row, and ship with no list', () => {
    expect(core.items!.categories!.find((one) => one.id === 'trinket')).toMatchObject({ title: 'Trinket', art: '/sources/art/items/trinket.svg' })
  })

  it('fall under the quick filter that takes what no other does, and are worn in no slot', () => {
    expect(getItemFilter(charm, core)).toBe('misc')
    expect(getItemSlot(charm, core)).toBe('')
  })
})

describe('the glossary of sheet terms', () => {
  it('finds a term by its kind, title, alias or plural', () => {
    expect(getGlossaryEntry(core, 'languages', 'Elvish')?.id).toBe('languageElvish')
    expect(getGlossaryEntry(core, 'armor', 'Shield')?.id).toBe('armorShields')
    expect(getGlossaryEntry(core, 'tools', "thieves' tools")?.id).toBe('toolThieves')
  })

  it('keeps a word apart by the row it is written in', () => {
    expect(getGlossaryEntry(core, 'languages', 'Celestial')?.id).toBe('languageCelestial')
    expect(getGlossaryEntry(core, 'creatureTypes', 'Celestial')?.id).toBe('creatureCelestial')
    expect(getGlossaryEntry(core, 'weapons', 'Clubs')).toBeUndefined()
  })
})
