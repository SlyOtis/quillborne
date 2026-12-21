import { describe, it, expect } from 'vitest'
import { marked } from 'marked'
import { childIds, deltaText, loadBlockPlugins, loadFormats, makeBlock, marDocumentFromJson, normalize, putGuarded, type MarDocument } from '@nimling/marblocks/core'
import { marDocumentToMarkdown } from '@nimling/marblocks/formats/markdown'
import { createPoll, getInline, getMentionLink, getMentionTargets, getSafeHtml, getShownMaps, putSnapshotContent, slashCommands } from './blocks'
import { converted } from './blocks.fixture'
import type { CampaignMap } from '$lib/api/types'
import type { Resource } from '$lib/resources'

await loadBlockPlugins([() => import('@nimling/marblocks/plugins/containers'), () => import('@nimling/marblocks/plugins/media'), () => import('@nimling/marblocks/plugins/data')])
await loadFormats([() => import('@nimling/marblocks/formats/markdown')])

const read = (value: string): MarDocument => normalize(marDocumentFromJson(value))
const kinds = (document: MarDocument, ids: string[] = document.root): string[] => ids.map((id) => document.blocks[id]?.kind ?? '')
const text = (document: MarDocument, id: string): string => {
  const block = document.blocks[id]
  return Array.isArray(block?.content) ? deltaText(block.content) : ''
}

describe('a stored document read through the package', () => {
  const document = read(converted)

  it('reads every block the conversion writes in its order', () => {
    expect(kinds(document)).toEqual([
      'heading', 'paragraph', 'bulletList', 'orderedList', 'taskList', 'blockquote', 'callout', 'table', 'toggle',
      'columnList', 'horizontalRule', 'image', 'map', 'codeBlock', 'paragraph'
    ])
  })

  it('reads a heading at its level and a paragraph with its marks, a link and a break', () => {
    const [heading, paragraph] = document.root
    expect(document.blocks[heading].options.level).toBe(2)
    expect(text(document, heading)).toBe('The Toll')
    const ops = document.blocks[paragraph].content as { insert: unknown; marks?: Record<string, unknown> }[]
    expect(ops.find((op) => op.insert === 'bold')?.marks).toEqual({ bold: true })
    expect(ops.find((op) => op.insert === 'leaning')?.marks).toEqual({ italic: true })
    expect(ops.find((op) => op.insert === 'the seal')?.marks).toEqual({ link: { href: 'https://x.y' } })
    expect(ops.some((op) => typeof op.insert === 'object' && (op.insert as { ref: string }).ref === 'break')).toBe(true)
  })

  it('keeps a bare mention openable by its name and leaves a number after a hash as text', () => {
    const ops = document.blocks[document.root[1]].content as { insert: unknown; attrs?: Record<string, unknown> }[]
    const mention = ops.find((op) => typeof op.insert === 'object' && (op.insert as { ref: string }).ref === 'mention')
    expect(mention?.attrs).toMatchObject({ id: 'Luskan', label: 'Luskan', href: 'Luskan' })
    expect(text(document, document.root[1])).toContain('Batch #41')
  })

  it('nests list items by depth under one list and holds a task as checked', () => {
    const [item] = childIds(document.blocks[document.root[2]])
    expect(kinds(document, childIds(document.blocks[item]))).toEqual(['paragraph', 'bulletList'])
    const [task] = childIds(document.blocks[document.root[4]])
    expect(document.blocks[task].options.checked).toBe(true)
  })

  it('holds paragraphs in a quote and a callout, rows in a table, blocks in a toggle and a column', () => {
    expect(kinds(document, childIds(document.blocks[document.root[5]]))).toEqual(['paragraph', 'paragraph'])
    expect(document.blocks[document.root[6]].options.variant).toBe('note')
    const rows = childIds(document.blocks[document.root[7]])
    expect(kinds(document, childIds(document.blocks[rows[0]]))).toEqual(['tableHeader', 'tableHeader'])
    expect(kinds(document, childIds(document.blocks[rows[1]]))).toEqual(['tableCell', 'tableCell'])
    expect(document.blocks[document.root[8]].options).toMatchObject({ summary: 'What lies beneath', open: true })
    expect(kinds(document, childIds(document.blocks[document.root[9]]))).toEqual(['column', 'column'])
  })

  it('keeps a picture map with its pins and its caption', () => {
    const map = document.blocks[document.root[12]]
    expect(map.options).toMatchObject({ src: 'https://maps.test/sword-coast.webp', label: 'Sword Coast' })
    expect((map.options.markers as { title: string }[]).map((marker) => marker.title)).toEqual(['Secomber', 'Daggerford'])
  })

  it('writes a mermaid diagram as a code block in its language', () => {
    expect(document.blocks[document.root[13]].options.language).toBe('mermaid')
  })

  it('writes back out as markdown a reader can follow', () => {
    const written = marDocumentToMarkdown(document)
    expect(written).toContain('## The Toll')
    expect(written).toContain('- [x] Pay the toll')
    expect(written).toContain('[@Luskan](Luskan)')
  })

  it('never hands back an empty document', () => {
    expect(kinds(read(''))).toEqual(['paragraph'])
  })
})

describe('the slash menu', () => {
  it('offers the package blocks this app hosts and adds the file and the map', () => {
    const spec = slashCommands as { include: string[]; add: { title: string; kind: string }[] }
    expect(spec.include).toContain('Table of contents')
    expect(spec.include).not.toContain('Map')
    expect(spec.include).not.toContain('Meeting notes')
    expect(spec.add.map((one) => [one.title, one.kind])).toEqual([['File', 'file'], ['Map', 'map']])
  })

  it('makes a poll a fresh id its block answers to', async () => {
    const [one, two] = await Promise.all([createPoll(), createPoll()])
    expect(one.id).not.toBe(two.id)
  })
})

describe('html written into a block', () => {
  it('hands back nothing where there is no document to parse it against', () => {
    expect(getSafeHtml('<p onclick="steal()">hi</p><script>steal()</script>')).toBe('')
  })
})

describe('the runs a stat block line is made of', () => {
  it('reads marks, a link, a pill and a break', () => {
    expect(getInline('Met **@Maelis** at _#blackwood_, see [the seal](https://x.y) and `ward`  \n~~gone~~ [@Tam](npc-2)')).toEqual([
      { text: 'Met ' },
      { ref: 'mention', mark: '@', label: 'Maelis' },
      { text: ' at ' },
      { ref: 'mention', mark: '#', label: 'blackwood' },
      { text: ', see ' },
      { text: 'the seal', marks: { link: 'https://x.y' } },
      { text: ' and ' },
      { text: 'ward', marks: { code: true } },
      { text: '  ' },
      { ref: 'break' },
      { text: 'gone', marks: { strike: true } },
      { text: ' ' },
      { ref: 'mention', mark: '@', label: 'Tam', id: 'npc-2' }
    ])
  })

  it('nests bold inside italic', () => {
    expect(getInline('a _b **c** d_ e')).toEqual([
      { text: 'a ' },
      { text: 'b ', marks: { italic: true } },
      { text: 'c', marks: { italic: true, bold: true } },
      { text: ' d', marks: { italic: true } },
      { text: ' e' }
    ])
  })

  it('leaves an underscore inside a word and a sigil inside a word alone', () => {
    expect(getInline('snake_case_name and mail@host')).toEqual([{ text: 'snake_case_name and mail@host' }])
  })
})

describe('a step back snapshot of the page shell', () => {
  const page = '{"root":["p1","p2"],"blocks":{"p1":{"id":"p1","kind":"paragraph","content":[{"insert":"Open"}],"options":{}},"p2":{"id":"p2","kind":"paragraph","content":[{"insert":"The baron is the lich"}],"options":{}}}}'
  const snapshot = JSON.stringify({ title: 'Moonfall', content: page, created_at: null, id: null }) + '|lore, moon'
  const guarded = { ...makeBlock('guarded'), id: 'g1' }

  it('holds the guarded block in place of the hidden text once it is hidden', () => {
    const next = putSnapshotContent(snapshot, (doc) => putGuarded(doc, ['p2'], guarded))
    const body = JSON.parse(next.slice(0, next.lastIndexOf('|'))) as { title: string; content: string }
    expect(next).not.toContain('lich')
    expect(body.title).toBe('Moonfall')
    expect(next.endsWith('|lore, moon')).toBe(true)
    expect(kinds(read(body.content)).slice(0, 2)).toEqual(['paragraph', 'guarded'])
  })

  it('keeps a snapshot it cannot read as it is', () => {
    expect(putSnapshotContent('not a snapshot', (doc) => doc)).toBe('not a snapshot')
    expect(putSnapshotContent('{broken|tags', (doc) => doc)).toBe('{broken|tags')
  })
})

describe('what a mention can point at', () => {
  const pages = [{ id: 'p1', title: 'The Gilded Inn' }, { id: 'p2', title: '' }] as Resource[]
  const maps = [
    { id: 'm1', title: 'Harbour', is_visible: true, markers: [{ id: 'k1', title: 'Gilded Gate', is_visible: true }, { id: 'k2', title: 'Smugglers Den', is_visible: false }] },
    { id: 'm2', title: 'Undercroft', is_visible: false, markers: [{ id: 'k3', title: 'Crypt', is_visible: true }] }
  ] as unknown as CampaignMap[]

  it('shows a player only the visible maps and their visible pins, and the dungeon master everything', () => {
    const shown = getShownMaps(maps, false)
    expect(shown.map((map) => map.id)).toEqual(['m1'])
    expect(shown[0].markers.map((pin) => pin.id)).toEqual(['k1'])
    expect(getShownMaps(maps, true)).toBe(maps)
  })

  it('offers the pages and pins whose name holds the words, as the links they are written with', () => {
    const found = getMentionTargets('gilded', pages, maps, ['page', 'pin'])

    expect(found.map((one) => getMentionLink(one))).toEqual(['[@The Gilded Inn](#page:p1)', '[@Gilded Gate](#pin:m1:k1)'])
    expect(found[1].note).toBe('Harbour')
  })

  it('writes a mention of a name that holds a bracket as a link that reads back to the same target', () => {
    const html = marked.parseInline(getMentionLink({ label: 'Vault ] sealed [', href: '#page:p9' })) as string

    expect(html).toBe('<a href="#page:p9">@Vault ] sealed [</a>')
  })

  it('offers only the kinds asked for, and names a page without a title Untitled', () => {
    expect(getMentionTargets('', pages, maps, ['page', 'map']).map((one) => `${one.kind} ${one.label}`)).toEqual(['page The Gilded Inn', 'page Untitled', 'map Harbour', 'map Undercroft'])
    expect(getMentionTargets('nowhere', pages, maps, ['page', 'map', 'pin'])).toEqual([])
  })
})
