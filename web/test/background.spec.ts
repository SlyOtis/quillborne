import { describe, it, expect } from 'vitest'
import { component, tabs } from './tables.fixture'

const tab = component(`${tabs}/BackgroundTab.svelte`)

type Node = Record<string, any>

const alignment = (from: unknown) => tab.nodes(from, (node) => node.type === 'RegularElement' && node.name === 'input' && tab.attribute(node, 'id') === 'character-alignment')
const traits = () => tab.nodes(tab.parsed.fragment, (node) => node.type === 'Component' && node.name === 'Section' && tab.attribute(node, 'title') === 'Traits')

describe('the alignment is the first trait', () => {
  it('stands as the first row of Traits, a Field on the label column, and is gone from the notes', () => {
    const [section] = traits()
    const rows = tab.nodes(section, (node) => (node.type === 'Component' && node.name === 'Field') || (node.type === 'RegularElement' && tab.classes(node).includes('dnd-story-trait')))
    const notes = tab.nodes(tab.parsed.fragment, (node) => node.type === 'SnippetBlock' && node.expression.name === 'notes')

    expect(alignment(tab.parsed.fragment)).toHaveLength(1)
    expect(alignment(rows[0])).toHaveLength(1)
    expect(tab.attribute(rows[0], 'layout')).toBe('column')
    expect(notes).toHaveLength(1)
    expect(alignment(notes[0])).toEqual([])
  })

  it('writes the alignment trimmed, and none when it is left blank', () => {
    const [input] = alignment(tab.parsed.fragment)

    expect(tab.attribute(input, 'onchange')).toContain('const alignment = event.currentTarget.value.trim(); info.update(state => ({...state, alignment: alignment || undefined}))')
  })

  it('shows Traits for a background that carries no traits of its own', () => {
    const guarded = tab.nodes(tab.parsed.fragment, (node) => node.type === 'IfBlock').filter((block: Node) => traits().some((section) => tab.nodes(block, (node) => node === section).length > 0))

    expect(traits()).toHaveLength(1)
    expect(guarded).toEqual([])
    expect(tab.source).toContain('{#each $background.additional ?? [] as additional (additional.title)}')
  })
})
