import { describe, it, expect } from 'vitest'
import { component, tabs } from './tables.fixture'

const tab = component(`${tabs}/FeaturesTab.svelte`)

describe('opening and folding every feature is one button, as it was', () => {
  it('draws one button whose title and glyph flip on whether every feature is open, and folds them when they are', () => {
    const toggles = tab.nodes(tab.parsed.fragment, (node) => node.type === 'Component' && node.name === 'IconBtn' && /every feature/.test(tab.attribute(node, 'title') ?? ''))

    expect(toggles).toHaveLength(1)
    expect(tab.attribute(toggles[0], 'title')).toBe('{unfolded ? "Fold every feature" : "Open every feature"}')
    expect(tab.attribute(toggles[0], 'onclick')).toBe('{() => putShut(unfolded)}')
    expect(tab.content(toggles[0])).toBe('<Glyph name={unfolded ? "fold" : "unfold"} />')
  })

  it('reads every feature open the way each view opens one: a card unless shut, a panel row or a table row only once opened', () => {
    expect(tab.source).toContain("const isOpen = (id: string) => table || view === 'rows' ? shut[id] === false : shut[id] !== true")
    expect(tab.source).toContain('$feats.every((feat) => isOpen(feat.id))')
    expect(tab.source).toContain('shown.filter((feat) => isOpen(feat.id))')

    const listed = tab.nodes(tab.parsed.fragment, (node) => node.type === 'Component' && node.name === 'FeatureUses' && tab.attribute(node, 'termKey') === 'featureTerm')

    expect(listed).toHaveLength(1)
    expect(tab.attribute(listed[0], 'open')).toBe('{isOpen(feat.id)}')
    expect(tab.attribute(listed[0], 'ontoggle')).toBe('{() => putOpened(feat.id)}')
  })

  it('draws the open and fold every feature button in every view, the list as well as the table', () => {
    const tableOnly = tab.nodes(tab.parsed.fragment, (node) => node.type === 'IfBlock' && tab.source.slice(node.test.start, node.test.end) === 'table')
    const hidden = tableOnly.flatMap((block) => tab.nodes(block.consequent, (node) => node.type === 'Component' && node.name === 'IconBtn' && /every feature/.test(tab.attribute(node, 'title') ?? '')))

    expect(hidden).toHaveLength(0)
  })
})
