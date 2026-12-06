import { describe, it, expect } from 'vitest'
import { component, tabs } from './tables.fixture'

const tab = component(`${tabs}/InventoryTab.svelte`)

const headers = ['Active', 'Name', 'Weight', 'Qty', 'Cost', 'Notes']
const cells = ['equippable', 'name', 'weight', 'qty', 'cost', 'notes']

describe('the inventory table lays one column per header', () => {
  it('flexes the name and the notes and fits the rest', () => {
    expect(tab.tracks('ul')).toEqual(['auto', '3fr', 'auto', 'auto', 'auto', '2fr'])
    expect(tab.tracks('ul')).toHaveLength(headers.length)
  })

  it('binds an item to its track instead of to its own fit-content width', () => {
    expect(tab.style('ul')?.['justify-items']).toBeUndefined()
  })

  it('heads my list and the party list with the same six columns', () => {
    const heads = tab.listed('li', 'items-header')

    expect(heads).toHaveLength(2)
    for (const head of heads) expect(tab.children(head).map((span) => tab.content(span))).toEqual(headers)
  })

  it('gives a row one cell per track, in header order', () => {
    const items = tab.listed('li', 'item')

    expect(items).toHaveLength(2)
    expect(tab.style('li')?.display).toBe('contents')
    for (const item of items) expect(tab.children(item).map((child) => tab.classes(child)[0])).toEqual(cells)
  })
})

describe('a column header reads in full', () => {
  it('never breaks a header mid word', () => {
    expect(tab.style('.items-header span')?.['white-space']).toBe('nowrap')
  })

  it('never clips a header', () => {
    const span = tab.style('.items-header span') ?? {}

    expect(span.overflow).toBeUndefined()
    expect(span['text-overflow']).toBeUndefined()
    expect(span['min-width']).toBeUndefined()
    expect(span.width).toBeUndefined()
    expect(tab.style('ul')?.overflow).toBeUndefined()
  })

  it('never wraps the weight, the quantity or the cost in their auto tracks', () => {
    expect(tab.tracks('ul').slice(2, 5)).toEqual(['auto', 'auto', 'auto'])
    expect(tab.style('.center')?.['white-space']).toBe('nowrap')
  })
})

describe('an item name occupies one line', () => {
  it('lets the name cell shrink below its content', () => {
    expect(tab.tracks('ul')[1]).toBe('3fr')
    expect(tab.style('.name')).toMatchObject({ 'min-width': '0', overflow: 'hidden' })
  })

  it('ellipsises the name and the type under it', () => {
    expect(tab.style('.name > *')).toMatchObject({
      display: 'block',
      margin: '0',
      overflow: 'hidden',
      'text-overflow': 'ellipsis',
      'white-space': 'nowrap'
    })
  })

  it('keeps the whole name on the title, the name itself the button that opens the item', () => {
    const heading = tab.elements('h4')

    expect(heading).toHaveLength(2)
    for (const one of heading) expect(tab.attribute(one, 'title')).toBe('{item.title}')
    expect(tab.content(heading[0])).toContain('onclick={() => openParty(item)}>{item.title}</Button>')
    expect(tab.content(heading[1])).toContain('onclick={() => openDrawer(item)}>{item.title}</Button>')
  })
})

describe('a note occupies one line', () => {
  it('lets the notes cell shrink below its content', () => {
    expect(tab.tracks('ul')[5]).toBe('2fr')
    expect(tab.style('.notes')).toMatchObject({ 'min-width': '0', overflow: 'hidden' })
  })

  it('ellipsises the note and drops the paragraph margin that pushed the row open', () => {
    expect(tab.style('.notes > p')).toMatchObject({
      margin: '0',
      overflow: 'hidden',
      'text-overflow': 'ellipsis',
      'white-space': 'nowrap'
    })
  })

  it('keeps the whole note on the title', () => {
    const note = tab.elements('p').filter((one) => tab.attribute(one, 'title') !== null)

    expect(note).toHaveLength(2)
    for (const one of note) {
      expect(tab.attribute(one, 'title')).toBe('{item.description}')
      expect(tab.content(one)).toBe('{item.description}')
    }
  })
})
