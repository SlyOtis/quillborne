import { getUserName, postCampaignChat } from './api'
import * as api from './api'
import type { Character as ApiCharacter, ChatEntry } from './api/types'
import type {CharacterContext, CharacterStore, RollLog, RollLogItem, RollResult} from "./types";
import {writable, get, type Unsubscriber, type Writable} from "svelte/store";
import type {Character, CharacterAbility, CharacterAction, CharacterCurrency, CharacterHeld, CharacterInfo, CharacterPicture, CharacterSpell, CharacterTrinket, ConditionInfo, Damage, DefenceInfo, Feat, FeatOption, SpellcastingClass, SpellsInfo, Statistics} from "./character.types";
import { addChangeLogEntry, ChangeActions, createStateSnapshot, type ChangeAction } from "./changelog";
import { getResolvedCharacter } from "./rules/derive";
import { getAttributeId, getAttunedInventory, getCoinShares, getRecharging, getReplacedAttunement, getRestRecharges, getSheet, getSpentInventory, isConsumable } from "./rules/sheet";
import { getExpressionValue } from "./rules/expression";
import { getCarriedItem, getRoomItem } from "./resources";
import { getSystemStack } from "./rules/system";
import { getDateTimeText, getWhenText } from "./dates";
import type { OmenReading, OmenSpec, RechargeSpec, ResolvedCharacter, Rest, RuleSystem } from "./rules/spec.types";
import type { ItemSpell } from "./rules/item.types";
import { user, userProfile } from "./stores/auth.store";
import { chatCampaignId } from "./stores/campaign.store";

const rollStore = writable<RollLog>(JSON.parse(localStorage.getItem('roll_log') || '[]'))
const sidebarStore = writable(JSON.parse(localStorage.getItem('sidebar') || 'true'))

export function getRollLog(): { rollStore: Writable<RollLog>, unsubscribeRoll: Unsubscriber } {
  return {
    rollStore,
    unsubscribeRoll: rollStore.subscribe(value => {
      localStorage.setItem('roll_log', JSON.stringify(value));
    })
  }
}


export function getSidebar() {
  return {
    sidebarStore,
    unsubscribeSidebar: sidebarStore.subscribe(value => {
      localStorage.setItem('sidebar', JSON.stringify(value))
    })
  }
}

export type RollMode = 'normal' | 'advantage' | 'disadvantage'

export const rollMode = writable<RollMode>('normal')
export const rollHidden = writable(false)

export const DICE_STYLES = [
  { id: 'ivory', title: 'Ivory' },
  { id: 'gem', title: 'Gem' },
  { id: 'metal', title: 'Metal' },
  { id: 'obsidian', title: 'Obsidian' }
] as const

export type DiceStyle = typeof DICE_STYLES[number]['id']

export type DiceThrow = '3d' | 'simple' | 'off'

export interface RollView {
  detail: 'full' | 'compact'
  grouped: boolean
  others: boolean
  dice: DiceStyle
  labels: boolean
  mode: RollMode
  times: boolean
  follow: boolean
  throwing: DiceThrow
}

const ROLL_VIEW: RollView = { detail: 'full', grouped: true, others: true, dice: 'metal', labels: true, mode: 'normal', times: true, follow: false, throwing: '3d' }

export const rollView = writable<RollView>({ ...ROLL_VIEW, ...JSON.parse(localStorage.getItem('roll_view') || '{}') })

rollView.subscribe(value => localStorage.setItem('roll_view', JSON.stringify(value)))

rollMode.set(get(rollView).mode)

export const DICE_THROWS: { id: DiceThrow, title: string, glyph: 'cube' | 'square' | 'close' }[] = [
  { id: "3d", title: "Thrown in 3D", glyph: "cube" },
  { id: "simple", title: "A simple die", glyph: "square" },
  { id: "off", title: "No throw", glyph: "close" }
]

export const ROLL_MODES: { id: RollMode, title: string, glyph: 'minus' | 'arrowup' | 'arrowdown' }[] = [
  { id: "normal", title: "Straight", glyph: "minus" },
  { id: "advantage", title: "With advantage", glyph: "arrowup" },
  { id: "disadvantage", title: "With disadvantage", glyph: "arrowdown" }
]

/** Sets the way every d20 rolls until it is changed again. */
export function putRollMode(next: RollMode) {
  rollView.update((view) => ({ ...view, mode: next }))
  rollMode.set(next)
}

/** Throws one d20 in the reader's dice style and throw, kept out of the log. */
export function postTestThrow() {
  const view = get(rollView)
  void import('./dice').then(({ postThrow }) => postThrow([{ die: 20, rolls: [Math.ceil(Math.random() * 20)] }], view.dice, view.throwing, 'A test die'))
}

export function deleteRollView() {
  rollView.set({ ...ROLL_VIEW })
  rollMode.set(ROLL_VIEW.mode)
}

export interface RollTally {
  taken: number
  spells: number
  features: number
}

const ROLL_TALLY: RollTally = { taken: 0, spells: 0, features: 0 }

/** What this device counted beside the log: damage taken, spell slots spent and feature uses spent. */
export const rollTally = writable<RollTally>({ ...ROLL_TALLY, ...JSON.parse(localStorage.getItem('roll_tally') || '{}') })

rollTally.subscribe(value => localStorage.setItem('roll_tally', JSON.stringify(value)))

export function putRollTally(count: Partial<RollTally>) {
  rollTally.update(tally => ({
    taken: tally.taken + (count.taken ?? 0),
    spells: tally.spells + (count.spells ?? 0),
    features: tally.features + (count.features ?? 0)
  }))
}

export function deleteRollLog() {
  rollStore.set([])
  rollTally.set({ ...ROLL_TALLY })
}

async function getRolls(die: number, amount: number): Promise<number[]> {
  const result = await fetch('https://www.random.org/integers/?format=plain&min=1&rnd=new&col=1&base=10&num=' + amount + '&max=' + die)
    .then(res => {
      if (!res.ok) throw new Error(`random.org answered ${res.status}`)
      return res.text()
    })
    .catch((reason: unknown) => {
      if (typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('showFunnyText', { detail: { text: 'The dice would not roll', category: 'criticalFail' } }))
      throw new Error(`random.org did not answer, so no dice were rolled: ${reason instanceof Error ? reason.message : String(reason)}`)
    });

  return result.split('\n').reduce((prev, curr) => {
    const res = parseInt(curr, 0)
    return isNaN(res) ? prev : [...prev, res]
  }, [] as number[])
}

export async function rollDice(groups: { die: number, amount: number }[]): Promise<number[][]> {
  const rolled = await Promise.all(groups.map(group => getRolls(group.die, group.amount)))

  const { postThrow } = await import('./dice')
  await postThrow(groups.map((group, index) => ({ die: group.die, rolls: rolled[index] })), get(rollView).dice, get(rollView).throwing)

  return rolled
}

export async function rollDie(die: number, amount: number): Promise<RollResult> {
  const [rolls] = await rollDice([{ die, amount }])

  return {
    sum: rolls.reduce((prev, curr) => prev + curr, 0),
    rolls
  }
}

export async function rollD20(): Promise<RollResult & { formula: string }> {
  const mode = get(rollMode)
  rollMode.set(get(rollView).mode)
  if (mode === 'normal') return { ...(await rollDie(20, 1)), formula: '1d20' }

  const res = await rollDie(20, 2)
  const kept = mode === 'advantage' ? Math.max(...res.rolls) : Math.min(...res.rolls)
  return { sum: kept, rolls: res.rolls, formula: mode === 'advantage' ? '2d20kh1' : '2d20kl1' }
}

export async function rollAbility(name: string, modifier: number, least = 0) {
  const res = await rollD20();
  const kept = Math.max(res.sum, least);
  const total = kept + modifier;

  writeRollLog('ability', `Rolled ${name} ${res.formula}${getLeastNote(res.sum, least)}`, res.formula, kept, total, res.rolls.join(','));
  
  // Trigger sound and visual feedback for ability checks
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 20) {
        type = 'critical'; // High success
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type
      }
    }));
  }
}

export async function rollSkill(name: string, modifier: number, proficiency: number, x?: number, y?: number, least = 0) {
  const res = await rollD20();
  const kept = Math.max(res.sum, least);
  const total = kept + modifier;

  writeRollLog('skill', `Rolled ${name} ${res.formula}${getLeastNote(res.sum, least)}`, res.formula, kept, total, res.rolls.join(','));
  
  // Trigger sound and visual feedback for skill checks
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    let funnyText = '';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20
      funnyText = `Natural 20! ${name} mastery!`;
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1
      funnyText = `Natural 1! Epic ${name} fail!`;
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 20) {
        type = 'critical'; // High success
        funnyText = `Excellent ${name}!`;
      } else if (total >= 15) {
        funnyText = `Good ${name}!`;
      } else if (total <= 5) {
        funnyText = `Poor ${name}...`;
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type,
        x: x,
        y: y
      }
    }));
    
    // Show funny text near click position if provided
    if (funnyText && x !== undefined && y !== undefined) {
      window.dispatchEvent(new CustomEvent('showFunnyText', {
        detail: { 
          text: funnyText, 
          category: type === 'critical' ? 'criticalHit' : type === 'miss' ? 'criticalFail' : 'spellCast',
          x: x,
          y: y
        }
      }));
    }
  }
}

export async function rollInitiative(modifier: number) {
  const res = await rollD20();
  const total = res.sum + modifier;
  
  writeRollLog('initiative', `Rolled Initiative ${res.formula}`, res.formula, res.sum, total, res.rolls.join(','));
  
  // Trigger sound and visual feedback for initiative
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 18) {
        type = 'critical'; // High initiative
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type
      }
    }));
  }
}

export async function rollSave(name: string, modifier: number, proficiency: number) {
  const res = await rollD20();
  const total = res.sum + modifier;
  
  writeRollLog('save', `Rolled ${name} saving throw ${res.formula}`, res.formula, res.sum, total, res.rolls.join(','));
  
  // Trigger sound and visual feedback for saving throws
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20 - automatic success
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1 - automatic failure
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 18) {
        type = 'critical'; // High save
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type
      }
    }));
  }
}

export async function rollPassive(name: string, modifier: number) {
  const res = await rollD20();
  const total = res.sum + modifier;
  
  writeRollLog('passive', `Rolled ${name} passive ${res.formula}`, res.formula, res.sum, total, res.rolls.join(','));
  
  // Trigger sound and visual feedback for passive checks
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 18) {
        type = 'critical'; // High passive roll
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type
      }
    }));
  }
}

/** The attacks whose last roll to hit was a natural 20, so their next damage roll adds the maximum of its dice. */
export const superCrits = writable<string[]>([])

/** Marks an attack as having rolled a natural 20 to hit, or clears the mark once its damage is rolled. */
export function putSuperCrit(name: string, on: boolean) {
  superCrits.update(names => on ? [...names.filter(one => one !== name), name] : names.filter(one => one !== name))
}

/** Calls a save into the roll log before the damage that rides on it: the DC and the save the targets make. */
export function postSaveCall(name: string, dc: number, save: string) {
  writeRollLog('save', `${name}: DC ${dc}, the target makes a ${save} save. Damage follows.`, `DC ${dc}`, dc, dc, String(dc))
}

/** Rolls an attack into the log and answers the natural roll of the d20. */
export async function rollAttack(name: string, modifier: number, entry?: CountedEntry): Promise<number> {
  const res = await rollD20();
  const total = res.sum + modifier;
  
  writeRollLog('attack', `Rolled ${name} attack ${res.formula}`, res.formula, res.sum, total, res.rolls.join(','), entry);
  
  // Trigger sound and visual feedback for attacks
  if (typeof window !== 'undefined') {
    let type: 'critical' | 'damage' | 'miss' = 'damage';
    
    if (res.sum === 20) {
      type = 'critical'; // Natural 20 - critical hit
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
      window.dispatchEvent(new CustomEvent('playSwordHit'));
    } else if (res.sum === 1) {
      type = 'miss'; // Natural 1 - critical miss
      window.dispatchEvent(new CustomEvent('playCriticalFail'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
      if (total >= 18) {
        type = 'critical'; // High attack roll
        window.dispatchEvent(new CustomEvent('playSwordHit'));
      }
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: total,
        type: type
      }
    }));
  }
  return res.sum;
}

export async function rollAttackWithAmmo(name: string, modifier: number, ammoId: string, entry?: CountedEntry): Promise<number> {
  // Consume ammunition first
  consumeAmmunition(ammoId);
  
  // Then perform the attack roll
  return rollAttack(name, modifier, entry);
}

/** Rolls damage into the log; a super crit adds the maximum of the dice on top of the roll. */
export async function rollDamage(name: string, die: number, amount: number, bonus: number, entry?: CountedEntry, crit = false) {
  const res = await rollDie(die, amount);
  const most = crit ? die * amount : 0;
  const totalDamage = res.sum + bonus + most;

  // Determine if it's a critical hit (natural 20 or max damage)
  const maxPossibleDamage = (die * amount) + bonus;
  const isCritical = crit || res.rolls.some(roll => roll === die) || totalDamage === maxPossibleDamage;

  writeRollLog('damage', `Rolled ${name} damage ${amount}d${die}${crit ? `, super crit plus ${most}` : ''}`, `${amount}d${die}`, res.sum, totalDamage, res.rolls.join(','), entry);
  
  // Trigger sound and damage display animation
  if (typeof window !== 'undefined') {
    if (isCritical) {
      window.dispatchEvent(new CustomEvent('playCriticalHit'));
      window.dispatchEvent(new CustomEvent('playSwordHit'));
    } else {
      window.dispatchEvent(new CustomEvent('playDiceRoll'));
    }
    
    window.dispatchEvent(new CustomEvent('showDamage', {
      detail: {
        damage: totalDamage,
        type: isCritical ? 'critical' : 'damage'
      }
    }));
  }
}

export async function rollDamageWithAmmo(name: string, die: number, amount: number, bonus: number, ammoId: string, entry?: CountedEntry, crit = false) {
  // Note: Ammunition is already consumed in rollAttackWithAmmo
  // This is just for the damage roll when using damage button separately
  return rollDamage(name, die, amount, bonus, entry, crit);
}

export function consumeAmmunition(ammoId: string) {
  const ammo = get(getCharacterStore().inventory).find(item => item.id === ammoId);
  if (!ammo || ammo.quantity <= 0) return;

  putItem({ ...ammo, quantity: ammo.quantity - 1 });

  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('showFunnyText', {
      detail: { text: ammo.quantity === 1 ? `Out of ${ammo.title}!` : `${ammo.title} used!`, category: ammo.quantity === 1 ? 'warning' : 'action' }
    }));
  }
}

export type ChatEntryFields = Omit<ChatEntry, 'id' | 'owner_id' | 'created_at' | 'updated_at'>

export function getAuthor(): { author_id: string, author_name: string } {
  const account = get(user);
  const profile = get(userProfile);

  return {
    author_id: account?.user_id ?? '',
    author_name: profile?.display_name || (account ? getUserName(account) : '') || 'Someone'
  }
}

export function asRollEntry(item: RollLogItem): ChatEntryFields {
  const dice = (item.details ?? '')
    .split(',')
    .map(part => parseInt(part.trim(), 10))
    .filter(part => !isNaN(part));

  return {
    ...getAuthor(),
    kind: 'roll',
    body: item.text ?? '',
    query: '',
    is_hidden: get(rollHidden),
    roll_kind: item.type ?? 'roll',
    formula: item.formula ?? '',
    dice: dice.length ? dice : [item.roll ?? 0],
    roll: item.roll ?? 0,
    total: item.total ?? 0
  }
}

export function writeRollLog(
  type: string,
  text: string,
  formula: string,
  roll: number,
  total: number,
  details?: string,
  entry?: CountedEntry
) {
  const item: RollLogItem = {type, text, formula, roll, total, details, rolledAt: Date()}
  if (entry) putStatistics(entry, { roll: 1, damage: type === 'damage' ? total : 0, healing: type === 'heal' ? total : 0 })
  const campaignId = get(chatCampaignId);

  if (campaignId) {
    postCampaignChat(campaignId, asRollEntry(item))
      .catch(error => console.error('Campaign chat entry did not save:', error));
    return
  }

  rollStore.update(state => {
    state.push(item)
    return state
  })
}

export function addCurrencies(currency: CharacterCurrency, currency2: CharacterCurrency): CharacterCurrency {
  return (Object.keys(currency2) as [curr: keyof CharacterCurrency]).reduce((prev, curr): CharacterCurrency => {
    return {
      ...prev,
      [curr]: (prev?.[curr] || 0) + (currency2?.[curr] || 0),
    }
  }, currency)
}

export function resetCharacterLevel(targetLevel: number = 4) {
  // Reset character level and related stats
  const store = getCharacterStore();
  
  store.info.update(currentInfo => ({
    ...currentInfo,
    level: targetLevel,
    proficiencyBonus: Math.ceil(targetLevel / 4) + 1, // Standard D&D proficiency progression
    hp: {
      ...currentInfo.hp,
      // Reset HP to appropriate level 4 values (assuming d8 hit die + CON modifier)
      current: 34,
      max: 34
    },
    class: {
      ...currentInfo.class,
      hitDice: {
        amount: targetLevel,
        die: 8
      }
    }
  }));
  
  // Clear localStorage to ensure the reset sticks
  localStorage.removeItem('ch_info');
  
  // Trigger success message
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('showFunnyText', {
      detail: { 
        text: `Character reset to level ${targetLevel}!`, 
        category: 'levelUp' 
      }
    }));
  }
  
  return targetLevel;
}

export function getEmptyCharacter(): Character {
  return {
    info: getEmptyCharacterInfo(),
    feats: [],
    abilities: [],
    savingThrows: [],
    skills: [],
    senses: [],
    actions: [],
    spells: [],
    proficients: [],
    inventory: [],
    currency: {},
    background: {title: '', description: ''},
    special: {name: '', regain: '', current: 0, max: 0},
    soundBoard: {id: 'default_soundboard', name: 'Sound Board', clips: []},
    systems: ['dnd5e'],
    overlay: null
  }
}

const characterWriteDelay = 600;

export const characterWriteError = writable('');

let characterStoreInstance: CharacterStore | null = null;
let characterStoreId: string | null = null;
let characterWriteTimer: ReturnType<typeof setTimeout> | undefined;
let characterWritten = '';
let characterReadOnly = false;
let characterRevision = 0;
let characterQueue: Promise<unknown> = Promise.resolve();

/** Holds the sheet on screen back from the vault, for a sheet the reader may read but not change. */
export function setCharacterReadOnly(on: boolean) {
  characterReadOnly = on;
  if (on) clearTimeout(characterWriteTimer);
}

// Helper function to update character store with change tracking
export function updateCharacterWithChangeLog<K extends keyof Character>(
  property: K,
  updater: (current: Character[K]) => Character[K],
  action: ChangeAction,
  description: string,
  metadata?: any
) {
  const store = getCharacterStore();
  
  // Get current state before change
  let beforeState: any;
  const unsubscribe = (store[property] as any).subscribe((current: any) => {
    beforeState = current;
  });
  unsubscribe();
  
  if (beforeState === undefined) {
    throw new Error(`Failed to get current state for property ${String(property)}`);
  }
  
  // Apply the change
  const stamped = property === 'feats' || property === 'spells' || property === 'inventory';
  (store[property] as any).update((current: Character[K]) => {
    const next = updater(current);
    return stamped ? getStampedEntries((current ?? []) as Counted[], (next ?? []) as Counted[], new Date().toISOString()) : next;
  });
  
  // Get state after change
  let afterState: any;
  const unsubscribeAfter = (store[property] as any).subscribe((current: any) => {
    afterState = current;
  });
  unsubscribeAfter();
  
  if (afterState === undefined) {
    throw new Error(`Failed to get updated state for property ${String(property)}`);
  }
  
  // Log the change
  addChangeLogEntry({
    action,
    description,
    beforeState: { [property]: createStateSnapshot(beforeState) } as Partial<Character>,
    afterState: { [property]: createStateSnapshot(afterState) } as Partial<Character>,
    revertible: true,
    metadata
  });
}

function getCharacterState(store: CharacterStore): Character {
  const {unsubscribe, ...rest} = store;

  return Object.entries(rest).reduce(
    (prev, [key, value]) => ({...prev, [key]: get(value as Writable<unknown>)}),
    {} as Character
  );
}

/**
 * Sends one write of the sheet on screen with the revision it last read, one at a time. A write the vault refuses as
 * stale reloads the sheet, takes its revision and sends once more against it.
 */
let characterWrites = 0;

function postSheetWrite(id: string, send: (revision: number) => Promise<{ revision: number } | void>): Promise<void> {
  const take = (answered: { revision: number } | void) => {
    if (characterStoreId === id && answered) characterRevision = answered.revision;
  };
  const retry = async (error: unknown) => {
    if (!(error instanceof api.ApiError && error.status === 409)) throw error;
    const held = await api.getCharacter(id);
    if (!held || characterStoreId !== id) throw error;
    characterRevision = held.revision;
    take(await send(characterRevision));
  };
  const run = () => send(characterRevision).then(take, retry);
  const queued = (characterWrites === 0 ? run() : characterQueue.then(run, run))
    .then(() => {
      if (characterStoreId === id) characterWriteError.set('');
    })
    .finally(() => (characterWrites -= 1));
  characterWrites += 1;
  characterQueue = queued.catch(() => undefined);
  return queued.catch(error => {
    console.error('Character did not save:', error);
    if (characterStoreId === id) characterWriteError.set('That change did not reach the vault. The next change tries again.');
  });
}

function putCharacter() {
  clearTimeout(characterWriteTimer);
  characterWriteTimer = undefined;

  const id = characterStoreId;
  if (!characterStoreInstance || !id || !characterWritten || characterReadOnly) return;

  const written = JSON.stringify(getCharacterState(characterStoreInstance));
  if (written === characterWritten) return;

  const store = characterStoreInstance;
  void postSheetWrite(id, revision => {
    const character = getCharacterState(store);
    return api.putCharacter(id, character, revision);
  }).then(() => {
    if (characterStoreId === id) characterWritten = written;
  });
}

/**
 * Sends one write of the carried items or the coin through its own route, and counts the items and coin on screen as
 * written, so the change never rides on a whole sheet. A change made any other way, an undo say, still goes whole.
 */
function postInventoryWrite(send: (id: string, revision: number) => Promise<{ revision: number } | void>) {
  const id = characterStoreId;
  const store = characterStoreInstance;
  if (!id || id === 'local' || characterReadOnly || !store) return;
  if (characterWritten) {
    const written = JSON.parse(characterWritten);
    characterWritten = JSON.stringify({ ...written, inventory: getWrittenInventory(written.inventory ?? [], get(store.inventory)), currency: get(store.currency) });
  }
  void postSheetWrite(id, revision => send(id, revision));
}

const STATISTICS = ['created_at', 'updated_at', 'last_used_at', 'use_count', 'click_count', 'roll_count', 'damage_total', 'healing_total'] as const;

const SHEET_FIELDS = ['slot', ...STATISTICS] as const;

/** A feature, a spell or a carried item, by the part of the sheet that holds it. */
export type CountedEntry = { part: 'feats' | 'spells' | 'inventory', id: string };

type Counted = Statistics & { id: string };

function getUncounted(entry: Counted): string {
  const rest: Record<string, unknown> = { ...entry };
  for (const key of STATISTICS) delete rest[key];
  return JSON.stringify(rest);
}

/** The entries with `created_at` set on each one new to them and `updated_at` on each one whose fields, its statistics aside, changed. */
export function getStampedEntries<T extends Counted>(before: T[], after: T[], now: string): T[] {
  return after.map(entry => {
    const held = before.find(one => one.id === entry.id);
    if (!held) return entry.created_at ? entry : { ...entry, created_at: now };
    return getUncounted(held) === getUncounted(entry) ? entry : { ...entry, updated_at: now };
  });
}

/** An entry with what happened to it counted: a use stamps `last_used_at`, and each count adds to its own total. */
export function getCountedEntry<T extends Statistics>(entry: T, count: { use?: number, click?: number, roll?: number, damage?: number, healing?: number }, now: string): T {
  const add = (held: number | undefined, more: number | undefined) => (held ?? 0) + (more ?? 0);
  return {
    ...entry,
    ...(count.use ? { use_count: add(entry.use_count, count.use), last_used_at: now } : {}),
    ...(count.click ? { click_count: add(entry.click_count, count.click) } : {}),
    ...(count.roll ? { roll_count: add(entry.roll_count, count.roll) } : {}),
    ...(count.damage ? { damage_total: add(entry.damage_total, count.damage) } : {}),
    ...(count.healing ? { healing_total: add(entry.healing_total, count.healing) } : {})
  };
}

/** The quiet line under an entry: when it was last used, or that it is not used yet; the count sits in its detail. */
export function getUseLine(entry: Statistics, now: Date = new Date()): string {
  if (!entry.last_used_at) return 'Not used yet';
  return `Last used ${getWhenText(entry.last_used_at, now)}`;
}

/** The tooltip of a use line: when it was last used in full, and how many times. */
export function getUseTitle(entry: Statistics): string {
  const count = entry.use_count ?? 0;
  const times = `Used ${count} ${count === 1 ? 'time' : 'times'}`;
  return entry.last_used_at ? `Last used ${getDateTimeText(entry.last_used_at)}. ${times}.` : `Not used yet. ${times}.`;
}

/** The statistics of an entry as the lines of its detail, each one it holds; a line that is a moment carries it as `at`. */
export function getStatisticLines(entry: Statistics, now: Date = new Date()): { label: string, value: string, at?: string }[] {
  const stamp = (at: string | undefined) => (at ? getWhenText(at, now) : '');
  return [
    { label: 'Added', value: stamp(entry.created_at), at: entry.created_at },
    { label: 'Changed', value: stamp(entry.updated_at), at: entry.updated_at },
    { label: 'Last used', value: stamp(entry.last_used_at), at: entry.last_used_at },
    { label: 'Uses', value: entry.use_count ? String(entry.use_count) : '' },
    { label: 'Presses', value: entry.click_count ? String(entry.click_count) : '' },
    { label: 'Rolls', value: entry.roll_count ? String(entry.roll_count) : '' },
    { label: 'Damage dealt', value: entry.damage_total ? String(entry.damage_total) : '' },
    { label: 'Healing given', value: entry.healing_total ? String(entry.healing_total) : '' }
  ].filter(line => line.value);
}

/** The quiet line under a prepared spell: when it was prepared, or nothing when it carries no date. */
export function getPreparedLine(spell: Pick<CharacterSpell, 'prepared_at'>, now: Date = new Date()): string {
  return spell.prepared_at ? `Prepared ${getWhenText(spell.prepared_at, now)}` : '';
}

/** Counts what happened to an entry on the sheet on screen, outside the change log, so it goes out with the next sheet write. */
export function putStatistics(entry: CountedEntry, count: Parameters<typeof getCountedEntry>[1]) {
  const now = new Date().toISOString();
  const store = getCharacterStore();
  const list = store[entry.part] as unknown as Writable<Counted[]>;
  list.update(entries => entries.map(one => one.id === entry.id ? getCountedEntry(one, count, now) : one));
}

/** Counts a press of any control inside the node as a press of the entry it belongs to, when it belongs to one. */
export function counted(node: HTMLElement, entry: CountedEntry | undefined) {
  let held = entry;
  const count = (event: MouseEvent) => {
    const target = event.target as Element | null;
    if (held && target?.closest('button, input, select, a, [role="button"]')) putStatistics(held, { click: 1 });
  };
  node.addEventListener('click', count);
  return {
    update(next: CountedEntry | undefined) {
      held = next;
    },
    destroy() {
      node.removeEventListener('click', count);
    }
  };
}

/** A carried item without what no item route sets and only the sheet write carries. */
export function getRouteItem<T extends Partial<InventoryItem>>(item: T): T {
  const rest = { ...item };
  for (const key of SHEET_FIELDS) delete rest[key];
  return rest;
}

/**
 * The carried items as the item routes leave them written: each as it is on screen, with what only the sheet write
 * carries kept as it was last written, so a change to it still goes out with the next sheet write. An item new to the
 * sheet went out whole.
 */
export function getWrittenInventory(written: InventoryItem[], current: InventoryItem[]): InventoryItem[] {
  return current.map(item => {
    const held = written.find(one => one.id === item.id);
    if (!held) return item;
    const next: Record<string, unknown> = { ...item };
    for (const key of SHEET_FIELDS) {
      if (key in held) next[key] = held[key];
      else delete next[key];
    }
    return next as unknown as InventoryItem;
  });
}

// Helper function to apply state changes to character (for undo/redo)
export function applyStateToCharacter(partialState: Partial<Character>, fromDocument = false) {
  const store = characterStoreInstance ?? getCharacterStore();

  Object.entries(partialState).forEach(([key, value]) => {
    const propertyKey = key as keyof Character;
    if (store[propertyKey] && value !== undefined) {
      (store[propertyKey] as any).set(propertyKey === 'info' ? { ...getEmptyCharacterInfo(), ...(value as object) } : value);
    }
  });

  if (!fromDocument) return;

  clearTimeout(characterWriteTimer);
  characterWriteTimer = undefined;
  characterWritten = JSON.stringify(getCharacterState(store));
  characterWriteError.set('');
}

/**
 * Moves an item or coin between the party inventory and the sheet on screen, after every write the sheet still owes,
 * then opens the sheet again as the vault holds it, since the move wrote it there.
 */
export function postStashMove(campaignId: string, take: boolean, move: Omit<api.StashMove, 'character_id' | 'character_revision'>, revision: number): Promise<api.PartyStash> {
  const id = characterStoreId;
  if (!id || id === 'local' || characterReadOnly) return Promise.reject(new Error('Only the owner of this sheet moves things in and out of it.'));
  putCharacter();
  characterWrites += 1;
  const moved = characterQueue.then(async () => {
    const send = take ? api.postStashTake : api.postStashGive;
    const stash = await send(campaignId, { ...move, character_id: id, character_revision: characterRevision }, revision);
    const held = await api.getCharacter(id);
    if (held?.character && characterStoreId === id) putLoadedCharacter(held.character, held.revision);
    return stash;
  }).finally(() => (characterWrites -= 1));
  characterQueue = moved.catch(() => undefined);
  return moved;
}

/** Opens a sheet as the vault holds it: its fields on screen and the revision every write sends back. */
export function putLoadedCharacter(character: Character, revision: number) {
  characterRevision = revision;
  applyStateToCharacter(character, true);
}

// Inject the state application function into global scope for changelog
(globalThis as any).__applyCharacterState = applyStateToCharacter;

export function getCharacterStore(id: string = characterStoreId ?? 'local', character: Character = getEmptyCharacter()): CharacterStore {
  if (characterStoreInstance && characterStoreId === id) {
    return characterStoreInstance;
  }

  if (characterStoreInstance) {
    if (characterWriteTimer) putCharacter();
    characterStoreInstance.unsubscribe();
    characterStoreInstance = null;
    characterWritten = '';
    characterReadOnly = false;
    characterWriteError.set('');
  }

  const prefix = `ch_${id}_`

  const {unsubscribe, ...rest} = Object.keys(character).reduce((prev: any, curr) => {
    let extProp: any = localStorage.getItem(prefix + curr)
    if (extProp) {
      try {
        extProp = JSON.parse(extProp) as Character[keyof Character]
      } catch (e) {
        console.warn('Failed to parse localStorage for', curr, '- using default');
        extProp = null;
      }
    }

    const prop = extProp || character[curr as keyof Character] as Character[keyof Character]
    const propStore = writable(prop)

    const unsubscribe = propStore.subscribe(state => {
      localStorage.setItem(prefix + curr, JSON.stringify(state))

      if (id === 'local' || characterReadOnly) return

      clearTimeout(characterWriteTimer)
      characterWriteTimer = setTimeout(putCharacter, characterWriteDelay)
    })

    return {
      ...prev,
      [curr]: propStore,
      unsubscribe: [...prev.unsubscribe, unsubscribe]
    }
  }, {unsubscribe: []}) as CharacterContext & { unsubscribe: Unsubscriber[] }

  const store = {
    ...rest,
    unsubscribe: () => unsubscribe.forEach(unsub => unsub())
  };
  
  characterStoreInstance = store;
  characterStoreId = id;
  return store;
}

export async function decryptMediaUrl(url: string): Promise<{ type: 'video' | 'image' | 'unknown', url: string }> {
  const youtubePatterns = [
    /(?:youtube\.com\/(?:[^\/]+\/.+\/|(?:v|e(?:mbed)?)\/|.*[?&]v=)|youtu\.be\/)([^"&?\/\s]{11})/,
    /youtube.com\/shorts\/([^"&?\/\s]{11})/
  ];

  for (const pattern of youtubePatterns) {
    if (!pattern.test(url)) continue

    // Extract video ID from various YouTube URL formats
    const videoIdRegex = /(?:youtube\.com\/(?:[^\/]+\/.+\/|(?:v|e(?:mbed)?)\/|.*[?&]v=)|youtu\.be\/)([^"&?\/\s]{11})/;
    const match = url.match(videoIdRegex);

    if (!match) continue;

    const videoId = match[1];
    const params = 'autoplay=1&mute=1&loop=1&playlist=' + videoId + '&controls=0&showinfo=0&rel=0';
    return {
      type: 'video',
      url: `https://www.youtube-nocookie.com/embed/${videoId}?${params}`
    };
  }

  const extension = url?.split('.')?.pop()?.toLowerCase();

  const imageExtensions = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg'];
  const videoExtensions = ['mp4', 'webm', 'ogg', 'mov'];

  if (extension) {
    if (imageExtensions.includes(extension)) return {type: 'image', url};
    if (videoExtensions.includes(extension)) return {type: 'video', url};
  }

  try {
    const response = await fetch(url, {method: 'HEAD'});
    const contentType = response.headers.get('content-type');

    if (contentType?.startsWith('image/')) return {type: 'image', url};
    if (contentType?.startsWith('video/')) return {type: 'video', url};

    return {type: 'unknown', url};
  } catch (error) {
    console.error('Error checking content-type:', error);
    return {type: 'unknown', url};
  }
}
export function getEmptyCharacterInfo(): CharacterInfo {
  return {
    name: '',
    description: '',
    gender: '',
    imageUrl: '',
    infoUrl: '',
    level: 1,
    inspiration: false,
    hp: { current: 0, max: 0, temporary: 0 },
    ac: 10,
    initiative: 0,
    speed: '30 ft',
    proficiencyBonus: 2,
    weight: 0,
    carry_capacity: 0,
    race: { name: 'Unknown', type: 'Unknown' },
    class: { name: 'Unknown', hitDice: { amount: 1, die: 8 } },
    conditions: [],
    defences: [],
    state: { type: 'normal' }
  }
}

export function getAbilities(scores: Record<string, number>): CharacterAbility[] {
  return Object.entries(scores).map(([id, score]) => ({
    id,
    title: id.charAt(0).toUpperCase() + id.slice(1),
    score,
    modifier: Math.floor((score - 10) / 2)
  }))
}

type InventoryItem = Character['inventory'][number]

const restedDeathSaves = { successes: 0, failures: 0 }

function isRegainedAt(regain: string | undefined, rest: 'short' | 'long'): boolean {
  const text = (regain ?? '').toLowerCase()
  return rest === 'long' ? text.includes('short') || text.includes('long') : text.includes('short')
}

export async function getResolvedRules(): Promise<ResolvedCharacter> {
  const character = getCharacterState(getCharacterStore())
  const system = await getSystemStack(character.systems, character.overlay ?? undefined)
  return getResolvedCharacter(system, getSheet(character, system))
}

/** Whether damage takes the character to zero hit points, temporary ones spent first. */
export function isDownedBy(hp: Pick<CharacterInfo['hp'], 'current' | 'temporary'>, amount: number): boolean {
  return hp.current - Math.max(0, amount - (hp.temporary || 0)) <= 0
}

/** What is held after a long rest: concentration and forms end, what lasts on its own stays. */
export function getHeldAfterLongRest(held: CharacterHeld[]): CharacterHeld[] {
  return held.filter((one) => one.kind !== 'concentration' && one.kind !== 'form')
}

/** What is held after damage: at zero hit points concentration ends, otherwise it waits on a save against the most damage taken. */
export function getHeldAfterDamage(held: CharacterHeld[], amount: number, downed: boolean): CharacterHeld[] {
  if (downed) return held.filter((one) => one.kind !== 'concentration')
  return held.map((one) => one.kind === 'concentration' ? { ...one, damage: Math.max(one.damage ?? 0, amount) } : one)
}

export function putDamage(amount: number) {
  if (!(amount > 0)) return
  putRollTally({ taken: amount })

  const before = get(getCharacterStore().info)
  const dropped = isDownedBy(before.hp, amount) ? getHeld(before, Date.now()).find((one) => one.kind === 'concentration') : undefined

  updateCharacterWithChangeLog(
    'info',
    info => {
      const temporary = info.hp.temporary || 0
      const absorbed = Math.min(temporary, amount)
      return {
        ...info,
        hp: {
          ...info.hp,
          temporary: temporary - absorbed,
          current: Math.max(0, info.hp.current - (amount - absorbed))
        },
        held: info.held && getHeldAfterDamage(info.held, amount, isDownedBy(info.hp, amount))
      }
    },
    ChangeActions.HP_CHANGE,
    dropped ? `Took ${amount} damage and fell to 0 HP, ending concentration on ${dropped.title}` : `Took ${amount} damage`,
    { value: amount }
  )
}

export function putHealing(amount?: number) {
  if (amount !== undefined && !(amount > 0)) return

  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      hp: {
        ...info.hp,
        current: Math.min(info.hp.max, info.hp.current + (amount ?? info.hp.max)),
        deathSaves: restedDeathSaves
      }
    }),
    ChangeActions.HP_CHANGE,
    amount === undefined ? 'Fully restored health' : `Healed ${amount} HP`,
    { value: amount }
  )
}

export function putTemporaryHitPoints(amount: number) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, hp: { ...info.hp, temporary: Math.max(info.hp.temporary || 0, amount || 0) } }),
    ChangeActions.HP_CHANGE,
    `Gained ${amount} temporary HP, the higher kept`,
    { value: amount }
  )
}

export function putDeathSave(roll: number, scope: Record<string, number>) {
  const critical = scope['derived.deathSaveCritical']
  const fumble = scope['derived.deathSaveFumble']
  const target = scope['derived.deathSaveTarget']
  const successes = scope['derived.deathSaveSuccesses']
  const failures = scope['derived.deathSaveFailures']

  updateCharacterWithChangeLog(
    'info',
    info => {
      if (roll >= critical) {
        return {
          ...info,
          hp: {
            ...info.hp,
            current: Math.max(info.hp.current, scope['derived.deathSaveCriticalHitPoints']),
            deathSaves: restedDeathSaves
          }
        }
      }

      const saves = info.hp.deathSaves ?? restedDeathSaves
      const failed = roll <= fumble ? scope['derived.deathSaveFumbleFailures'] : roll >= target ? 0 : 1

      return {
        ...info,
        hp: {
          ...info.hp,
          deathSaves: {
            successes: Math.min(successes, saves.successes + (failed ? 0 : 1)),
            failures: Math.min(failures, saves.failures + failed)
          }
        }
      }
    },
    ChangeActions.DEATH_SAVE,
    `Rolled ${roll} on a death save`,
    { value: roll }
  )
}

/** Sets the death saves by hand, each count kept between zero and the most the system allows. */
export function putDeathSaves(successes: number, failures: number, scope: Record<string, number>) {
  const saves = {
    successes: Math.max(0, Math.min(scope['derived.deathSaveSuccesses'] ?? 3, successes)),
    failures: Math.max(0, Math.min(scope['derived.deathSaveFailures'] ?? 3, failures))
  }
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, hp: { ...info.hp, deathSaves: saves } }),
    ChangeActions.DEATH_SAVE,
    `Set death saves to ${saves.successes} saved and ${saves.failures} failed`
  )
}

export async function rollDeathSave(scope: Record<string, number>) {
  const res = await rollD20()
  writeRollLog('save', `Rolled death save ${res.formula}`, res.formula, res.sum, res.sum, res.rolls.join(','))
  putDeathSave(res.sum, scope)
}

export function putSlots(expended: number, level?: number) {
  if (level !== undefined) {
    const spells = get(getCharacterStore().info).spells
    const set = Math.max(0, Math.min(spells?.slots?.[level] ?? 0, expended))
    const more = set - (spells?.expended?.[level] ?? 0)
    if (more > 0) putRollTally({ spells: more })
  }
  updateCharacterWithChangeLog(
    'info',
    info => {
      if (level === undefined) {
        if (!info.slots) return info
        return { ...info, slots: { ...info.slots, expended: Math.max(0, Math.min(info.slots.amount, expended)) } }
      }

      if (!info.spells) return info
      const max = info.spells.slots?.[level] ?? 0
      const set = Math.max(0, Math.min(max, expended))
      const more = set - (info.spells.expended?.[level] ?? 0)
      return {
        ...info,
        spells: {
          ...info.spells,
          expended: { ...info.spells.expended, [level]: set },
          ...(more > 0 ? { slots_spent: { ...info.spells.slots_spent, [level]: (info.spells.slots_spent?.[level] ?? 0) + more } } : {})
        }
      }
    },
    ChangeActions.SPELL_SLOT_CHANGE,
    level === undefined ? `Set ${expended} slots spent` : `Set ${expended} level ${level} slots spent`,
    { level, value: expended }
  )
}

export function putSpellcasting(spells: SpellsInfo) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, spells }),
    ChangeActions.SPELL_SLOT_CHANGE,
    'Changed spellcasting'
  )
}

/** A spell as it is stored: one that is prepared carries when it was prepared, kept while it stays prepared, and one that is not carries none. */
export function getPreparedSpell(spell: CharacterSpell, before?: CharacterSpell, now = new Date().toISOString()): CharacterSpell {
  const prepared = spell.prepared || Boolean(spell.alwaysPrepared)
  const { prepared_at: _held, ...rest } = spell
  if (!prepared) return { ...rest, prepared }
  const kept = before?.prepared || before?.alwaysPrepared ? before.prepared_at ?? spell.prepared_at : undefined
  return { ...rest, prepared, prepared_at: kept ?? now }
}

export function postSpell(spell: CharacterSpell) {
  updateCharacterWithChangeLog(
    'spells',
    spells => [...(spells ?? []), getPreparedSpell(spell)],
    ChangeActions.SPELL_ADD,
    `Added spell: ${spell.title}`
  )
}

export function putSpell(spell: CharacterSpell) {
  updateCharacterWithChangeLog(
    'spells',
    spells => (spells ?? []).map(entry => entry.id === spell.id ? getPreparedSpell(spell, entry) : entry),
    ChangeActions.SPELL_CHANGE,
    `Changed spell: ${spell.title}`
  )
}

export function deleteSpell(id: string) {
  updateCharacterWithChangeLog(
    'spells',
    spells => (spells ?? []).filter(entry => entry.id !== id),
    ChangeActions.SPELL_REMOVE,
    'Removed a spell'
  )
}

export type CastingLine = {
  id: string
  title: string
  ability: string
  saveDc: number
  attack: number
  note?: string
}

/** The save DC and the attack of each class the character casts through, by the system's spellcasting rule. */
export function getCastingLines(spells: SpellsInfo | undefined, resolved: ResolvedCharacter): CastingLine[] {
  const rule = resolved.system.spellcasting
  if (!rule) return []
  const own = spells?.modifier ? resolved.scope[`mod.${getAttributeId(spells.modifier)}`] ?? 0 : 0
  const worn = (resolved.scope['bonus.spellcasting'] ?? 0) - own

  return (spells?.classes ?? []).map((one) => {
    const scope = {
      ...resolved.scope,
      'casting.mod': resolved.scope[`mod.${getAttributeId(one.ability)}`] ?? 0,
      'casting.bonus': (one.bonus ?? 0) + worn
    }
    return {
      id: one.id,
      title: one.title,
      ability: getAttributeId(one.ability),
      saveDc: getExpressionValue(rule.saveDc, scope),
      attack: getExpressionValue(rule.attack, scope),
      ...(one.note ? { note: one.note } : {})
    }
  })
}

export type PreparedCount = {
  id: string
  title: string
  level?: number
  prepared: number
  prepares?: number
  cantrips: number
  cantripsMax?: number
}

/** How many spells each casting class keeps prepared and how many cantrips it knows, against its limits; always prepared spells count against nothing. */
export function getPreparedCounts(spells: CharacterSpell[], classes: SpellcastingClass[]): PreparedCount[] {
  return classes.map((one) => {
    const own = spells.filter((spell) => spell.class === one.id && !spell.alwaysPrepared)
    return {
      id: one.id,
      title: one.title,
      ...(one.level ? { level: one.level } : {}),
      prepared: own.filter((spell) => spell.level > 0 && spell.prepared).length,
      ...(one.prepares !== undefined ? { prepares: one.prepares } : {}),
      cantrips: own.filter((spell) => spell.level === 0).length,
      ...(one.cantrips !== undefined ? { cantripsMax: one.cantrips } : {})
    }
  })
}

/** Whether a class has room for one more spell of the level: a cantrip against its cantrips, any other against what it prepares; a class without a limit always has room. */
export function hasPreparedRoom(count: PreparedCount, level: number): boolean {
  const limit = level === 0 ? count.cantripsMax : count.prepares
  return limit === undefined || (level === 0 ? count.cantrips : count.prepared) < limit
}

/** The class a spell is prepared through: the first casting class named in its class list with room for it. Undefined when none of the character's classes names it, null when every one that does is full. */
export function getPreparingClass(counts: PreparedCount[], names: string[], level: number): string | null | undefined {
  const words = names.map((one) => one.trim().toLowerCase())
  const named = counts.filter((one) => words.includes(one.title.trim().toLowerCase()))
  if (!named.length) return undefined
  return named.find((one) => hasPreparedRoom(one, level))?.id ?? null
}

/** The save DC and the attack a spell is cast with: its class's, or the one the system derives when it names none. */
export function getSpellCasting(spell: Pick<CharacterSpell, 'class'>, lines: CastingLine[], scope: Record<string, number>): { saveDc: number, attack: number } {
  const line = lines.find((one) => one.id === spell.class)
  if (line) return { saveDc: line.saveDc, attack: line.attack }
  return { saveDc: scope['derived.spellSaveDc'] ?? 0, attack: scope['derived.spellAttack'] ?? 0 }
}

/** A spell's dice cast with a slot: its own, with the higher level dice added once for each level the slot is above the spell. */
export function getCastDice(dice: Damage[] | undefined, higher: Damage[] | undefined, level: number, slot: number): Damage[] {
  const above = Math.max(0, slot - level)
  const cast = (dice ?? []).map((one) => ({ ...one }))
  if (!above || !cast.length) return cast

  for (const more of higher ?? []) {
    const same = cast.find((one) => one.dice === more.dice && (!more.type || one.type === more.type))
    if (same) same.amount += more.amount * above
    else cast.push({ ...more, amount: more.amount * above, bonus: 0 })
  }
  return cast
}

/** What the character holds running now: what has no end of its own, and what ends after `now`. */
export function getHeld(info: Pick<CharacterInfo, 'held'>, now: number): CharacterHeld[] {
  return (info.held ?? []).filter((one) => one.until === undefined || one.until > now)
}

/** What is held once a spell is cast: a concentration spell ends the one held before it, and a lasting spell starts again. */
export function getHeldAfterCast(held: CharacterHeld[], spell: CharacterSpell): CharacterHeld[] {
  if (spell.concentration) return [...held.filter((one) => one.kind !== 'concentration'), { id: spell.id, title: spell.title, kind: 'concentration' }]
  if (spell.lasts) return [...held.filter((one) => one.id !== spell.id), { id: spell.id, title: spell.title, kind: 'spell' }]
  return held
}

/** Whether an action can be taken: what it requires, a spell or a form, is held. */
export function isActionReady(action: Pick<CharacterAction, 'requires'>, held: CharacterHeld[]): boolean {
  return !action.requires || held.some((one) => one.id === action.requires)
}

/** The DC of a concentration save against the damage taken, by the system's concentration rule. */
export function getConcentrationDc(system: RuleSystem, damage: number): number {
  return system.concentration ? getExpressionValue(system.concentration.dc, { damage }) : 0
}

/** The least a d20 counts as on a roll, from the forms held: `check.<attribute>` or `concentration`. Zero when nothing lifts it. */
export function getLeast(system: RuleSystem, held: CharacterHeld[], roll: string, scope: Record<string, number>): number {
  return (system.forms ?? [])
    .filter((form) => form.least?.rolls.includes(roll) && held.some((one) => one.kind === 'form' && one.id === form.id))
    .reduce((least, form) => Math.max(least, getExpressionValue(form.least!.value, scope)), 0)
}

function getLeastNote(roll: number, least: number): string {
  return roll < least ? `, ${roll} counts as ${least}` : ''
}

/** How many uses are left: an option's own, the pool's the feature spends, or the feature's. */
export function getFeatLeft(feats: Feat[], feat: Feat, option?: FeatOption): number {
  if (option && option.max !== undefined) return Math.max(0, option.max - (option.spent ?? 0))
  const pool = feat.uses?.pool ? feats.find((one) => one.id === feat.uses?.pool) : undefined
  const uses = pool?.uses ?? feat.uses
  return uses ? Math.max(0, uses.max - uses.spent) : 0
}

/** The features with one use spent, or null when none is left. An option with uses of its own spends those; a feature with a pool spends the pool's. */
export function getSpentFeats(feats: Feat[], id: string, optionId?: string): Feat[] | null {
  const feat = feats.find((one) => one.id === id)
  if (!feat?.uses) return null
  const option = feat.uses.options?.find((one) => one.id === optionId)
  if (getFeatLeft(feats, feat, option) <= 0) return null

  if (option && option.max !== undefined) {
    return feats.map((one) => one.id !== id ? one : {
      ...one,
      uses: { ...feat.uses!, options: feat.uses!.options!.map((entry) => entry.id === option.id ? { ...entry, spent: (entry.spent ?? 0) + 1 } : entry) }
    })
  }

  const spends = feat.uses.pool ?? id
  return feats.map((one) => one.id === spends && one.uses ? { ...one, uses: { ...one.uses, spent: one.uses.spent + 1 } } : one)
}

/** The features with what a rest brings back regained, by the rests each of the system's recharges answers to. */
export function getRestedFeats(feats: Feat[], rest: Rest, recharges: RechargeSpec[]): Feat[] {
  const regained = new Set(getRestRecharges(recharges, rest))
  return feats.map((feat) => {
    if (!feat.uses || !regained.has(feat.uses.recharge)) return feat
    return {
      ...feat,
      uses: {
        ...feat.uses,
        spent: 0,
        ...(feat.uses.options ? { options: feat.uses.options.map((one) => one.max === undefined ? one : { ...one, spent: 0 }) } : {})
      }
    }
  })
}

/** The reading an omen gives on a roll of its die. */
export function getOmenReading(omen: OmenSpec, roll: number): OmenReading | undefined {
  return omen.readings.find(({ when }) => when === 'odd' ? roll % 2 === 1 : when === 'even' ? roll % 2 === 0 : roll >= when[0] && roll <= when[1])
}

/** The omens a rest rolls for a character: those of the system that answer to the rest and name a feature on the sheet. */
export function getRestOmens(system: RuleSystem, rest: Rest, feats: Feat[]): OmenSpec[] {
  return (system.omens ?? []).filter((omen) => omen.rest === rest && feats.some((feat) => feat.id === omen.feat))
}

/** What is held once omens are read: each reading replaces the one its omen gave before. */
export function getHeldAfterOmens(held: CharacterHeld[], read: { omen: OmenSpec; reading: OmenReading }[]): CharacterHeld[] {
  const ids = read.map(({ omen }) => omen.id)
  return [
    ...held.filter((one) => !ids.includes(one.id)),
    ...read.map(({ omen, reading }): CharacterHeld => ({ id: omen.id, title: `${omen.title}: ${reading.title}`, kind: 'omen', tone: reading.tone, note: reading.text }))
  ]
}

/** Rolls the omens a rest brings into the roll log and holds their readings. */
export async function postOmens(system: RuleSystem, rest: Rest) {
  const store = getCharacterStore()
  const read: { omen: OmenSpec; reading: OmenReading }[] = []
  for (const omen of getRestOmens(system, rest, get(store.feats) ?? [])) {
    const res = await rollDie(omen.die, 1)
    const reading = getOmenReading(omen, res.sum)
    if (!reading) continue
    writeRollLog('omen', `${omen.title}: ${reading.title}. ${reading.text}`, `1d${omen.die}`, res.sum, res.sum, res.rolls.join(','))
    read.push({ omen, reading })
  }
  if (read.length) putHeld(getHeldAfterOmens(get(store.info).held ?? [], read))
}

export function putHeld(held: CharacterHeld[]) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, held }),
    ChangeActions.SPELL_CHANGE,
    'Changed what is held'
  )
}

export function deleteHeld(id: string) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, held: (info.held ?? []).filter((one) => one.id !== id) }),
    ChangeActions.SPELL_CHANGE,
    'Dropped a held spell or form'
  )
}

/** Spends one use of a feature, or of one of its options, and puts the character in the form the option names. Answers false when none is left. */
export function postFeatureUse(id: string, optionId?: string, system?: RuleSystem | null): boolean {
  const store = getCharacterStore()
  const feats = get(store.feats)
  const next = getSpentFeats(feats, id, optionId)
  if (!next) return false

  const feat = feats.find((one) => one.id === id)
  const option = feat?.uses?.options?.find((one) => one.id === optionId)
  const usedAt = new Date().toISOString()
  updateCharacterWithChangeLog(
    'feats',
    () => next.map((one) => one.id === id ? getCountedEntry(one, { use: 1 }, usedAt) : one),
    ChangeActions.SPELL_SLOT_CHANGE,
    `Used ${feat?.title ?? 'a feature'}${option ? `: ${option.title}` : ''}`
  )

  const form = option?.form ? system?.forms?.find((one) => one.id === option.form) : undefined
  if (form) {
    const now = Date.now()
    putHeld([
      ...getHeld(get(store.info), now).filter((one) => one.kind !== 'form'),
      { id: form.id, title: form.title, kind: 'form', until: now + form.minutes * 60000 }
    ])
  }

  const title = `${feat?.title ?? 'A feature'}${option ? `: ${option.title}` : ''}`
  const save = option ? option.save : feat?.uses?.save
  if (save && system) {
    const scope = getResolvedCharacter(system, getSheet(getCharacterState(store), system)).scope
    postSaveCall(title, scope['derived.spellSaveDc'] ?? 0, system.attributes.find((one) => one.id === save)?.short ?? save.toUpperCase())
  }
  const roll = option ? option.roll : feat?.uses?.roll
  if (roll) {
    const omen = system?.omens?.find((one) => one.feat === id)
    const reading = omen ? getHeld(get(store.info), Date.now()).find((one) => one.kind === 'omen' && one.id === omen.id) : undefined
    void rollFormula('roll', reading ? `${title}, ${reading.title}` : title, roll, { part: 'feats', id })
  }
  return true
}

/** Sets how many uses of a feature, or of one of its options, are spent; spending more counts as a use of the feature. */
export function putFeatureSpent(id: string, spent: number, optionId?: string) {
  const feat = get(getCharacterStore().feats).find((one) => one.id === id)
  const option = feat?.uses?.options?.find((one) => one.id === optionId)
  const held = optionId === undefined ? feat?.uses?.spent ?? 0 : option?.spent ?? 0
  const top = optionId === undefined ? feat?.uses?.max ?? 0 : option?.max ?? 0
  const more = Math.max(0, Math.min(top, spent)) - held
  if (feat?.uses && more > 0) putRollTally({ features: more })
  const usedAt = new Date().toISOString()
  updateCharacterWithChangeLog(
    'feats',
    feats => feats.map((feat) => {
      if (feat.id !== id || !feat.uses) return feat
      const option = feat.uses.options?.find((one) => one.id === optionId)
      const held = optionId === undefined ? feat.uses.spent : option?.spent ?? 0
      const set = Math.max(0, Math.min(optionId === undefined ? feat.uses.max : option?.max ?? 0, spent))
      const counted = set > held ? getCountedEntry(feat, { use: set - held }, usedAt) : feat
      if (optionId === undefined) return { ...counted, uses: { ...feat.uses, spent: set } }
      return {
        ...counted,
        uses: {
          ...feat.uses,
          options: (feat.uses.options ?? []).map((one) => one.id === optionId ? { ...one, spent: set } : one)
        }
      }
    }),
    ChangeActions.SPELL_SLOT_CHANGE,
    `Set ${spent} uses spent`
  )
}

/** Sets the book a feature is printed in; an empty one clears it. */
export function putFeatureBook(id: string, book: string) {
  const named = book.trim()
  updateCharacterWithChangeLog(
    'feats',
    feats => feats.map((feat) => {
      if (feat.id !== id) return feat
      const { book: _held, ...rest } = feat
      return named ? { ...rest, book: named } : rest
    }),
    ChangeActions.BACKGROUND_CHANGE,
    named ? `Set the book of a feature to ${named}` : 'Clear the book of a feature'
  )
}

/** Marks an action taken this turn, or not. */
export function putActionUsed(name: string, used: boolean) {
  updateCharacterWithChangeLog(
    'info',
    info => {
      const rest = (info.used ?? []).filter((one) => one !== name)
      return { ...info, used: used ? [...rest, name] : rest }
    },
    ChangeActions.SPELL_CHANGE,
    `${used ? 'Took' : 'Took back'} ${name}`
  )
}

/** Starts a new turn: no action is taken yet. */
export function postTurn() {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, used: [] }),
    ChangeActions.SPELL_CHANGE,
    'New turn'
  )
}

export function putNotes(notes: string) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, notes }),
    ChangeActions.SPELL_CHANGE,
    'Changed the notes'
  )
}

export function postPictures(urls: string[]) {
  updateCharacterWithChangeLog(
    'info',
    info => {
      const kept = info.pictures ?? []
      const fresh = urls.filter((url, at) => url && urls.indexOf(url) === at && !kept.some((one) => one.url === url))
      return { ...info, pictures: [...kept, ...fresh.map((url) => ({ url }))] }
    },
    ChangeActions.BACKGROUND_CHANGE,
    urls.length === 1 ? 'Added a picture' : `Added ${urls.length} pictures`
  )
}

export function putPicture(picture: CharacterPicture) {
  updateCharacterWithChangeLog(
    'info',
    info => {
      const kept = info.pictures ?? []
      const pictures = kept.some((one) => one.url === picture.url)
        ? kept.map((one) => (one.url === picture.url ? picture : one))
        : [...kept, picture]
      return { ...info, pictures }
    },
    ChangeActions.BACKGROUND_CHANGE,
    `Changed the picture ${picture.title || ''}`.trim()
  )
}

export function deletePicture(url: string) {
  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      imageUrl: info.imageUrl === url ? '' : info.imageUrl,
      pictures: (info.pictures ?? []).filter((one) => one.url !== url)
    }),
    ChangeActions.BACKGROUND_CHANGE,
    'Removed a picture'
  )
}

async function rollFormula(type: string, name: string, formula: string, entry?: CountedEntry): Promise<number> {
  const parsed = getFormula(formula)
  if (!parsed) return 0
  const dice = parsed.terms.filter((term): term is Extract<FormulaTerm, { die: number }> => 'die' in term)
  const rolled = await rollDice(dice.map((term) => ({ die: term.die, amount: term.amount })))
  const { roll, total } = getFormulaTotal(parsed.terms, rolled)
  writeRollLog(type, `Rolled ${name} ${parsed.text}`, parsed.text, roll, total, rolled.flat().join(','), entry)
  return total
}

function getDamageFormula(one: Damage): string {
  return `${one.amount}d${one.dice}${one.bonus ? `${one.bonus > 0 ? '+' : ''}${one.bonus}` : ''}`
}

/** Rolls the save that keeps a concentration spell after damage. A failure drops it; either way the save no longer waits. */
export async function rollConcentration(resolved: ResolvedCharacter): Promise<boolean | undefined> {
  const store = getCharacterStore()
  const rule = resolved.system.concentration
  const held = getHeld(get(store.info), Date.now())
  const holding = held.find((one) => one.kind === 'concentration' && one.damage !== undefined)
  if (!rule || !holding) return undefined

  const dc = getConcentrationDc(resolved.system, holding.damage ?? 0)
  const least = getLeast(resolved.system, held, 'concentration', resolved.scope)
  const res = await rollD20()
  const kept = Math.max(res.sum, least)
  const total = kept + (resolved.scope[`save.${rule.save}`] ?? 0)
  const passed = total >= dc

  writeRollLog('save', `Rolled concentration on ${holding.title}, DC ${dc} ${res.formula}${getLeastNote(res.sum, least)}`, res.formula, kept, total, res.rolls.join(','))
  putHeld(passed
    ? held.map((one) => one === holding ? { id: one.id, title: one.title, kind: one.kind } : one)
    : held.filter((one) => one !== holding))
  return passed
}

/** Casts a spell with a slot of the level given, or without one through the use of the feature that grants it, then rolls its attack, damage and healing scaled to the slot. */
export async function postCast(spell: CharacterSpell, slot: number, resolved: ResolvedCharacter | null, free = false): Promise<boolean> {
  const store = getCharacterStore()
  if (free) {
    if (!spell.feature || !postFeatureUse(spell.feature)) return false
  } else if (slot > 0) {
    const spells = get(store.info).spells
    const spent = spells?.expended?.[slot] ?? 0
    if (spent >= (spells?.slots?.[slot] ?? 0)) return false
    putSlots(spent + 1, slot)
  }

  const entry: CountedEntry = { part: 'spells', id: spell.id }
  putStatistics(entry, { use: 1 })
  const info = get(store.info)
  const now = Date.now()
  const held = getHeld(info, now)
  const next = getHeldAfterCast(held, spell)
  if (next !== held) putHeld(next)

  if (typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('playSpellCast'))
  const casting = resolved ? getSpellCasting(spell, getCastingLines(info.spells, resolved), resolved.scope) : { attack: 0, saveDc: 0 }
  const level = free ? spell.level : Math.max(slot, spell.level)

  const natural = spell.attack ? await rollAttack(spell.title, casting.attack, entry) : 0
  if (!spell.attack && spell.save) postSaveCall(spell.title, casting.saveDc, resolved?.system.attributes.find((one) => one.id === spell.save)?.short ?? spell.save.toUpperCase())
  for (const damage of getCastDice(spell.damage, spell.higherLevel, spell.level, level)) await rollDamage(spell.title, damage.dice, damage.amount, damage.bonus, entry, natural === 20)
  for (const healing of getCastDice(spell.healing, spell.higherLevel, spell.level, level)) await rollFormula('heal', `${spell.title} healing`, getDamageFormula(healing), entry)

  if (!resolved || free || slot === 0 || !spell.healing?.length) return true
  for (const form of resolved.system.forms ?? []) {
    if (!form.healing || !next.some((one) => one.kind === 'form' && one.id === form.id)) continue
    const bonus = getExpressionValue(form.healing.bonus, resolved.scope)
    await rollFormula('heal', `${form.title} healing`, `${form.healing.dice}${bonus ? `${bonus > 0 ? '+' : ''}${bonus}` : ''}`)
  }
  return true
}

/** The hit points hit dice give back: the roll and the per die healing, times the system's hit die multiplier. */
export function getHitDieHealing(roll: number, spend: number, scope: Record<string, number>): number {
  return Math.max(0, (roll + spend * (scope['derived.hitDieHealing'] ?? 0)) * (scope['derived.hitDieMultiplier'] ?? 1))
}

export async function postShortRest(dice: number, resolved: ResolvedCharacter) {
  const store = getCharacterStore()
  const die = get(store.info).class?.hitDice?.die || 8
  const remaining = resolved.pools.find(pool => pool.id === 'hitDice')?.remaining ?? 0
  const spend = Math.max(0, Math.min(Math.floor(dice), remaining))

  let healing = 0
  if (spend > 0) {
    const res = await rollDie(die, spend)
    healing = getHitDieHealing(res.sum, spend, resolved.scope)
    writeRollLog('heal', `Spent ${spend} hit dice on a short rest`, `${spend}d${die}`, res.sum, healing, res.rolls.join(','))
  }

  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      hp: {
        ...info.hp,
        current: Math.min(info.hp.max, info.hp.current + healing),
        deathSaves: healing > 0 ? restedDeathSaves : info.hp.deathSaves,
        hitDiceSpent: (info.hp.hitDiceSpent ?? 0) + spend
      },
      slots: info.slots && isRegainedAt(info.slots.regainedAt, 'short') ? { ...info.slots, expended: 0 } : info.slots
    }),
    ChangeActions.SHORT_REST,
    spend > 0 ? `Short rest, spent ${spend} hit dice for ${healing} HP` : 'Short rest',
    { value: healing }
  )

  updateCharacterWithChangeLog(
    'special',
    special => isRegainedAt(special.regain, 'short') ? { ...special, current: special.max } : special,
    ChangeActions.SHORT_REST,
    'Short rest'
  )

  updateCharacterWithChangeLog(
    'feats',
    feats => getRestedFeats(feats ?? [], 'short', resolved.system.recharges ?? []),
    ChangeActions.SHORT_REST,
    'Short rest'
  )

  await postRecharge(getRestRecharges(resolved.system.recharges ?? [], 'short'))
  await postOmens(resolved.system, 'short')

  return { spend, healing }
}

export async function postLongRest(resolved: ResolvedCharacter) {
  const regain = resolved.pools.find(pool => pool.id === 'hitDice')?.regain ?? 0

  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      hp: {
        ...info.hp,
        current: info.hp.max,
        temporary: 0,
        deathSaves: restedDeathSaves,
        hitDiceSpent: Math.max(0, (info.hp.hitDiceSpent ?? 0) - regain)
      },
      slots: info.slots ? { ...info.slots, expended: 0 } : info.slots,
      spells: info.spells ? { ...info.spells, expended: {} } : info.spells,
      held: info.held && getHeldAfterLongRest(info.held)
    }),
    ChangeActions.LONG_REST,
    'Long rest'
  )

  updateCharacterWithChangeLog(
    'special',
    special => isRegainedAt(special.regain, 'long') ? { ...special, current: special.max } : special,
    ChangeActions.LONG_REST,
    'Long rest'
  )

  updateCharacterWithChangeLog(
    'feats',
    feats => getRestedFeats(feats ?? [], 'long', resolved.system.recharges ?? []),
    ChangeActions.LONG_REST,
    'Long rest'
  )

  await postRecharge(getRestRecharges(resolved.system.recharges ?? [], 'long'))
  await postOmens(resolved.system, 'long')
}

/** Brings every tracked count of the sheet back to full: hit points, hit dice, death saves, slots, uses and inspiration. */
export function putSheetReset() {
  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      inspiration: false,
      hp: { ...info.hp, current: info.hp.max, temporary: 0, deathSaves: restedDeathSaves, hitDiceSpent: 0 },
      slots: info.slots ? { ...info.slots, expended: 0 } : info.slots,
      spells: info.spells ? { ...info.spells, expended: {} } : info.spells
    }),
    ChangeActions.LONG_REST,
    'Reset the sheet'
  )

  updateCharacterWithChangeLog(
    'special',
    special => special ? { ...special, current: special.max } : special,
    ChangeActions.LONG_REST,
    'Reset the sheet'
  )

  updateCharacterWithChangeLog(
    'feats',
    feats => (feats ?? []).map(feat => feat.uses ? { ...feat, uses: { ...feat.uses, spent: 0, options: feat.uses.options?.map(option => ({ ...option, spent: 0 })) } } : feat),
    ChangeActions.LONG_REST,
    'Reset the sheet'
  )
}

/** Rolls a dice expression such as `1d6 + 1` into the roll log and answers its total. */
export async function rollTotal(type: string, text: string, formula: string, entry?: CountedEntry): Promise<number> {
  const parsed = getFormula(formula)
  if (!parsed) throw new Error(`${formula} is not a roll`)
  const dice = parsed.terms.filter((term): term is Extract<FormulaTerm, { die: number }> => 'die' in term)
  const rolled = await rollDice(dice.map(term => ({ die: term.die, amount: term.amount })))
  const { roll, total } = getFormulaTotal(parsed.terms, rolled)
  writeRollLog(type, text, parsed.text, roll, total, rolled.flat().join(','), entry)
  return total
}

/** Sets how many of an item's charges are spent; spending more counts as a use of it. */
export function putCharges(item: InventoryItem, spent: number) {
  const usedAt = new Date().toISOString()
  putInventory(
    inventory => inventory.map(entry => {
      if (entry.id !== item.id) return entry
      const set = Math.max(0, Math.min(entry.grants?.charges.max ?? 0, spent))
      return { ...(set > (entry.spent ?? 0) ? getCountedEntry(entry, { use: 1 }, usedAt) : entry), spent: set }
    }),
    ChangeActions.INVENTORY_CHANGE,
    `${item.title} has ${Math.max(0, (item.grants?.charges.max ?? 0) - spent)} charges left`
  )
}

/**
 * Gives back the charges of every carried item that regains them at one of the recharges, rolling its `regain`;
 * a regain that is a plain number gives that many back, and one that is no roll at all gives every charge back.
 */
export async function postRecharge(at: string[]) {
  const store = getCharacterStore()
  for (const item of getRecharging(get(store.inventory), at)) {
    const regain = item.grants?.charges.regain ?? ''
    const plain = Number(regain)
    const back = regain.trim() && Number.isFinite(plain)
      ? plain
      : getFormula(regain) ? await rollTotal('recharge', `${item.title} regains charges`, regain) : item.spent ?? 0
    putInventory(
      inventory => inventory.map(entry => entry.id === item.id ? { ...entry, spent: Math.max(0, (entry.spent ?? 0) - back) } : entry),
      ChangeActions.INVENTORY_CHANGE,
      `${item.title} regained ${back} charges`
    )
  }
}

/** Casts a spell an item holds, spending its charges, and answers false without a change when too few are left. */
export async function postItemCast(item: InventoryItem, spell: ItemSpell): Promise<boolean> {
  const next = getSpentInventory(get(getCharacterStore().inventory), item.id, spell.charges)
  if (!next) return false
  const entry: CountedEntry = { part: 'inventory', id: item.id }
  if (spell.charges > 0) {
    const usedAt = new Date().toISOString()
    putInventory(() => next.map(one => one.id === item.id ? getCountedEntry(one, { use: 1 }, usedAt) : one), ChangeActions.INVENTORY_CHANGE, `Cast ${spell.name} from ${item.title}`)
  } else {
    putStatistics(entry, { use: 1 })
  }
  if (typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('playSpellCast'))
  if (spell.attack !== undefined) await rollAttack(spell.name, spell.attack, entry)
  return true
}

const USES: Record<string, (amount: number) => void> = {
  heal: putHealing,
  temporary: putTemporaryHitPoints,
  damage: putDamage
}

/** Uses an item: rolls what its use rolls and applies it, then spends one of it when it is used up. */
export async function postItemUse(item: InventoryItem, system: RuleSystem) {
  const use = item.properties?.use
  const entry: CountedEntry = { part: 'inventory', id: item.id }
  putStatistics(entry, { use: 1 })
  if (use?.roll) USES[use.effect]?.(await rollTotal(use.effect === 'damage' ? 'damage' : 'heal', `Used ${item.title}`, use.roll, entry))
  if (!isConsumable(item, system)) return
  const held = get(getCharacterStore().inventory).find(entry => entry.id === item.id)
  if (held) putItem({ ...held, quantity: held.quantity - 1 })
}

/** The highest level of spell slot the character holds, zero with none. */
export function getHighestSlot(spells: SpellsInfo | undefined): number {
  return Math.max(0, ...Object.entries(spells?.slots ?? {}).filter(([, count]) => Number(count) > 0).map(([level]) => Number(level)))
}

/** The DC of the check reading a scroll's spell takes: ten and its level when it is above the reader's highest slot, else zero. */
export function getScrollDc(level: number, highest: number): number {
  return level > highest ? 10 + level : 0
}

/**
 * Reads a spell from a scroll. A spell above the reader's highest slot takes a check with the casting ability against
 * the scroll's DC; the scroll is used up either way and crumbles on a miss. Answers whether the spell was cast.
 */
export async function postScrollRead(item: InventoryItem, spell: ItemSpell, resolved: ResolvedCharacter): Promise<boolean> {
  const store = getCharacterStore()
  const spells = get(store.info).spells
  const dc = getScrollDc(spell.level, getHighestSlot(spells))
  const entry: CountedEntry = { part: 'inventory', id: item.id }
  let cast = true
  if (dc > 0) {
    const ability = spells?.modifier || spells?.classes?.[0]?.ability || ''
    const modifier = ability ? resolved.scope[`mod.${getAttributeId(ability)}`] ?? 0 : 0
    const res = await rollD20()
    const total = res.sum + modifier
    cast = total >= dc
    writeRollLog('ability', `Read ${spell.name} from ${item.title} ${res.formula}, DC ${dc}: ${cast ? 'the spell is cast' : 'the scroll crumbles and the spell is lost'}`, res.formula, res.sum, total, res.rolls.join(','), entry)
  } else {
    putStatistics(entry, { use: 1 })
  }
  if (cast && typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('playSpellCast'))
  if (cast && spell.attack !== undefined) await rollAttack(spell.name, spell.attack, entry)
  const held = get(store.inventory).find(one => one.id === item.id)
  if (held) putItem({ ...held, quantity: held.quantity - 1 })
  return cast
}

/** Keeps the trinkets the character carries from the road, marks the rolled one when one is named or clears it on null, and forgets a rolled one that is gone. */
export function putTrinkets(trinkets: CharacterTrinket[], rolled?: number | null) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, trinkets, trinket: rolled === null ? undefined : rolled ?? (info.trinket !== undefined && info.trinket < trinkets.length ? info.trinket : undefined) }),
    ChangeActions.INVENTORY_CHANGE,
    'Changed the trinkets'
  )
}

/** Rolls one die over the trinkets into the roll log and marks the one it lands on. */
export async function postTrinketRoll() {
  const trinkets = get(getCharacterStore().info).trinkets ?? []
  if (!trinkets.length) return
  const res = await rollDie(trinkets.length, 1)
  writeRollLog('trinket', `Rolled a trinket: ${trinkets[res.sum - 1].name}`, `1d${trinkets.length}`, res.sum, res.sum, res.rolls.join(','))
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, trinket: res.sum - 1 }),
    ChangeActions.INVENTORY_CHANGE,
    `Rolled the trinket ${trinkets[res.sum - 1].name}`
  )
}

export function putCondition(condition: ConditionInfo) {
  updateCharacterWithChangeLog(
    'info',
    info => {
      const at = info.conditions.findIndex(entry => entry.title.toLowerCase() === condition.title.toLowerCase())
      return {
        ...info,
        conditions: at === -1
          ? [...info.conditions, condition]
          : info.conditions.map((entry, index) => index === at ? { ...entry, ...condition } : entry)
      }
    },
    ChangeActions.CONDITION_ADD,
    `Added condition: ${condition.title}`,
    { condition: condition.title }
  )
}

export function deleteCondition(title: string) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, conditions: info.conditions.filter(entry => entry.title.toLowerCase() !== title.toLowerCase()) }),
    ChangeActions.CONDITION_REMOVE,
    `Removed condition: ${title}`,
    { condition: title }
  )
}

export function putDefence(defence: DefenceInfo) {
  updateCharacterWithChangeLog(
    'info',
    info => ({
      ...info,
      defences: info.defences.some(entry => entry.title.toLowerCase() === defence.title.toLowerCase())
        ? info.defences
        : [...info.defences, defence]
    }),
    ChangeActions.DEFENSE_ADD,
    `Added defense: ${defence.title}`,
    { defense: defence.title }
  )
}

export function deleteDefence(title: string) {
  updateCharacterWithChangeLog(
    'info',
    info => ({ ...info, defences: info.defences.filter(entry => entry.title.toLowerCase() !== title.toLowerCase()) }),
    ChangeActions.DEFENSE_REMOVE,
    `Removed defense: ${title}`,
    { defense: title }
  )
}

export function postItem(given: InventoryItem) {
  const item = given.created_at ? given : { ...given, created_at: new Date().toISOString() }
  updateCharacterWithChangeLog(
    'inventory',
    inventory => [...inventory, item],
    ChangeActions.INVENTORY_ADD,
    `Added ${item.quantity} ${item.title}`
  )
  postInventoryWrite((id, revision) => api.postCharacterInventory(id, item, revision))
}

/** What changed between a carried item and its next state, when only what an item route sets or the sheet write carries changed; else null. */
function getInventoryChange(held: InventoryItem, next: InventoryItem): api.InventoryChange | null {
  const strip = ({ quantity: _q, equipped: _e, spent: _s, inside: _i, attunement, ...rest }: InventoryItem) =>
    JSON.stringify({ ...getRouteItem(rest), attunement: attunement && { ...attunement, attuned: false } })
  if (strip(held) !== strip(next)) return null
  const change: api.InventoryChange = {}
  if (held.quantity !== next.quantity) change.quantity = next.quantity
  if (held.equipped !== next.equipped) change.equipped = next.equipped
  if (Boolean(held.attunement?.attuned) !== Boolean(next.attunement?.attuned)) change.attuned = Boolean(next.attunement?.attuned)
  if ((held.spent ?? 0) !== (next.spent ?? 0)) change.charges = next.spent ?? 0
  if ((held.inside ?? '') !== (next.inside ?? '')) change.container = next.inside ?? ''
  return change
}

/** Writes the items on screen whose state moved from what they were, each through the item routes. */
function postInventoryChanges(before: InventoryItem[]) {
  const after = get(getCharacterStore().inventory)
  for (const next of after) {
    const held = before.find(entry => entry.id === next.id)
    if (!held) {
      postInventoryWrite((id, revision) => api.postCharacterInventory(id, next, revision))
      continue
    }
    if (JSON.stringify(held) === JSON.stringify(next)) continue
    const change = getInventoryChange(held, next)
    if (change) {
      if (Object.keys(change).length) postInventoryWrite((id, revision) => api.putCharacterInventory(id, next.id, change, revision))
    } else {
      postInventoryWrite((id, revision) => api.deleteCharacterInventory(id, next.id, revision))
      postInventoryWrite((id, revision) => api.postCharacterInventory(id, next, revision))
    }
  }
  for (const held of before) {
    if (!after.some(entry => entry.id === held.id)) postInventoryWrite((id, revision) => api.deleteCharacterInventory(id, held.id, revision))
  }
}

/** Changes the carried items on screen through the change log, then writes what moved through the item routes. */
function putInventory(updater: (inventory: InventoryItem[]) => InventoryItem[], action: ChangeAction, description: string) {
  const before = get(getCharacterStore().inventory)
  updateCharacterWithChangeLog('inventory', updater, action, description)
  postInventoryChanges(before)
}

export function putItem(item: InventoryItem) {
  if (item.quantity <= 0) {
    deleteItem(item.id)
    return
  }

  putInventory(
    inventory => inventory.map(entry => entry.id === item.id ? item : entry),
    ChangeActions.INVENTORY_CHANGE,
    `Changed ${item.title}`
  )
}

export function deleteItem(id: string) {
  putInventory(
    inventory => inventory.filter(entry => entry.id !== id),
    ChangeActions.INVENTORY_REMOVE,
    'Removed an item'
  )
}

/** Puts an item in a carried container, or takes it out with no container named. */
export function putInside(item: InventoryItem, inside: string) {
  putInventory(
    inventory => inventory.map(entry => entry.id === item.id ? { ...entry, inside: inside || undefined } : entry),
    ChangeActions.INVENTORY_CHANGE,
    inside ? `Put ${item.title} away` : `Took ${item.title} out`
  )
}

/** Equips an item or takes it off; equipping it wears it in the body slot given, when one is. */
export function putEquipped(item: InventoryItem, equipped: boolean, slot = '') {
  putInventory(
    inventory => inventory.map(entry => entry.id === item.id ? { ...entry, equipped, ...(equipped && slot ? { slot } : {}) } : entry),
    ChangeActions.EQUIPMENT_CHANGE,
    `${equipped ? 'Equipped' : 'Unequipped'} ${item.title}`
  )
}

/** Attunes to an item or ends it, and answers false without a change when every attunement slot is taken. */
export function putAttunement(item: InventoryItem, attuned: boolean, slots: number): boolean {
  const next = getAttunedInventory(get(getCharacterStore().inventory), item.id, attuned, slots)
  if (!next) return false

  putInventory(
    () => next,
    ChangeActions.ATTUNEMENT_CHANGE,
    `${attuned ? 'Attuned to' : 'Ended attunement to'} ${item.title}`
  )
  return true
}

/** Ends one attunement and attunes to another in its place as one change, and answers false without a change when that would pass the slots. */
export function putReplacedAttunement(ending: InventoryItem, beginning: InventoryItem, slots: number): boolean {
  const next = getReplacedAttunement(get(getCharacterStore().inventory), ending.id, beginning.id, slots)
  if (!next) return false

  putInventory(
    () => next,
    ChangeActions.ATTUNEMENT_CHANGE,
    `Attuned to ${beginning.title} in place of ${ending.title}`
  )
  return true
}

/** Writes to another sheet against the revision it holds now, reading it again once when another write got in first. */
async function postOtherSheet(characterId: string, write: (held: ApiCharacter) => Promise<unknown>) {
  for (const last of [false, true]) {
    const held = await api.getCharacter(characterId)
    if (!held) throw new Error('That character is gone, so nothing was written to it.')
    try {
      await write(held)
      return
    } catch (error) {
      if (last || !(error instanceof api.ApiError && error.status === 409)) throw error
    }
  }
}

/** Hands carried items to a sheet the reader writes, as the dungeon master does to one at their table. */
export async function postGift(characterId: string, items: InventoryItem[]) {
  for (const item of items) await postOtherSheet(characterId, held => api.postCharacterInventory(characterId, item, held.revision))
}

/** Splits a purse among sheets the reader writes, each share added to that sheet's own coin. */
export async function postCoinShares(characterIds: string[], purse: CharacterCurrency, system: RuleSystem) {
  const shares = getCoinShares(purse, characterIds.length, system)
  for (const [index, characterId] of characterIds.entries()) {
    await postOtherSheet(characterId, held => api.putCharacterCurrency(characterId, addCurrencies(held.character.currency ?? {}, shares[index]), held.revision))
  }
}

/** Identifies an item known by its head: shares its page with the table and writes it whole into the sheet in its place. */
export async function putIdentified(item: InventoryItem, campaignId: string) {
  if (!item.origin) return
  const one = await getRoomItem(item.origin.id)
  const share_campaigns = [...new Set([...one.share_campaigns, campaignId])]
  await api.putResource(one.id, { share_campaigns, share_users: one.share_users })
  const whole = getCarriedItem({ ...one, share_campaigns })
  putInventory(
    inventory => inventory.map(entry => entry.id === item.id ? { ...whole, id: entry.id, quantity: entry.quantity, equipped: entry.equipped, inside: entry.inside } : entry),
    ChangeActions.INVENTORY_CHANGE,
    `Identified ${whole.title}`
  )
}

export function putCurrency(currency: CharacterCurrency) {
  updateCharacterWithChangeLog(
    'currency',
    () => currency,
    ChangeActions.CURRENCY_CHANGE,
    'Changed currency'
  )
  postInventoryWrite((id, revision) => api.putCharacterCurrency(id, currency, revision))
}

export type FormulaTerm =
  | { sign: 1 | -1, die: number, amount: number, keep?: { high: boolean, count: number } }
  | { sign: 1 | -1, value: number }

export const FORMULA_DICE = [4, 6, 8, 10, 12, 20, 100]

export function getFormula(formula: string): { terms: FormulaTerm[], text: string } | undefined {
  const words = formula.trim().toLowerCase().replace(/\s+/g, '')
  const mode = /(advantage|adv)$/.test(words) ? 'kh1' : /(disadvantage|dis)$/.test(words) ? 'kl1' : ''
  const body = words.replace(/(advantage|adv|disadvantage|dis)$/, '')
  if (!body || !/^[+-]?(\d*d\d+(k[hl]\d+)?|\d+)([+-](\d*d\d+(k[hl]\d+)?|\d+))*$/.test(body)) return undefined

  const terms: FormulaTerm[] = []
  for (const [, sign, amount, die, keep, count, value] of body.matchAll(/([+-]?)(?:(\d*)d(\d+)(?:k([hl])(\d+))?|(\d+))/g)) {
    const signed = sign === '-' ? -1 : 1
    if (value !== undefined) {
      terms.push({ sign: signed, value: parseInt(value, 10) })
      continue
    }
    terms.push({
      sign: signed,
      die: parseInt(die, 10),
      amount: parseInt(amount || '1', 10),
      ...(keep ? { keep: { high: keep === 'h', count: parseInt(count, 10) } } : {})
    })
  }

  const dice = terms.filter((term): term is Extract<FormulaTerm, { die: number }> => 'die' in term)
  if (mode && dice.length === 1 && dice[0].die === 20 && dice[0].amount === 1 && !dice[0].keep) {
    dice[0].amount = 2
    dice[0].keep = { high: mode === 'kh1', count: 1 }
  }
  if (!dice.length) return undefined
  if (dice.some(term => !FORMULA_DICE.includes(term.die) || term.amount < 1 || term.amount > 20 || (term.keep && (term.keep.count < 1 || term.keep.count > term.amount)))) return undefined
  if (dice.reduce((all, term) => all + term.amount, 0) > 30) return undefined

  const text = terms
    .map((term, index) => {
      const sign = term.sign < 0 ? '-' : index ? '+' : ''
      if ('value' in term) return `${sign}${term.value}`
      return `${sign}${term.amount}d${term.die}${term.keep ? `k${term.keep.high ? 'h' : 'l'}${term.keep.count}` : ''}`
    })
    .join('')

  return { terms, text }
}

export function getFormulaTotal(terms: FormulaTerm[], rolled: number[][]): { roll: number, total: number } {
  let at = 0
  let roll = 0
  let total = 0
  for (const term of terms) {
    if ('value' in term) {
      total += term.sign * term.value
      continue
    }
    const rolls = rolled[at++]
    const sorted = [...rolls].sort((a, b) => b - a)
    const kept = term.keep ? (term.keep.high ? sorted.slice(0, term.keep.count) : sorted.slice(-term.keep.count)) : rolls
    const sum = kept.reduce((all, one) => all + one, 0) * term.sign
    roll += sum
    total += sum
  }
  return { roll, total }
}
