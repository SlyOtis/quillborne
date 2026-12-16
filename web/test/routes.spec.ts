import { describe, it, vi, expect } from 'vitest'

vi.hoisted(() => {
  ;(globalThis as any).window = { location: { pathname: '/', search: '', origin: 'http://localhost' } }
})

import { resolveRoute } from '../node_modules/sly-svelte-location-router/dist/router.js'

const page = () => async () => ({ default: {} })

const routes: any = {
  '/': '/main',
  '/main': { name: 'main', component: page() },
  '/login': '/main',
  '/signup': '/main',
  '/main/create/character': { name: 'character-create', component: page() },
  '/main/create/character/class': { name: 'character-class', component: page() },
  '/main/create/character/race': { name: 'character-race', component: page() },
  '/sources/:kind/:id': { name: 'source-view', component: page() },
  '/main/create/campaign': { name: 'campaign-create', component: page() },
  '/character/:id': { name: 'character-view', component: page() },
  '/user': { name: 'user', component: page() },
  '/campaign/:id': { name: 'campaign-view', component: page() },
  '/main/campaign/:id': { name: 'main-campaign-view', component: page() },
  '/main/vehicles': { name: 'vehicles-list', component: page() },
  '/main/campaign/:id/vehicles': { name: 'campaign-vehicles', component: page() },
  '/main/vehicles/:id': { name: 'vehicle-view', component: page() },
  '/main/vehicles/:id/design': { name: 'vehicle-design', component: page() },
  '/main/vehicles/:id/crew': { name: 'vehicle-crew', component: page() },
  '/main/monsters': { name: 'monsters-list', component: page() },
  '/main/monsters/new': { name: 'monster-new', component: page() },
  '/main/monsters/:id': { name: 'monster-view', component: page() },
  '/main/monsters/:id/build': { name: 'monster-build', component: page() }
}

describe('every route the app can reach resolves to its own page', () => {
  for (const [path, want] of [
    ['/main', 'main'],
    ['/login', 'main'],
    ['/signup', 'main'],
    ['/user', 'user'],
    ['/character/GBrry3iBrlac8Pdb1n6e', 'character-view'],
    ['/campaign/abc123', 'campaign-view'],
    ['/main/create/character', 'character-create'],
    ['/main/create/character/class', 'character-class'],
    ['/main/create/character/race', 'character-race'],
    ['/sources/classes/fighter', 'source-view'],
    ['/sources/races/tiefling', 'source-view'],
    ['/main/vehicles', 'vehicles-list'],
    ['/main/vehicles/0c6f1d2e-0000-4000-8000-000000000001', 'vehicle-view'],
    ['/main/vehicles/0c6f1d2e-0000-4000-8000-000000000001/design', 'vehicle-design'],
    ['/main/vehicles/0c6f1d2e-0000-4000-8000-000000000001/crew', 'vehicle-crew'],
    ['/main/campaign/abc123/vehicles', 'campaign-vehicles'],
    ['/main/campaign/abc123', 'main-campaign-view'],
    ['/main/monsters', 'monsters-list'],
    ['/main/monsters/0c6f1d2e-0000-4000-8000-000000000002', 'monster-view'],
    ['/main/monsters/new', 'monster-new'],
    ['/main/monsters/0c6f1d2e-0000-4000-8000-000000000002/build', 'monster-build']
  ] as const) {
    it(`${path} resolves to ${want}`, () => {
      const found = resolveRoute(path.split('/').filter(Boolean), routes)
      expect({ name: found.matched?.name, remaining: found.remaining }).toEqual({ name: want, remaining: [] })
    })
  }

  it('the root redirects to the hearth', () => {
    expect(resolveRoute([], routes).matched?.name).toBe('main')
  })
})

describe('character status', () => {
  it('marks a character with an unknown race as a draft', async () => {
    const { getCharacterStatus } = await import('../src/lib/api')
    const doc: any = {
      character: { info: { name: 'Testy', class: { name: 'Cleric' }, race: { name: 'Unknown' } } }
    }
    expect(getCharacterStatus(doc.character)).toBe('draft')
  })

  it('marks a fully configured character as ready', async () => {
    const { getCharacterStatus } = await import('../src/lib/api')
    const doc: any = {
      character: { info: { name: 'Fatty', class: { name: 'Gunslinger' }, race: { name: 'Human' } } }
    }
    expect(getCharacterStatus(doc.character)).toBe('ready')
  })

  it('marks a nameless character as a draft', async () => {
    const { getCharacterStatus } = await import('../src/lib/api')
    const doc: any = {
      character: { info: { name: '  ', class: { name: 'Rogue' }, race: { name: 'Elf' } } }
    }
    expect(getCharacterStatus(doc.character)).toBe('draft')
  })
})
describe('a query written on the page it is on leaves the page mounted', async () => {
  const { parse } = await import('svelte/compiler')
  const writer = (await import('../src/lib/navigation.ts?raw')).default
  const surfaces = [
    ['MainMenu', (await import('../src/components/MainMenu.svelte?raw')).default],
    ['MenuPanel', (await import('../src/components/MenuPanel.svelte?raw')).default],
    ['Chat', (await import('../src/components/chat/Chat.svelte?raw')).default],
    ['InventoryTab', (await import('../src/components/character_sheet/main_tabs/InventoryTab.svelte?raw')).default],
    ['FeaturesTab', (await import('../src/components/character_sheet/main_tabs/FeaturesTab.svelte?raw')).default],
    ['ActionsTab', (await import('../src/components/character_sheet/main_tabs/ActionsTab.svelte?raw')).default],
    ['SpellsTab', (await import('../src/components/character_sheet/main_tabs/SpellsTab.svelte?raw')).default],
    ['ResourceRoll', (await import('../src/components/campaign/ResourceRoll.svelte?raw')).default],
    ['CampaignMaps', (await import('../src/components/campaign/CampaignMaps.svelte?raw')).default],
    ['CampaignEncounter', (await import('../src/components/campaign/CampaignEncounter.svelte?raw')).default],
    ['ComponentBrowser', (await import('../src/components/vehicle/ComponentBrowser.svelte?raw')).default],
    ['CrewPerks', (await import('../src/components/vehicle/CrewPerks.svelte?raw')).default],
    ['CharacterPage', (await import('../src/pages/CharacterPage.svelte?raw')).default],
    ['CampaignPage', (await import('../src/pages/CampaignPage.svelte?raw')).default],
    ['CampaignsPage', (await import('../src/pages/CampaignsPage.svelte?raw')).default],
    ['SpellsPage', (await import('../src/pages/SpellsPage.svelte?raw')).default],
    ['MonstersPage', (await import('../src/pages/MonstersPage.svelte?raw')).default],
    ['ScribePage', (await import('../src/pages/ScribePage.svelte?raw')).default],
    ['VehiclesPage', (await import('../src/pages/VehiclesPage.svelte?raw')).default],
    ['ItemListPage', (await import('../src/pages/resource/ItemListPage.svelte?raw')).default],
    ['PlaceListPage', (await import('../src/pages/resource/PlaceListPage.svelte?raw')).default]
  ] as const

  const getNodes = (root: unknown, match: (node: any) => boolean): any[] => {
    const found: any[] = []
    const seen = new Set<unknown>()
    const visit = (value: unknown) => {
      if (!value || typeof value !== 'object' || seen.has(value)) return
      seen.add(value)
      if (Array.isArray(value)) return value.forEach(visit)
      const node = value as any
      if (typeof node.type === 'string' && match(node)) found.push(node)
      Object.values(node).forEach(visit)
    }
    visit(root)
    return found
  }

  const isCall = (node: any, object: string | null, name: string) =>
    node.type === 'CallExpression' &&
    (object === null
      ? node.callee.type === 'Identifier' && node.callee.name === name
      : node.callee.type === 'MemberExpression' && node.callee.object.name === object && node.callee.property.name === name)

  const module = parse(`<script lang="ts">${writer}</script>`, { modern: true }).instance

  it('putQuery writes the address through history and never navigate', () => {
    const found = getNodes(module, (node) => node.type === 'FunctionDeclaration' && node.id?.name === 'putQuery')
    expect(found).toHaveLength(1)
    expect(getNodes(found[0], (node) => isCall(node, 'history', 'replaceState'))).toHaveLength(1)
    expect(getNodes(found[0], (node) => isCall(node, 'history', 'pushState'))).toHaveLength(1)
    expect(getNodes(found[0], (node) => isCall(node, null, 'navigate'))).toEqual([])
  })

  for (const [name, source] of surfaces) {
    const root = parse(source, { modern: true })

    it(`${name} writes its query through putQuery alone`, () => {
      expect(getNodes(root, (node) => isCall(node, null, 'putQuery')).length).toBeGreaterThan(0)
      expect(getNodes(root, (node) => isCall(node, 'history', 'replaceState') || isCall(node, 'history', 'pushState'))).toEqual([])
    })

    it(`${name} reads its query from the query store, not the router's stale search`, () => {
      const stale = getNodes(
        root,
        (node) => node.type === 'MemberExpression' && (node.object.name === '$resolvedRoute' || node.object.name === 'location') && node.property.name === 'search'
      )
      expect(stale).toEqual([])
    })
  }
})
