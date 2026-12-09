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
import { availableThemes, design, getDesign, getTheme, setTheme } from './theme'

const KEY = 'dnd_theme'

function putProfileTheme(theme?: string) {
  userProfile.set({ preferences: { theme } } as unknown as Profile)
}

describe('the theme a reader wears', () => {
  beforeEach(() => {
    delete wire.values[KEY]
    delete wire.attributes['data-theme']
    delete wire.attributes['data-design']
    delete wire.meta.content
    userProfile.set(null)
  })

  it('wears the saved theme when the list carries it', () => {
    expect(availableThemes.map((theme) => theme.id)).toContain('grove')

    wire.values[KEY] = 'grove'

    expect(getTheme()).toBe('grove')
  })

  it('falls to the profile theme, then to medieval, when the saved one is not listed', () => {
    wire.values[KEY] = 'unlisted'
    putProfileTheme('grove')
    expect(getTheme()).toBe('grove')

    putProfileTheme('unlisted')
    expect(getTheme()).toBe('medieval')

    userProfile.set(null)
    expect(getTheme()).toBe('medieval')
  })

  it('writes a listed theme to the key and to the document', () => {
    setTheme('grove')

    expect(wire.values[KEY]).toBe('grove')
    expect(wire.attributes['data-theme']).toBe('grove')
  })

  it('writes medieval when the theme is not listed', () => {
    setTheme('unlisted')

    expect(wire.values[KEY]).toBe('medieval')
    expect(wire.attributes['data-theme']).toBe('medieval')
  })

  it('names the design of every listed theme', () => {
    const designs = Object.fromEntries(availableThemes.map((theme) => [theme.id, theme.design]))

    expect(designs).toEqual({
      medieval: 'carved',
      forest: 'carved',
      fire: 'carved',
      arcane: 'carved',
      ocean: 'carved',
      vellum: 'plain',
      grove: 'plain'
    })
  })

  it('reads the design of the theme worn', () => {
    wire.values[KEY] = 'vellum'
    expect(getDesign()).toBe('plain')

    wire.values[KEY] = 'ocean'
    expect(getDesign()).toBe('carved')
  })

  it('reads the design of the theme fallen to when the saved one is not listed', () => {
    wire.values[KEY] = 'unlisted'
    putProfileTheme('grove')
    expect(getDesign()).toBe('plain')

    putProfileTheme('unlisted')
    expect(getDesign()).toBe('carved')

    delete wire.values[KEY]
    userProfile.set(null)
    expect(getDesign()).toBe('carved')
  })

  it('writes the design to the document and keeps the store current', () => {
    setTheme('vellum')
    expect(wire.attributes['data-design']).toBe('plain')
    expect(get(design)).toBe('plain')

    setTheme('fire')
    expect(wire.attributes['data-design']).toBe('carved')
    expect(get(design)).toBe('carved')

    setTheme('unlisted')
    expect(wire.attributes['data-design']).toBe('carved')
    expect(get(design)).toBe('carved')
  })

  it('gives the store the design worn before any theme is set', () => {
    wire.values[KEY] = 'grove'

    expect(get(design)).toBe('plain')
  })

  it('sets the theme colour of the page to the ground of the theme written', () => {
    setTheme('grove')
    expect(wire.meta.content).toBe('--ground-deep of grove')

    setTheme('unlisted')
    expect(wire.meta.content).toBe('--ground-deep of medieval')
  })
})
