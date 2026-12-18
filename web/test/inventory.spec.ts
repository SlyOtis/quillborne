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
    expect(tab.source).toContain('{@render card(item, true, false)}')
    expect(tab.source).toContain('{@render card(item, false, true)}')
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

  it('keeps the whole name on the title, the name itself the button that opens the item, or reaches its card from another list', () => {
    const heading = tab.elements('h4')

    expect(heading).toHaveLength(1)
    expect(tab.attribute(heading[0], 'title')).toBe('{item.title}')
    expect(tab.content(heading[0])).toContain("onclick={() => (shared ? openParty(item) : anchored ? openDrawer(item) : showItem(item))}>{item.title}</Button>")
  })
})

describe('a card folds open on its own chevron', () => {
  it('folds the details through the one measured collapse helper, never a reach of its own', () => {
    expect(tab.listed('div', 'card-fold')).toHaveLength(1)
    expect(tab.source).toContain('<div class="card-fold" inert={!open} use:collapse={{ open }}>')
    expect(tab.source).not.toContain('ResizeObserver')
  })

  it('keeps the whole note inside the fold', () => {
    const note = tab.listed('p', 'card-text')

    expect(note).toHaveLength(1)
    expect(tab.content(note[0])).toBe('{item.description}')
  })
})

describe('the inventory is searched, filtered, switched and viewed from one tools row', () => {
  it('holds the filters and the views in the shared ItemFilters group, no tabs and no chips', () => {
    expect(tab.source).not.toContain('PillTabs')
    expect(tab.source).toContain('<ItemFilters bind:filter={() => carriedFilter, putCarriedFilter}')
    expect(tab.source).toContain('kinds={side === PARTY ? partyKinds : filters}')
    expect(tab.source).not.toContain('<Dropdown label="Whose items"')
    expect(tab.source).not.toContain('>Add item</Button>')
  })

  it('puts only the add plus at the end of the inventory divider, its name the Personal and Party switch', () => {
    expect(tab.source).toMatch(/<Section title="Personal inventory" name=\{whose\}>\s*\{#snippet actions\(\)\}\s*<IconBtn title="Add item"[^\n]*\n\s*\{\/snippet\}/)
  })

  it('places the tools row after the equipped block and before the inventory section', () => {
    expect(tab.source.indexOf('class="geartop"')).toBeLessThan(tab.source.indexOf('<ItemFilters bind:filter={() => carriedFilter'))
    expect(tab.source.indexOf('<ItemFilters bind:filter={() => carriedFilter')).toBeLessThan(tab.source.indexOf('<Section title="Personal inventory"'))
  })

  it('keeps whose items, the view and the filters in the address', () => {
    expect(tab.source).toContain("putQuery({inventory: PARTY}, 'push')")
    expect(tab.source).toContain("putQuery({inventory: null}, 'push')")
    expect(tab.source).toContain("putQuery({itemView: 'grid'}, 'push')")
    expect(tab.source).toContain("putQuery({itemView: 'table'}, 'push')")
    expect(tab.source).toContain("putQuery({itemFilter: next.type || null, itemRarity: next.rarities.join(',') || null, itemBond: next.bond || null})")
    expect(tab.source).toContain('putQuery({itemStore: value || null})')
  })
})

describe('the weight carried and the purse live in one component', () => {
  it('keeps no copy of the weight in the tab', () => {
    expect(tab.source).not.toContain('getCarriedWeight')
    expect(tab.source).not.toContain('getEncumbrance')
    expect(carried.source).toContain('getCarriedWeight')
    expect(carried.source).toContain('getEncumbrance')
  })

  it('reads the sheet it sits on, taking only the party coin the Items tab knows', () => {
    expect(carried.source).toContain('const {party}: {')
    expect(carried.source).toContain("getContext<CharacterContext>('character')")
  })
})
