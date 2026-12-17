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

  it('reads every feature open the way the table opens one, only once opened; the list draws every card whole', () => {
    expect(tab.source).toContain('$feats.every((feat) => table ? shut[feat.id] === false : shut[feat.id] !== true)')
    expect(tab.source).not.toContain('open={shut[feat.id] !== true}')
    expect(tab.source).toContain('shown.filter((feat) => shut[feat.id] === false)')
  })
})
