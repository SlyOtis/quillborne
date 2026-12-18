import { describe, expect, it, vi } from 'vitest'
import { get, writable } from 'svelte/store'

const browser = vi.hoisted(() => {
  const address = { pathname: '/main/monsters', search: '', hash: '' }
  const entries: string[] = ['/main/monsters']
  const go = (url: string) => {
    const at = new URL(url, 'http://localhost')
    address.pathname = at.pathname
    address.search = at.search
    address.hash = at.hash
  }
  const history = {
    state: null,
    pushState: (_: unknown, __: string, url: string) => {
      entries.push(url)
      go(url)
    },
    replaceState: (_: unknown, __: string, url: string) => {
      entries[entries.length - 1] = url
      go(url)
    }
  }
  Object.assign(globalThis, { location: address, history })
  return { address, entries }
})

vi.mock('sly-svelte-location-router', () => ({ resolvedRoute: writable({ path: '/main/monsters', segments: [], search: '' }) }))

import { getQueryTerms, getRouteCrumbs, getSlug, putHash, putQuery, putQueryTerm, query } from './navigation'

describe('the address', () => {
  it('replaces the entry for a search and pushes one for a layout, and the query store follows', () => {
    putQuery({ q: 'goblin' })
    expect(browser.entries).toEqual(['/main/monsters?q=goblin'])
    putQuery({ layout: 'tree' }, 'push')
    expect(browser.entries).toEqual(['/main/monsters?q=goblin', '/main/monsters?q=goblin&layout=tree'])
    expect(get(query).get('layout')).toBe('tree')
    putQuery({ q: null })
    expect(browser.entries.at(-1)).toBe('/main/monsters?layout=tree')
    expect(get(query).has('q')).toBe(false)
  })

  it('writes nothing when the query already holds the change', () => {
    const before = [...browser.entries]
    putQuery({ layout: 'tree' }, 'push')
    expect(browser.entries).toEqual(before)
  })

  it('keeps the mark on a replace and drops it on a push', () => {
    putHash('party')
    expect(browser.entries.at(-1)).toBe('/main/monsters?layout=tree#party')
    putQuery({ type: 'aberration' })
    expect(browser.entries.at(-1)).toBe('/main/monsters?layout=tree&type=aberration#party')
    putQuery({ sort: 'challenge' }, 'push')
    expect(browser.entries.at(-1)).toBe('/main/monsters?layout=tree&type=aberration&sort=challenge')
  })

  it('names a section by a readable slug of its title', () => {
    expect(getSlug('Party')).toBe('party')
    expect(getSlug('Slots per level')).toBe('slots-per-level')
  })

  it('folds accents, marks and edges out of the slug', () => {
    expect(getSlug('  Élan & Rúnes: the Dragon!  ')).toBe('elan-runes-the-dragon')
    expect(getSlug('???')).toBe('')
  })
})

describe('a tab narrowed by its short-hand terms', () => {
  it('reads the chosen terms of its own key from the comma list, trimmed', () => {
    const params = new URLSearchParams('actionTerm=Rare, Attack&spellTerm=Ritual')
    expect(getQueryTerms(params, 'actionTerm')).toEqual(['Rare', 'Attack'])
    expect(getQueryTerms(params, 'spellTerm')).toEqual(['Ritual'])
  })

  it('reads no term from a missing key or a list of empty entries', () => {
    expect(getQueryTerms(new URLSearchParams('layout=tree'), 'featureTerm')).toEqual([])
    expect(getQueryTerms(new URLSearchParams('featureTerm=,%20,'), 'featureTerm')).toEqual([])
  })

  it('adds a chosen term after the held ones and takes it out when chosen again, each as a new entry', () => {
    history.replaceState(null, '', '/main/character/c-1?layout=tree')
    const before = browser.entries.length
    putQueryTerm('actionTerm', 'Rare')
    putQueryTerm('actionTerm', 'Always prepared')
    expect(browser.entries.at(-1)).toBe('/main/character/c-1?layout=tree&actionTerm=Rare%2CAlways+prepared')
    expect(getQueryTerms(get(query), 'actionTerm')).toEqual(['Rare', 'Always prepared'])
    putQueryTerm('actionTerm', 'Rare')
    expect(browser.entries.at(-1)).toBe('/main/character/c-1?layout=tree&actionTerm=Always+prepared')
    expect(browser.entries.length).toBe(before + 3)
  })

  it('clears the key from the address when its last term is taken out', () => {
    history.replaceState(null, '', '/main/character/c-1?featureTerm=Passive&layout=tree')
    putQueryTerm('featureTerm', 'Passive')
    expect(browser.entries.at(-1)).toBe('/main/character/c-1?layout=tree')
    expect(get(query).has('featureTerm')).toBe(false)
  })

  it('keeps a comma inside a term whole across the list', () => {
    history.replaceState(null, '', '/main/character/c-1')
    putQueryTerm('spellTerm', 'V, S, M')
    putQueryTerm('spellTerm', 'Druid')
    expect(getQueryTerms(get(query), 'spellTerm')).toEqual(['V, S, M', 'Druid'])
    putQueryTerm('spellTerm', 'V, S, M')
    expect(getQueryTerms(get(query), 'spellTerm')).toEqual(['Druid'])
  })
})

describe('the trail a route sits under', () => {
  const campaigns = [{ id: 'camp-1', name: 'Age of Threads' }]

  it('names the section above a record and the campaign and roll above a kept record', () => {
    expect(getRouteCrumbs('/main/spells/guidance', campaigns)).toEqual([{ id: '/main/spells', title: 'Spells' }])
    expect(getRouteCrumbs('/main/campaign/camp-1/places/p-1', campaigns)).toEqual([
      { id: '/main/campaigns', title: 'Campaigns' },
      { id: '/main/campaign/camp-1', title: 'Age of Threads' },
      { id: '/main/campaign/camp-1/places', title: 'Places' }
    ])
  })

  it('leaves a section page and the hearth without steps above them', () => {
    expect(getRouteCrumbs('/main/spells', campaigns)).toEqual([])
    expect(getRouteCrumbs('/main', campaigns)).toEqual([])
  })
})
