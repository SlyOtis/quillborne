import { tick } from 'svelte'

export type Collapse = {
  open: boolean
  closed?: (body: HTMLElement) => number
  onmeasure?: (body: HTMLElement) => void
}

export function collapse(body: HTMLElement, given: Collapse) {
  let options = given
  let open = given.open
  let moving = false
  let size = 0
  let watched: Element | null = null

  const resizes = new ResizeObserver(measure)
  const mutations = new MutationObserver(measure)

  function getClosed() {
    return options.closed?.(body) ?? 0
  }

  function paint() {
    body.style.maxHeight = open ? (moving ? `${size}px` : 'none') : `${getClosed()}px`
    body.style.overflow = open && !moving ? '' : 'clip'
  }

  function watch() {
    const first = body.firstElementChild
    if (first === watched) return
    if (watched) resizes.unobserve(watched)
    if (first) resizes.observe(first)
    watched = first
  }

  function measure() {
    watch()
    size = body.scrollHeight
    options.onmeasure?.(body)
    paint()
  }

  function isStill() {
    const target = open ? size : getClosed()
    return parseFloat(getComputedStyle(body).transitionDuration) === 0 || Math.abs(body.getBoundingClientRect().height - target) < 1
  }

  async function turn() {
    await tick()
    if (options.open === open) return
    if (!options.open && !moving) {
      body.style.maxHeight = `${body.getBoundingClientRect().height}px`
      body.style.overflow = 'clip'
      void body.offsetHeight
    }
    open = options.open
    size = body.scrollHeight
    moving = !isStill()
    paint()
  }

  function settle(event: TransitionEvent) {
    if (event.target !== body || event.propertyName !== 'max-height') return
    moving = false
    paint()
  }

  body.classList.add('dnd-collapse')
  body.addEventListener('transitionend', settle)
  resizes.observe(body)
  mutations.observe(body, { childList: true })
  measure()

  return {
    update(next: Collapse) {
      options = next
      if (next.open !== open) void turn()
    },
    destroy() {
      resizes.disconnect()
      mutations.disconnect()
      body.removeEventListener('transitionend', settle)
    }
  }
}
