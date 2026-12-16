import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const read = (name: string) => readFileSync(resolve(root, name), 'utf8')

type Attrs = Record<string, string>

const braced = (text: string, from: number) => {
  let depth = 0
  let at = from
  while (at < text.length) {
    if (text[at] === '{') depth += 1
    else if (text[at] === '}') {
      depth -= 1
      if (depth === 0) return at + 1
    }
    at += 1
  }
  return at
}

const attributes = (text: string): Attrs => {
  const attrs: Attrs = {}
  let at = 0
  while (at < text.length) {
    while (at < text.length && /\s/.test(text[at])) at += 1
    if (at >= text.length) break
    if (text[at] === '/') {
      at += 1
      continue
    }
    if (text[at] === '{') {
      const end = braced(text, at)
      attrs[text.slice(at + 1, end - 1).trim().replace(/^\.\.\./, '')] = text.slice(at, end)
      at = end
      continue
    }
    let nameEnd = at
    while (nameEnd < text.length && !/[\s=]/.test(text[nameEnd])) nameEnd += 1
    const name = text.slice(at, nameEnd)
    at = nameEnd
    if (text[at] !== '=') {
      attrs[name] = ''
      continue
    }
    at += 1
    if (text[at] === '"' || text[at] === "'") {
      const quote = text[at]
      const start = at + 1
      at = text.indexOf(quote, start)
      attrs[name] = text.slice(start, at)
      at += 1
      continue
    }
    if (text[at] === '{') {
      const end = braced(text, at)
      attrs[name] = text.slice(at, end)
      at = end
      continue
    }
    let valueEnd = at
    while (valueEnd < text.length && !/\s/.test(text[valueEnd])) valueEnd += 1
    attrs[name] = text.slice(at, valueEnd)
    at = valueEnd
  }
  return attrs
}

const tagged = (source: string, tag: string): Attrs[] => {
  const found: Attrs[] = []
  let at = source.indexOf(`<${tag}`)
  while (at !== -1) {
    let depth = 0
    let end = at
    while (end < source.length) {
      const ch = source[end]
      if (ch === '{') depth += 1
      else if (ch === '}') depth -= 1
      else if (ch === '>' && depth === 0) break
      end += 1
    }
    found.push(attributes(source.slice(at + tag.length + 1, end)))
    at = source.indexOf(`<${tag}`, end)
  }
  return found
}

const region = (source: string, open: string, close: string) => {
  const start = source.indexOf(open)
  expect(start, `${open} is gone`).toBeGreaterThan(-1)
  const end = source.indexOf(close, start)
  expect(end, `${close} is gone`).toBeGreaterThan(-1)
  return source.slice(start + open.length, end)
}

const sigil = read('src/components/ui/Sigil.svelte')
const style = sigil.slice(sigil.indexOf('<style>'), sigil.indexOf('</style>'))
const markup = sigil.slice(sigil.lastIndexOf('</script>'), sigil.indexOf('<style>'))
const values = (prop: string) => {
  const line = new RegExp(`${prop}\\?:\\s*([^\\n]+)`).exec(sigil)?.[1] ?? ''
  return [...line.matchAll(/'([^']+)'/g)].map((m) => m[1])
}
const tones = values('tone')
const sizes = values('size')
const fallback = (prop: string) => new RegExp(`${prop}\\s*=\\s*'([^']+)'`).exec(sigil.slice(0, sigil.indexOf('}: {')))?.[1]

const sigilGlyphs = (source: string): string[] =>
  (source.match(/<Sigil[\s\S]*?<\/Sigil>/g) ?? []).flatMap((block) => [...block.matchAll(/<Glyph name="([^"]+)"/g)].map((match) => match[1]))

const bar: [string, string, number][] = [
  ['the frame handles', region(read('src/components/Frame.svelte'), '<header class="dnd-shell-bar">', '</header>'), 5]
]

describe('no bar call site decides the sigil design', () => {
  for (const [where, source, count] of bar) {
    const found = tagged(source, 'Sigil')

    it(`${where} still holds ${count} sigils`, () => {
      expect(found.length).toBe(count)
    })

    it(`${where} pass no tone`, () => {
      expect(found.filter((attrs) => 'tone' in attrs)).toEqual([])
    })

    it(`${where} carry nothing but the title, the size, the pressed state and the handler`, () => {
      for (const attrs of found) {
        expect(Object.keys(attrs).filter((name) => !['title', 'size', 'active', 'disabled', 'onclick'].includes(name))).toEqual([])
        expect(attrs.size).toBe('sm')
        expect(attrs.title).toBeTruthy()
      }
    })

    it(`${where} differ by their glyph alone`, () => {
      const glyphs = sigilGlyphs(source)
      expect(glyphs.length).toBe(count)
      expect(new Set(glyphs).size).toBe(count)
    })
  }

  it('leaves every bar sigil the one tone and size', () => {
    const drawn = bar.flatMap(([, source]) => tagged(source, 'Sigil')).map((attrs) => ({
      tone: attrs.tone ?? fallback('tone'),
      size: attrs.size
    }))

    expect(drawn.length).toBe(5)
    expect([...new Set(drawn.map((one) => JSON.stringify(one)))]).toEqual([
      JSON.stringify({ tone: 'metal', size: 'sm' })
    ])
  })

  it('names every tool the bar draws', () => {
    const glyphs = bar.flatMap(([, source]) => sigilGlyphs(source))
    expect(glyphs).toEqual(['menu', 'back', 'forward', 'search', 'chat'])
  })
})

describe('the sigil is the round glyph button', () => {
  it('defaults to metal, so the design is decided in the component', () => {
    expect(fallback('tone')).toBe('metal')
    expect(tones).toContain('metal')
    expect(sizes).toEqual(['sm', 'md', 'lg'])
  })

  it('styles no class the markup cannot carry', () => {
    const worn = new Set<string>(['dnd-sigil'])
    for (const [, list] of markup.matchAll(/class="([^"]*)"/g)) {
      for (const token of list.split(/\s+/).filter(Boolean)) {
        const template = /^([\w-]+)\{(\w+)\}$/.exec(token)
        if (!template) {
          worn.add(token)
          continue
        }
        for (const value of template[2] === 'tone' ? tones : sizes) worn.add(`${template[1]}${value}`)
      }
    }
    for (const [, name] of markup.matchAll(/class:([\w-]+)/g)) worn.add(name)

    const styled = new Set([...style.matchAll(/\.(dnd-sigil[\w-]*)/g)].map((m) => m[1]))
    expect([...styled].filter((name) => !worn.has(name))).toEqual([])
  })

  it('reads hover, pressed, focus and disabled off the sigil alone', () => {
    const scoped = style
      .split('}')
      .map((chunk) => chunk.split('{')[0].trim())
      .filter((selector) => /:hover|:active|:focus|:disabled/.test(selector))
    expect(scoped.length).toBeGreaterThanOrEqual(4)
    for (const selector of scoped) {
      for (const name of [...tones, ...sizes]) {
        expect(selector, `${selector} reads differently per ${name}`).not.toContain(`dnd-sigil-${name}`)
      }
    }
  })
})

describe('the glyph buttons outside the bar', () => {
  it('the dialog close is an IconBtn with no frame', () => {
    const source = read('src/components/BaseDialog.svelte')
    expect(tagged(source, 'Sigil').find((attrs) => attrs.title === 'Close dialog')).toBeUndefined()
    const found = tagged(source, 'IconBtn').find((attrs) => attrs.title === 'Close dialog')
    expect(found, 'Close dialog is gone').toBeDefined()
    expect({ tone: found?.tone, frame: found?.frame }).toEqual({ tone: 'bane', frame: undefined })
  })

  it('the chat send is a plain gold icon button', () => {
    const found = tagged(read('src/components/chat/Chat.svelte'), 'IconBtn').find((attrs) => attrs.title === 'Send')
    expect(found, 'Send is gone').toBeDefined()
    expect({ tone: found?.tone, frame: found?.frame }).toEqual({ tone: 'metal', frame: undefined })
  })
})
