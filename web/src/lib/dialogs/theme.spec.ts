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
import { availableThemes, detailView, getDisplay, getTheme, setDisplay, setTheme, sheetLayout } from './theme'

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
    wear('sheet')
    expect(get(sheetLayout)).toBe('sheet')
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

describe('the detail view a reader wears', () => {
  const wear = (detail_view?: string) => userProfile.set({ preferences: { detail_view } } as unknown as Profile)

  it('wears the view the profile holds', () => {
    wear('dialog')
    expect(get(detailView)).toBe('dialog')
    wear('panel')
    expect(get(detailView)).toBe('panel')
    wear('scroll')
    expect(get(detailView)).toBe('scroll')
  })

  it('falls to the panel when the profile holds none, one not listed, or no profile', () => {
    wear()
    expect(get(detailView)).toBe('panel')
    wear('sheet')
    expect(get(detailView)).toBe('panel')
    userProfile.set(null)
    expect(get(detailView)).toBe('panel')
  })
})

describe('the display a reader keeps on the device', () => {
  beforeEach(() => {
    delete wire.values['dnd_display']
  })

  it('reads normal text, motion and flourishes when nothing is kept', () => {
    expect(getDisplay()).toEqual({ text: 'md', motion: true, flourish: true })
  })

  it('keeps the display and sets it on the root for the tokens to read', () => {
    setDisplay({ text: 'lg', motion: false, flourish: false })

    expect(getDisplay()).toEqual({ text: 'lg', motion: false, flourish: false })
    expect(wire.attributes['data-text']).toBe('lg')
    expect(wire.attributes['data-motion']).toBe('off')
    expect(wire.attributes['data-flourish']).toBe('off')
  })

  it('falls back to the default for a kept value it does not know', () => {
    wire.values['dnd_display'] = JSON.stringify({ text: 'huge', motion: 'yes' })

    expect(getDisplay()).toEqual({ text: 'md', motion: true, flourish: true })
  })
})
