import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Profile } from '../api/types'

const wire = vi.hoisted(() => {
  const values: Record<string, string> = {}
  const attributes: Record<string, string> = {}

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
    documentElement: {
      setAttribute: (name: string, value: string) => {
        attributes[name] = value
      }
    }
  }

  return { values, attributes }
})

vi.mock('../api', () => ({}))

import { userProfile } from '../stores/auth.store'
import { availableThemes, getTheme, setTheme } from './theme'

const KEY = 'dnd_theme'

function putProfileTheme(theme?: string) {
  userProfile.set({ preferences: { theme } } as unknown as Profile)
}

describe('the theme a reader wears', () => {
  beforeEach(() => {
    delete wire.values[KEY]
    delete wire.attributes['data-theme']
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
})
