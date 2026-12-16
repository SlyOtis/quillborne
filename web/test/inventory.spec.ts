import { describe, it, expect } from 'vitest'
import { component, tabs } from './tables.fixture'

const tab = component(`${tabs}/InventoryTab.svelte`)
const carried = component('src/components/character_sheet/Carried.svelte')

describe('an item is one card in a list, not a row of a table', () => {
  it('draws no table header and no grid of columns', () => {
    expect(tab.listed('li', 'items-header')).toHaveLength(0)
    expect(tab.tracks('ul')).toEqual([])
  })

  it('draws my items and the party items with the one card', () => {
    expect(tab.listed('li', 'card')).toHaveLength(1)
    expect(tab.source).toContain('{@render card(item, true)}')
    expect(tab.source).toContain('{@render card(item, false)}')
  })

  it('stacks the cards and lets a card shrink below its content', () => {
    expect(tab.style('.cards')).toMatchObject({ display: 'flex', 'flex-direction': 'column', 'list-style': 'none', 'min-width': '0' })
    expect(tab.style('.card')).toMatchObject({ 'min-width': '0' })
  })
})

describe('an item name occupies one line', () => {
  it('ellipsises the name', () => {
    expect(tab.style('.card-name')).toMatchObject({
      'min-width': '0',
      overflow: 'hidden',
      'text-overflow': 'ellipsis',
      'white-space': 'nowrap'
    })
  })

  it('keeps the whole name on the title, the name itself the button that opens the item', () => {
    const heading = tab.elements('h4')

    expect(heading).toHaveLength(1)
    expect(tab.attribute(heading[0], 'title')).toBe('{item.title}')
    expect(tab.content(heading[0])).toContain('onclick={() => (shared ? openParty(item) : openDrawer(item))}>{item.title}</Button>')
  })
})

describe('a card folds open on its own chevron', () => {
  it('folds the details with the shared unfold on a class, never a measured height', () => {
    const fold = tab.listed('div', 'card-fold')[0]

    expect(tab.classes(fold)).toContain('dnd-unfold')
    expect(tab.source).toContain('class:dnd-unfold-open={open}')
    expect(tab.source).not.toContain('ResizeObserver')
  })

  it('keeps the whole note inside the fold', () => {
    const note = tab.listed('p', 'card-text')

    expect(note).toHaveLength(1)
    expect(tab.content(note[0])).toBe('{item.description}')
  })
})

describe('whose inventory is switched below the equipped items', () => {
  it('switches with a toggle group, not two tabs across the page', () => {
    expect(tab.source).not.toContain('PillTabs')
    expect(tab.source).toContain('<ToggleGroup label="Whose inventory">')
  })

  it('places the switch after the equipped block', () => {
    expect(tab.source.indexOf('class="geartop"')).toBeLessThan(tab.source.indexOf('<ToggleGroup'))
  })

  it('keeps the party side in the address', () => {
    expect(tab.source).toContain("putQuery({inventory: PARTY}, 'push')")
    expect(tab.source).toContain("putQuery({inventory: null}, 'push')")
  })
})

describe('the weight carried and the purse live in one component', () => {
  it('draws them through Carried and keeps no copy in the tab', () => {
    expect(tab.source).toContain('<Carried />')
    expect(tab.source).not.toContain('getCarriedWeight')
    expect(tab.source).not.toContain('getEncumbrance')
    expect(carried.source).toContain('getCarriedWeight')
    expect(carried.source).toContain('getEncumbrance')
  })

  it('takes no props and reads the sheet it sits on', () => {
    expect(carried.source).not.toContain('$props()')
    expect(carried.source).toContain("getContext<CharacterContext>('character')")
  })
})
