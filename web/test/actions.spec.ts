import { describe, it, expect } from 'vitest'
import { component, placed, tabs } from './tables.fixture'

const tab = component(`${tabs}/ActionsTab.svelte`)
const card = component(`${tabs}/ActionAttack.svelte`)

describe('the actions lay out as cards, as the sheet document draws them', () => {
  it('fills the row with as many cards as fit, never narrower than the column allows', () => {
    expect(tab.style('.cards, .uses, .special')?.['grid-template-columns']).toBe('repeat(auto-fill, minmax(min(15rem, 100%), 1fr))')
  })

  it('makes one list item per action, laid out as a column', () => {
    const items = card.elements('li')

    expect(items).toHaveLength(1)
    expect(card.style('.dnd-action')).toMatchObject({ display: 'flex', 'flex-direction': 'column', 'min-width': '0' })
  })

  it('heads the card with the whole name, wrapping rather than cutting it', () => {
    const heading = card.elements('h4')

    expect(heading).toHaveLength(1)
    expect(card.content(heading[0])).toBe('{action.name}')
    expect(card.style('.dnd-action-name')?.['overflow-wrap']).toBe('anywhere')
    expect(card.style('.dnd-action-name')?.['text-overflow']).toBeUndefined()
  })
})

describe('an action that cannot be taken is greyed', () => {
  it('greys the card while what it requires is not held, or a weapon that spends ammunition has none left', () => {
    expect(card.source).toContain('class:dnd-action-dry={dry}')
    expect(card.source).toContain('const dry = $derived(!ready || (Boolean(spends) && !equippedAmmo))')
    expect(card.source).toContain('`No ${spent} left`')
  })

  it('carries no absolute wrapper, which is what put the old badge over the row above', () => {
    expect(card.selectors).not.toContain('.debug-info')
    expect(card.listed('div', 'debug-info')).toEqual([])
    expect(placed(card.style('.dnd-action-dry') ?? {})).toEqual([])
  })
})
