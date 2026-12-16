import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { get } from 'svelte/store'
import { deleteNotice, notices, postNotice, uiStore } from './ui.store'

const drawers = () => {
  const { menuOpen, chatOpen, menuView } = get(uiStore)
  return { menuOpen, chatOpen, menuView }
}

describe('the two sidebars', () => {
  beforeEach(() => uiStore.reset())

  it('closes the chat when the menu opens', () => {
    uiStore.toggleChat()
    uiStore.toggleMenu()
    expect(drawers()).toEqual({ menuOpen: true, chatOpen: false, menuView: 'menu' })

    uiStore.toggleChat()
    uiStore.openMenu()
    expect(drawers()).toEqual({ menuOpen: true, chatOpen: false, menuView: 'menu' })

    uiStore.toggleChat()
    uiStore.openSoundboard()
    expect(drawers()).toEqual({ menuOpen: true, chatOpen: false, menuView: 'soundboard' })

    uiStore.toggleChat()
    uiStore.openMusic()
    expect(drawers()).toEqual({ menuOpen: true, chatOpen: false, menuView: 'music' })
  })

  it('closes the menu when the chat opens', () => {
    uiStore.openMenu()
    uiStore.toggleChat()
    expect(drawers()).toEqual({ menuOpen: false, chatOpen: true, menuView: 'menu' })
  })

  it('leaves the other sidebar alone when one closes', () => {
    uiStore.toggleChat()
    uiStore.openMusic()
    uiStore.openMusic()
    expect(drawers()).toEqual({ menuOpen: false, chatOpen: false, menuView: 'music' })

    uiStore.toggleMenu()
    uiStore.toggleMenu()
    expect(drawers()).toEqual({ menuOpen: false, chatOpen: false, menuView: 'music' })

    uiStore.toggleChat()
    uiStore.toggleChat()
    expect(drawers()).toEqual({ menuOpen: false, chatOpen: false, menuView: 'music' })
  })

  it('slides the page aside in place of the chat and the chat back over it', () => {
    const end = () => ({ chatOpen: get(uiStore).chatOpen, chatView: get(uiStore).chatView })

    uiStore.openMenu()
    uiStore.openAside()
    expect(end()).toEqual({ chatOpen: true, chatView: 'aside' })
    expect(get(uiStore).menuOpen).toBe(false)

    uiStore.toggleChat()
    expect(end()).toEqual({ chatOpen: true, chatView: 'chat' })

    uiStore.openAside()
    uiStore.openAside()
    expect(end()).toEqual({ chatOpen: false, chatView: 'aside' })
  })
})

describe('a notice the frame shows as a toast', () => {
  afterEach(() => {
    vi.useRealTimers()
    for (const one of get(notices)) deleteNotice(one.id)
  })

  it('keeps a fault until it is dismissed, and lets a thing done go by itself', () => {
    vi.useFakeTimers()
    postNotice('The archive did not answer')
    postNotice('Staff of the Magi is in your inventory.', 'good')
    expect(get(notices).map((one) => [one.text, one.tone])).toEqual([
      ['The archive did not answer', 'bad'],
      ['Staff of the Magi is in your inventory.', 'good']
    ])

    vi.advanceTimersByTime(4000)
    expect(get(notices).map((one) => one.tone)).toEqual(['bad'])
  })
})
