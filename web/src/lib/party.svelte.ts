import { ApiError, deleteStashItem, getStashStream, postStashItem, putStash, putStashCoin, type PartyStash, type Unsubscribe } from './api'
import type { CharacterCurrency, CharacterInventoryItem } from './character.types'
import { postStashMove } from './engine'

/** Coin by denomination, every amount a whole number of zero or more. */
export type Purse = Partial<Record<keyof CharacterCurrency, number>>

/** A purse with each amount moved by the matching one of a change, signed, never below zero, over the denominations named. */
export function getShiftedPurse(held: Purse, change: Purse, sign: 1 | -1, coins: (keyof CharacterCurrency)[]): Purse {
  return Object.fromEntries(coins.map((id) => [id, Math.max(0, (held[id] ?? 0) + sign * Math.max(0, Math.floor(change[id] ?? 0)))]))
}

/** The coins of a change worth moving: each named denomination floored, and those of none left out. */
export function getPurseChange(change: Purse, coins: (keyof CharacterCurrency)[]): Purse {
  return Object.fromEntries(coins.map((id) => [id, Math.max(0, Math.floor(change[id] ?? 0))]).filter(([, amount]) => Number(amount) > 0))
}

/**
 * The party inventory of one campaign as the sheet on screen reaches it: the stash read live, and every move between it
 * and the sheet, each answered with whether it went through and a line saying what happened.
 */
export class Party {
  stash = $state<PartyStash | null>(null)
  told = $state('')
  moving = $state(false)

  constructor(readonly campaignId: string) {}

  /** Reads the stash and keeps reading it as the table changes it. */
  listen(): Unsubscribe {
    return getStashStream(this.campaignId, (held) => (this.stash = held))
  }

  private async write(send: (held: PartyStash) => Promise<PartyStash>, done: string): Promise<boolean> {
    const held = this.stash
    if (!held) return false
    this.moving = true
    this.told = ''
    try {
      const opened = held.revision === 0 ? await putStash(this.campaignId, { items: held.items, coin: held.coin }, 0) : held
      this.stash = await send(opened)
      this.told = done
      return true
    } catch (reason) {
      this.told =
        reason instanceof ApiError && reason.status === 409
          ? 'The party inventory changed while it was open. It is read again; try once more.'
          : reason instanceof Error
            ? reason.message
            : String(reason)
      return false
    } finally {
      this.moving = false
    }
  }

  /** Puts items in the party inventory, one at a time, as found loot. */
  async add(items: CharacterInventoryItem[], done: string): Promise<boolean> {
    for (const item of items) {
      if (!(await this.write((held) => postStashItem(this.campaignId, item, held.revision), done))) return false
    }
    return true
  }

  /** Takes an item out of the party inventory with no one receiving it, as loot lost or spent. */
  remove(item: CharacterInventoryItem): Promise<boolean> {
    return this.write((held) => deleteStashItem(this.campaignId, item.id, held.revision), `${item.title} is out of the party inventory.`)
  }

  /** Moves some of an item from the party into the sheet on screen, at least one and at most all of it. */
  take(item: CharacterInventoryItem, quantity: number): Promise<boolean> {
    const count = Math.min(item.quantity, Math.max(1, Math.floor(quantity) || 1))
    return this.write(
      (held) => postStashMove(this.campaignId, true, { item_id: item.id, quantity: count }, held.revision),
      `${count} ${item.title} went into your inventory.`
    )
  }

  /** Moves a carried item, all of it, from the sheet on screen to the party. */
  give(item: CharacterInventoryItem): Promise<boolean> {
    return this.write((held) => postStashMove(this.campaignId, false, { item_id: item.id }, held.revision), `${item.title} is in the party inventory.`)
  }

  /** Moves coin between the party and the purse of the sheet on screen. */
  moveCoin(take: boolean, coin: Purse): Promise<boolean> {
    return this.write(
      (held) => postStashMove(this.campaignId, take, { coin }, held.revision),
      take ? 'The coin went into your purse.' : 'The coin went to the party.'
    )
  }

  /** Adds coin to the party as loot found, or takes it out as coin spent, over the denominations named. */
  shiftCoin(change: Purse, sign: 1 | -1, coins: (keyof CharacterCurrency)[]): Promise<boolean> {
    return this.write(
      (held) => putStashCoin(this.campaignId, getShiftedPurse(held.coin, change, sign, coins), held.revision),
      sign > 0 ? 'The coin is in the party inventory.' : 'The coin is out of the party inventory.'
    )
  }
}
