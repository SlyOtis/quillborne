import { get } from 'svelte/store'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Profile } from '../api/types'

const wire = vi.hoisted(() => {
  const values: Record<string, string> = {}
  const attributes: Record<string, string> = {}
  const meta: Record<string, string> = {}
  const root = {
    setAttribute: (name: string, value: string) => {
      attributes[name] = value
    }
  }

  ;(globalThis as any).localStorage = {
    getItem: (key: string) => values[key] ?? null,
    setItem: (key: string, value: string) => {
      values[key] = value
    },
    removeItem: (key: string) => {
      delete values[key]
    }
  }

  ;(globalThis as any).document = {
    documentElement: root,
    querySelector: (selector: string) =>
      selector === 'meta[name="theme-color"]'
        ? {
            setAttribute: (name: string, value: string) => {
              meta[name] = value
            }
          }
        : null
  }

  ;(globalThis as any).getComputedStyle = (element: unknown) => ({
    getPropertyValue: (name: string) => (element === root ? ` ${name} of ${attributes['data-theme']} ` : '')
  })

  return { values, attributes, meta }
})

vi.mock('../api', () => ({}))

import { userProfile } from '../stores/auth.store'
import { availableThemes, getTheme, setTheme, sheetLayout } from './theme'

const KEY = 'dnd_theme'

function putProfileTheme(theme?: string) {
  userProfile.set({ preferences: { theme } } as unknown as Profile)
}

describe('the theme a reader wears', () => {
  beforeEach(() => {
    delete wire.values[KEY]
    delete wire.attributes['data-theme']
    delete wire.meta.content
    userProfile.set(null)
  })

  it('wears the saved theme when the list carries it', () => {
    expect(availableThemes.map((theme) => theme.id)).toContain('grove')

    wire.values[KEY] = 'grove'

    expect(getTheme()).toBe('grove')
  })

  it('falls to the profile theme, then to hearth, when the saved one is not listed', () => {
    wire.values[KEY] = 'unlisted'
    putProfileTheme('grove')
    expect(getTheme()).toBe('grove')

    putProfileTheme('unlisted')
    expect(getTheme()).toBe('hearth')

    userProfile.set(null)
    expect(getTheme()).toBe('hearth')
  })

  it('writes a listed theme to the key and to the document', () => {
    setTheme('grove')

    expect(wire.values[KEY]).toBe('grove')
    expect(wire.attributes['data-theme']).toBe('grove')
  })

  it('writes hearth when the theme is not listed', () => {
    setTheme('unlisted')

    expect(wire.values[KEY]).toBe('hearth')
    expect(wire.attributes['data-theme']).toBe('hearth')
  })

  it('sets the theme colour of the page to the ground of the theme written', () => {
    setTheme('grove')
    expect(wire.meta.content).toBe('--ground of grove')

    setTheme('unlisted')
    expect(wire.meta.content).toBe('--ground of hearth')
  })
})

describe('the sheet layout a reader wears', () => {
  const wear = (sheet_layout?: string) => userProfile.set({ preferences: { sheet_layout } } as unknown as Profile)

  it('wears the layout the profile holds', () => {
    wear('scroll')
    expect(get(sheetLayout)).toBe('scroll')
    wear('tabs')
    expect(get(sheetLayout)).toBe('tabs')
  })

  it('falls to tabs when the profile holds none or one not listed', () => {
    wear()
    expect(get(sheetLayout)).toBe('tabs')
    wear('grid')
    expect(get(sheetLayout)).toBe('tabs')
    userProfile.set(null)
    expect(get(sheetLayout)).toBe('tabs')
  })
})
