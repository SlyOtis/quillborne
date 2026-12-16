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

import { getSlug, putHash, putQuery, query } from './navigation'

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
