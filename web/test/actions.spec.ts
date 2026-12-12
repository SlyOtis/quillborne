import { describe, it, expect } from 'vitest'
import { component, placed, tabs } from './tables.fixture'

const tab = component(`${tabs}/ActionsTab.svelte`)
const row = component(`${tabs}/ActionAttack.svelte`)
const table = component('src/components/ui/Table.svelte')

const columns = (source: string) => [...source.matchAll(/\{key: '(\w+)', label: '([^']*)'(?:, width: '([^']+)')?\}/g)].map(([, key, label, width]) => ({ key, label, width }))

describe('the attacks lie in a table, one row each, as the sheet showed them before the cards', () => {
  it('heads the table Attack, Range, Hit / DC, Damage and Notes, then the used check', () => {
    expect(columns(row.source).map((one) => one.label)).toEqual(['Attack', 'Range', 'Hit / DC', 'Damage', 'Notes', ''])
    expect(columns(row.source).at(-1)?.key).toBe('actions')
  })

  it('flexes the name and the notes and gives the range, the hit and the damage set tracks, so the header and every row line up', () => {
    expect(columns(row.source).map((one) => one.width)).toEqual(['minmax(6em, 2fr)', '6.5em', '5.5em', '6.5em', 'minmax(6em, 2fr)', undefined])
  })

  it('groups the rows under Actions, Bonus actions, Reactions and Other, in that order, each a section of its own', () => {
    expect([...tab.source.matchAll(/\{type: '(\w+)', title: '([^']+)'/g)].map(([, , title]) => title)).toEqual(['Actions', 'Bonus actions', 'Reactions', 'Other'])
    expect(tab.source).toContain('<Section title={group.title}>')
  })
})

describe('a column header reads in full', () => {
  it('never breaks a header mid word', () => {
    expect(table.style('.dnd-table-th-label')?.['white-space']).toBe('nowrap')
  })

  it('never clips a header: every track is at least as wide as its header', () => {
    for (const one of columns(row.source).filter((entry) => entry.width)) expect(one.width).toMatch(/^(\d+(\.\d+)?em|minmax\(6em, .+\))$/)
  })
})

describe('an attack name occupies one line', () => {
  it('ellipsises the name and the kind under it instead of wrapping them', () => {
    expect(row.style('.name')).toMatchObject({ overflow: 'hidden', 'text-overflow': 'ellipsis', 'white-space': 'nowrap' })
    expect(row.style('.sub')?.['white-space']).toBe('nowrap')
  })

  it('keeps the whole name on the title', () => {
    const name = row.listed('span', 'name')

    expect(name).toHaveLength(1)
    expect(row.attribute(name[0], 'title')).toBe('{row.action.name}')
    expect(row.content(name[0])).toBe('{row.action.name}')
  })

  it('never wraps the range', () => {
    expect(row.style('.range')?.['white-space']).toBe('nowrap')
  })
})

describe('the notes occupy one line and read the same on hover', () => {
  it('ellipsises the notes and titles them with the same string', () => {
    const note = row.listed('span', 'note')

    expect(note).toHaveLength(1)
    expect(row.style('.note')).toMatchObject({ overflow: 'hidden', 'text-overflow': 'ellipsis', 'white-space': 'nowrap' })
    expect(row.attribute(note[0], 'title')).toBe('{row.notes}')
    expect(row.content(note[0])).toBe('{row.notes}')
  })
})

describe('the versatile damage stacks under the one-handed in the same cell', () => {
  it('lays the hit and the damage out as a column', () => {
    expect(row.style('.stack')).toMatchObject({ display: 'grid', gap: 'var(--space-1)' })
  })

  it('puts the alternate damage after the action\'s own in the one list the cell draws', () => {
    expect(row.source).toContain('...(alternate?.damage ?? []).map(')
    expect(row.source).toContain('{#each row.hurts as hurt, at (at)}')
  })
})

describe('an attack that cannot be taken is greyed in its cells, never badged', () => {
  it('greys while what it requires is not held, or a weapon that spends ammunition has none left', () => {
    expect(row.source).toContain('dry: !ready || (Boolean(spends) && !ammo)')
    expect(row.source).toContain('`No ${spent} left`')
    expect(row.source).toContain('disabled={row.dry}')
  })

  it('carries no badge and no absolute wrapper, which is what put the old badge over the row above', () => {
    expect(row.listed('span', 'ammo-warning')).toEqual([])
    expect(row.selectors).not.toContain('.debug-info')
    expect(placed(row.style('.dry, .dry .name') ?? {})).toEqual([])
  })
})
