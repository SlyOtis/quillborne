import { describe, expect, it } from 'vitest'
import { parse } from 'svelte/compiler'
import source from './CharacterPage.svelte?raw'

type Node = Record<string, unknown>

const page = parse(source, { modern: true })

function getNodes(root: unknown, match: (node: Node) => boolean): Node[] {
  const found: Node[] = []
  const seen = new Set<unknown>()

  const visit = (value: unknown) => {
    if (!value || typeof value !== 'object') return
    if (seen.has(value)) return
    seen.add(value)

    if (Array.isArray(value)) {
      value.forEach((entry) => visit(entry))
      return
    }

    const node = value as Node
    if (typeof node.type === 'string' && match(node)) found.push(node)
    Object.values(node).forEach((entry) => visit(entry))
  }

  visit(root)
  return found
}

function getStrings(root: unknown): string[] {
  const strings: string[] = []
  const seen = new Set<unknown>()

  const visit = (value: unknown) => {
    if (typeof value === 'string') {
      strings.push(value)
      return
    }
    if (!value || typeof value !== 'object') return
    if (seen.has(value)) return
    seen.add(value)
    Object.values(value as Node).forEach((entry) => visit(entry))
  }

  visit(root)
  return strings
}

function getPart(value: unknown, key: string): unknown {
  const node = value as Node | null
  return node ? node[key] : null
}

function getName(value: unknown): string {
  const node = value as Node | null
  return node && typeof node.name === 'string' ? node.name : ''
}

function isSheet(node: Node, name: string): boolean {
  if (node.type !== 'RegularElement') return false
  if (!Array.isArray(node.attributes)) return false

  const classes = node.attributes.find((attribute) => getName(attribute) === 'class')
  return classes ? getStrings(getPart(classes, 'value')).includes(name) : false
}

describe('the sheet holds until the routed character loads', () => {
  it('starts with loaded false', () => {
    const declarations = getNodes(
      page.instance,
      (node) => node.type === 'VariableDeclarator' && getName(node.id) === 'loaded'
    )

    expect(declarations).toHaveLength(1)

    const init = declarations[0].init as Node
    expect(getName(init.callee)).toBe('$state')
    expect((init.arguments as Node[])[0].value).toBe(false)
  })

  it('renders no part of the sheet outside the loaded gate', () => {
    const gates = getNodes(
      page.fragment,
      (node) => node.type === 'IfBlock' && getName(node.test) === 'loaded'
    )

    expect(gates).toHaveLength(1)
    expect(gates[0].alternate).toBeNull()

    for (const name of ['sheet-crown', 'sheet-page']) {
      const all = getNodes(page.fragment, (node) => isSheet(node, name))
      expect(all.length).toBeGreaterThan(0)
      expect(getNodes(gates[0], (node) => isSheet(node, name))).toEqual(all)
    }
  })

  it('hands the page nav to the shell only once loaded', () => {
    const navs = getNodes(page.fragment, (node) => isSheet(node, 'sheet-nav'))
    expect(navs).toHaveLength(1)

    const snippets = getNodes(
      page.fragment,
      (node) => node.type === 'SnippetBlock' && getNodes(node, (inner) => inner === navs[0]).length === 1
    )
    expect(snippets.map((snippet) => getName(snippet.expression))).toEqual(['nav'])

    const bands = getNodes(page.fragment, (node) => node.type === 'Attribute' && node.name === 'band')
    expect(bands).toHaveLength(1)

    const handed = getPart(bands[0].value, 'expression') as Node
    expect(handed.type).toBe('ConditionalExpression')
    expect(getName(handed.test)).toBe('paged')
    expect(getName(handed.consequent)).toBe('nav')
    expect(getName(handed.alternate)).toBe('undefined')

    const declarations = getNodes(
      page.instance,
      (node) => node.type === 'VariableDeclarator' && getName(node.id) === 'paged'
    )
    expect(declarations).toHaveLength(1)

    let chain = ((declarations[0].init as Node).arguments as Node[])[0]
    while (chain.type === 'LogicalExpression') {
      expect(chain.operator).toBe('&&')
      chain = chain.left as Node
    }
    expect(getName(chain)).toBe('loaded')
  })

  it('reads the routed character on every open, from the guard or the api, behind no condition', () => {
    const reads = getNodes(
      page.instance,
      (node) =>
        node.type === 'CallExpression' &&
        getName(node.callee) === 'getCharacter'
    )

    expect(reads).toHaveLength(1)
    expect(getName((reads[0].arguments as Node[])[0])).toBe('characterId')

    const branches = getNodes(
      page.instance,
      (node) => node.type === 'IfStatement' || node.type === 'ConditionalExpression'
    )

    for (const branch of branches) {
      expect(getNodes(branch, (node) => node === reads[0])).toEqual([])
    }

    const handed = getNodes(
      page.instance,
      (node) => node.type === 'LogicalExpression' && node.operator === '??' && node.right === reads[0]
    )

    expect(handed).toHaveLength(1)
    expect(getName((handed[0].left as Node).callee as Node)).toBe('takeGuardRow')
  })

  it('opens the gate only when the read settles', () => {
    const assignments = getNodes(
      page.instance,
      (node) => node.type === 'AssignmentExpression' && getName(node.left) === 'loaded'
    )

    expect(assignments).toHaveLength(1)
    expect((assignments[0].right as Node).value).toBe(true)

    const settled = getNodes(
      page.instance,
      (node) =>
        node.type === 'CallExpression' &&
        getName(getPart(node.callee, 'property')) === 'finally' &&
        getNodes(node, (inner) => inner === assignments[0]).length === 1
    )

    expect(settled).toHaveLength(1)
  })
})

describe('the sheet finds its campaign once the profile is there', () => {
  it('derives the campaign from the profile store, not once in the load', () => {
    const asks = getNodes(page.instance, (node) => node.type === 'CallExpression' && getName(node.callee) === 'getCampaignId')
    expect(asks).toHaveLength(1)

    const derived = getNodes(
      page.instance,
      (node) =>
        node.type === 'VariableDeclarator' &&
        getName(getPart(node.init, 'callee')) === '$derived' &&
        getNodes(node, (inner) => inner === asks[0]).length === 1
    )
    expect(derived).toHaveLength(1)
    expect(getNodes(derived[0], (node) => node.type === 'Identifier' && node.name === '$userProfile').length).toBeGreaterThan(0)

    const mounts = getNodes(page.instance, (node) => node.type === 'CallExpression' && getName(node.callee) === 'onMount')
    expect(mounts).toHaveLength(1)
    expect(getNodes(mounts[0], (node) => node.type === 'CallExpression' && getName(node.callee) === 'getCampaign')).toEqual([])
  })

  it('reads the campaign through one call', () => {
    const reads = getNodes(page.instance, (node) => node.type === 'CallExpression' && getName(node.callee) === 'getCampaign')
    expect(reads).toHaveLength(1)
  })
})
