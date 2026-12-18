import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { tick } from 'svelte'
import { collapse, type Collapse } from './collapse'

type Heard = (event: { target: unknown; propertyName: string }) => void

class FakeObserver {
  static made: FakeObserver[] = []
  watched = new Set<unknown>()
  disconnected = false
  private heard: () => void

  constructor(heard: () => void) {
    this.heard = heard
    FakeObserver.made.push(this)
  }

  observe(target: unknown) {
    this.watched.add(target)
  }

  unobserve(target: unknown) {
    this.watched.delete(target)
  }

  disconnect() {
    this.watched.clear()
    this.disconnected = true
  }

  fire() {
    this.heard()
  }
}

class FakeResizeObserver extends FakeObserver {}
class FakeMutationObserver extends FakeObserver {}

class FakeBody {
  scrollHeight: number
  firstElementChild: object | null = { row: 1 }
  log: string[] = []
  classes = new Set<string>()
  heard = new Map<string, Heard>()
  classList = { add: (name: string) => this.classes.add(name) }
  style: { maxHeight: string; overflow: string }

  constructor(scrollHeight: number) {
    this.scrollHeight = scrollHeight
    let maxHeight = ''
    const log = this.log
    this.style = {
      overflow: '',
      get maxHeight() {
        return maxHeight
      },
      set maxHeight(value: string) {
        maxHeight = value
        log.push(`maxHeight ${value}`)
      }
    }
  }

  getBoundingClientRect() {
    const cap = this.style.maxHeight
    return { height: cap === 'none' || cap === '' ? this.scrollHeight : Math.min(parseFloat(cap), this.scrollHeight) }
  }

  get offsetHeight() {
    this.log.push('offsetHeight read')
    return this.getBoundingClientRect().height
  }

  addEventListener(type: string, run: Heard) {
    this.heard.set(type, run)
  }

  removeEventListener(type: string, run: Heard) {
    if (this.heard.get(type) === run) this.heard.delete(type)
  }

  end(propertyName: string, target: unknown = this) {
    this.heard.get('transitionend')?.({ target, propertyName })
  }
}

let duration = '0.22s'

function mount(body: FakeBody, given: Collapse) {
  return collapse(body as unknown as HTMLElement, given)
}

function getResizes() {
  return FakeObserver.made.find((made) => made instanceof FakeResizeObserver)!
}

function getMutations() {
  return FakeObserver.made.find((made) => made instanceof FakeMutationObserver)!
}

describe('the collapse action on a fold body', () => {
  beforeEach(() => {
    duration = '0.22s'
    FakeObserver.made = []
    vi.stubGlobal('ResizeObserver', FakeResizeObserver)
    vi.stubGlobal('MutationObserver', FakeMutationObserver)
    vi.stubGlobal('getComputedStyle', () => ({ transitionDuration: duration }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('leaves an open body that has settled uncapped and unclipped', () => {
    const body = new FakeBody(120)

    mount(body, { open: true })

    expect(body.style.maxHeight).toBe('none')
    expect(body.style.overflow).toBe('')
    expect(body.classes.has('dnd-collapse')).toBe(true)
  })

  it('caps a closed body at its closed height, and at nothing when it names none, clipped', () => {
    const shut = new FakeBody(120)
    const peeking = new FakeBody(120)

    mount(shut, { open: false })
    mount(peeking, { open: false, closed: () => 32 })

    expect(shut.style.maxHeight).toBe('0px')
    expect(shut.style.overflow).toBe('clip')
    expect(peeking.style.maxHeight).toBe('32px')
    expect(peeking.style.overflow).toBe('clip')
  })

  it('opens a closed body to its measured height while moving, and settles uncapped on its own max-height transitionend only', async () => {
    const body = new FakeBody(120)
    const fold = mount(body, { open: false })

    fold.update({ open: true })
    await tick()

    expect(body.style.maxHeight).toBe('120px')
    expect(body.style.overflow).toBe('clip')

    body.end('opacity')
    body.end('max-height', { child: true })

    expect(body.style.maxHeight).toBe('120px')
    expect(body.style.overflow).toBe('clip')

    body.end('max-height')

    expect(body.style.maxHeight).toBe('none')
    expect(body.style.overflow).toBe('')
  })

  it('pins an open settled body at its height before it moves to the closed height', async () => {
    const body = new FakeBody(120)
    const fold = mount(body, { open: true, closed: () => 32 })
    body.log.length = 0

    fold.update({ open: false, closed: () => 32 })
    await tick()

    expect(body.log).toEqual(['maxHeight 120px', 'offsetHeight read', 'maxHeight 32px'])
    expect(body.style.overflow).toBe('clip')

    body.end('max-height')

    expect(body.style.maxHeight).toBe('32px')
    expect(body.style.overflow).toBe('clip')
  })

  it('raises the cap of a body that grows while it opens, and leaves a settled body uncapped as it grows', async () => {
    const body = new FakeBody(120)
    const fold = mount(body, { open: false })
    fold.update({ open: true })
    await tick()

    body.scrollHeight = 180
    getResizes().fire()

    expect(body.style.maxHeight).toBe('180px')
    expect(body.style.overflow).toBe('clip')

    body.end('max-height')
    body.scrollHeight = 240
    getResizes().fire()

    expect(body.style.maxHeight).toBe('none')
    expect(body.style.overflow).toBe('')
  })

  it('settles at once with no transitionend when the body has no transition', async () => {
    duration = '0s'
    const body = new FakeBody(120)
    const fold = mount(body, { open: false })

    fold.update({ open: true })
    await tick()

    expect(body.style.maxHeight).toBe('none')
    expect(body.style.overflow).toBe('')

    fold.update({ open: false })
    await tick()

    expect(body.style.maxHeight).toBe('0px')
    expect(body.style.overflow).toBe('clip')
  })

  it('lets go of its observers and its transitionend listener when destroyed', async () => {
    const body = new FakeBody(120)
    const fold = mount(body, { open: false })
    fold.update({ open: true })
    await tick()

    fold.destroy()

    expect(getResizes().disconnected).toBe(true)
    expect(getResizes().watched.size).toBe(0)
    expect(getMutations().disconnected).toBe(true)
    expect(body.heard.has('transitionend')).toBe(false)
  })
})
