import { marDocumentFromJson, type MarBlockGuard, type MarDocument, type MarGuardedBlock } from '@nimling/marblocks/core'
import type { SlashMenu } from '@nimling/marblocks/svelte'
import { deleteResourceHidden, getResourceHidden, postResourceHidden, putResourceHidden } from '$lib/api'
import type { CampaignMap, Guard } from '$lib/api/types'
import type { Resource } from '$lib/resources'
import { getContext, setContext } from 'svelte'

export interface Marks {
  bold?: boolean
  italic?: boolean
  code?: boolean
  strike?: boolean
  link?: string
}

/** One piece of a text block: a marked run, a mention pill or a line break. */
export type Run =
  | { text: string; marks?: Marks }
  | { ref: 'mention'; mark: '@' | '#'; label: string; id?: string }
  | { ref: 'break' }

export type Inline = Run[]

const CODE = /`([^`\n]+)`/y
const LINK = /\[([^\]\n]+)\]\(([^)\s]+)\)/y
const MENTION = /([@#])([\p{L}\p{N}_-]+)/uy
const BOLD = /(\*\*|__)(?=\S)([^\n]*?\S)\1/y
const STRIKE = /~~(?=\S)([^\n]*?\S)~~/y
const STAR = /\*(?=[^\s*])([^*\n]*[^\s*])\*/y
const UNDER = /_(?=[^\s_])([^_\n]*[^\s_])_/y

function isWord(char: string | undefined): boolean {
  return !!char && /[\p{L}\p{N}]/u.test(char)
}

function withMarks(text: string, marks: Marks): Run {
  const held: Marks = {}
  if (marks.bold) held.bold = true
  if (marks.italic) held.italic = true
  if (marks.code) held.code = true
  if (marks.strike) held.strike = true
  if (marks.link) held.link = marks.link
  return Object.keys(held).length > 0 ? { text, marks: held } : { text }
}

function sameMarks(one: Marks | undefined, two: Marks | undefined): boolean {
  const a = one ?? {}
  const b = two ?? {}
  return !!a.bold === !!b.bold && !!a.italic === !!b.italic && !!a.code === !!b.code && !!a.strike === !!b.strike && (a.link ?? '') === (b.link ?? '')
}

function readInline(text: string, marks: Marks, out: Inline): void {
  let at = 0
  let plain = ''
  const flush = () => {
    if (plain) out.push(withMarks(plain, marks))
    plain = ''
  }
  const match = (pattern: RegExp): RegExpExecArray | null => {
    pattern.lastIndex = at
    return pattern.exec(text)
  }

  while (at < text.length) {
    const char = text[at]
    const before = at > 0 ? text[at - 1] : undefined

    if (char === '\n') {
      flush()
      out.push({ ref: 'break' })
      at += 1
      continue
    }

    if (char === '`' && !marks.code) {
      const hit = match(CODE)
      if (hit) {
        flush()
        out.push(withMarks(hit[1], { ...marks, code: true }))
        at += hit[0].length
        continue
      }
    }

    if (char === '[' && !marks.code) {
      const hit = match(LINK)
      if (hit) {
        flush()
        const sigil = /^([@#])(\S.*)$/.exec(hit[1])
        if (sigil && !marks.link) {
          out.push({ ref: 'mention', mark: sigil[1] as '@' | '#', label: sigil[2].trim(), id: hit[2] })
        } else {
          readInline(hit[1], { ...marks, link: hit[2] }, out)
        }
        at += hit[0].length
        continue
      }
    }

    if ((char === '@' || char === '#') && !marks.code && (before === undefined || /\s/.test(before))) {
      const hit = match(MENTION)
      if (hit) {
        flush()
        out.push({ ref: 'mention', mark: hit[1] as '@' | '#', label: hit[2] })
        at += hit[0].length
        continue
      }
    }

    if (!marks.code) {
      if ((char === '*' || char === '_') && text[at + 1] === char && !marks.bold && (char === '*' || !isWord(before))) {
        const hit = match(BOLD)
        if (hit && (char === '*' || !isWord(text[at + hit[0].length]))) {
          flush()
          readInline(hit[2], { ...marks, bold: true }, out)
          at += hit[0].length
          continue
        }
      }
      if (char === '~' && text[at + 1] === '~' && !marks.strike) {
        const hit = match(STRIKE)
        if (hit) {
          flush()
          readInline(hit[1], { ...marks, strike: true }, out)
          at += hit[0].length
          continue
        }
      }
      if (char === '*' && !marks.italic) {
        const hit = match(STAR)
        if (hit) {
          flush()
          readInline(hit[1], { ...marks, italic: true }, out)
          at += hit[0].length
          continue
        }
      }
      if (char === '_' && !marks.italic && !isWord(before)) {
        const hit = match(UNDER)
        if (hit && !isWord(text[at + hit[0].length])) {
          flush()
          readInline(hit[1], { ...marks, italic: true }, out)
          at += hit[0].length
          continue
        }
      }
    }

    plain += char
    at += 1
  }

  flush()
}

/** Adjacent runs that carry the same marks, joined into one. */
export function getMergedInline(inline: Inline): Inline {
  const out: Inline = []
  for (const run of inline) {
    const last = out[out.length - 1]
    if (last && 'text' in last && 'text' in run && sameMarks(last.marks, run.marks)) {
      out[out.length - 1] = { ...last, text: last.text + run.text }
      continue
    }
    if ('text' in run && run.text === '') continue
    out.push(run)
  }
  return out
}

/** The runs a block's markdown text is made of: marks, mention pills and breaks. */
export function getInline(text: string): Inline {
  const out: Inline = []
  readInline(text, {}, out)
  return getMergedInline(out)
}

const DROPPED = ['script', 'style', 'iframe', 'object', 'embed', 'link', 'meta', 'base', 'form']

/**
 * Markup written into an html block with every way of running code stripped:
 * the tags that load or run it, the on attributes, and the javascript urls.
 * Needs a document to parse against, so anywhere without one gets nothing.
 */
export function getSafeHtml(markup: string): string {
  if (typeof DOMParser === 'undefined') return ''
  const parsed = new DOMParser().parseFromString(markup, 'text/html')

  for (const name of DROPPED) parsed.querySelectorAll(name).forEach((node) => node.remove())

  parsed.body.querySelectorAll('*').forEach((node) => {
    for (const attribute of [...node.attributes]) {
      const key = attribute.name.toLowerCase()
      const value = attribute.value.trim().toLowerCase().replace(/\s/g, '')
      if (key.startsWith('on') || (['href', 'src', 'xlink:href', 'action', 'formaction'].includes(key) && /^(javascript|data|vbscript):/.test(value))) {
        node.removeAttribute(attribute.name)
      }
    }
  })

  return parsed.body.innerHTML
}

/** The blocks the slash menu offers, the package's own set narrowed to what this app hosts and joined by the file and the map. */
export const slashCommands: SlashMenu = {
  include: [
    'Text', 'Heading 1', 'Heading 2', 'Heading 3', 'Heading 4', 'Bulleted list', 'Numbered list', 'Task list', 'Quote',
    'Code block', 'Mermaid diagram', 'HTML', 'Divider', 'Table', 'Columns', 'Toggle', 'Callout', 'Poll', 'Image', 'Video',
    'PDF', 'Bookmark', 'Embed', 'Table of contents', 'Legend', 'Page'
  ],
  add: [
    { title: 'File', kind: 'file', icon: 'file', description: 'Attach a file', keywords: ['file', 'attachment', 'upload'] },
    { title: 'Map', kind: 'map', icon: 'map', description: 'A map from an address, or a stored picture', keywords: ['map', 'location', 'place', 'address'] }
  ]
}

/** Makes the poll a poll block answers to; its question, its choices and its votes are kept on the block. */
export async function createPoll(): Promise<{ id: string }> {
  return { id: crypto.randomUUID() }
}

/** A campaign's guards as the block menu offers them, by name. */
export function getGuardOptions(guards: Guard[]): MarBlockGuard[] {
  return guards.map((guard) => ({ id: guard.id, label: guard.name, description: guard.description || undefined }))
}

/** The content and the guard of a page's guarded block, or null when the reader holds no claim on it and must see no trace of it. */
export async function getGuardedBlock(pageId: string, block: string): Promise<MarGuardedBlock | null> {
  const hidden = await getResourceHidden(pageId, block)
  if (!hidden?.guard) return null
  return { guard: getGuardOptions([hidden.guard])[0], content: hidden.content as MarDocument }
}

/** Keeps blocks hidden behind a guard under the page by the id of the guarded block that takes their place. */
export async function postGuardedBlock(pageId: string, block: string, guard: MarBlockGuard, content: MarDocument): Promise<boolean> {
  await postResourceHidden(pageId, { block, guard_id: guard.id, content })
  return true
}

/** Moves a guarded block the page keeps behind another guard. */
export async function putGuardedBlock(pageId: string, block: string, guard: MarBlockGuard, content: MarDocument): Promise<void> {
  await putResourceHidden(pageId, block, { guard_id: guard.id, content })
}

/** Hands back the content of a guarded block and deletes its row, so the blocks return to the page. */
export async function deleteGuardedBlock(pageId: string, block: string): Promise<MarDocument | null> {
  const hidden = await getResourceHidden(pageId, block)
  if (!hidden) return null
  await deleteResourceHidden(pageId, block)
  return hidden.content as MarDocument
}

/** Rewrites the page held in a snapshot of the page shell, the page as json and its tags after the last bar, so a step back never brings hidden blocks back; a snapshot it cannot read is kept as it is. */
export function putSnapshotContent(snapshot: string, change: (doc: MarDocument) => MarDocument): string {
  const cut = snapshot.lastIndexOf('|')
  if (cut < 0) return snapshot
  try {
    const one = JSON.parse(snapshot.slice(0, cut)) as Record<string, unknown>
    if (typeof one.content !== 'string') return snapshot
    return JSON.stringify({ ...one, content: JSON.stringify(change(marDocumentFromJson(one.content))) }) + snapshot.slice(cut)
  } catch {
    return snapshot
  }
}

/** What a page hands the blocks drawn in it: whether the reader may write the page, and how a block's change is saved with it. */
export interface BlockHost {
  readonly writable: boolean
  write: (content: string) => void
}

const BLOCK_HOST = Symbol('block-host')

export function setBlockHost(host: BlockHost) {
  setContext(BLOCK_HOST, host)
}

export function getBlockHost(): BlockHost | undefined {
  return getContext<BlockHost | undefined>(BLOCK_HOST)
}

/** The maps a player may see, each holding only its visible pins; the dungeon master sees all. */
export function getShownMaps(maps: CampaignMap[], dm: boolean): CampaignMap[] {
  return dm ? maps : maps.filter((map) => map.is_visible).map((map) => ({ ...map, markers: map.markers.filter((pin) => pin.is_visible) }))
}

export type MentionKind = 'page' | 'map' | 'pin'

/** A thing a mention can point at: a page, a map or a pin on one, with the link fragment it is written with. */
export interface MentionTarget {
  kind: MentionKind
  id: string
  label: string
  /** Where it lives: Scribe, Map, or the map a pin is on. */
  note: string
  href: string
}

/** The pages, maps and pins of the kinds asked for whose name holds the words, pages first. */
export function getMentionTargets(words: string, pages: Resource[], maps: CampaignMap[], kinds: MentionKind[]): MentionTarget[] {
  const wanted = words.toLowerCase()
  const named = (label: string) => label.toLowerCase().includes(wanted)
  const all: MentionTarget[] = [
    ...pages.map((page) => ({ kind: 'page' as const, id: page.id, label: page.title || 'Untitled', note: 'Scribe', href: `#page:${page.id}` })),
    ...maps.map((map) => ({ kind: 'map' as const, id: map.id, label: map.title, note: 'Map', href: `#map:${map.id}` })),
    ...maps.flatMap((map) => map.markers.map((pin) => ({ kind: 'pin' as const, id: pin.id, label: pin.title, note: map.title, href: `#pin:${map.id}:${pin.id}` })))
  ]
  return all.filter((one) => kinds.includes(one.kind) && named(one.label))
}

/** The markdown a mention of the target is written as, its brackets escaped so the name reads back whole. */
export function getMentionLink(target: Pick<MentionTarget, 'label' | 'href'>): string {
  return `[@${target.label.replace(/[\\[\]]/g, '\\$&')}](${target.href})`
}
