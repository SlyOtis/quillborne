<script lang="ts">
  import Button from './Button.svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  export interface MenuGroup {
    title: string
    items: { value: string; label: string }[]
  }

  const {
    label,
    title,
    glyph,
    groups,
    onpick
  }: {
    /** The word on the button that opens the menu, or its accessible name when a glyph stands in for it. */
    label: string
    /** Native tooltip of the button. */
    title?: string
    /** Opens the menu from a glyph button in place of the worded one. */
    glyph?: GlyphName
    /** The choices, each group under a quiet heading of its own. */
    groups: MenuGroup[]
    /** Runs with the value of the choice picked, then the menu closes. */
    onpick: (value: string) => void
  } = $props()

  let anchor = $state<HTMLElement>()
  let panel = $state<HTMLElement>()
  let open = $state(false)
  let spot = $state({ top: 0, right: 0 })

  function rows(): HTMLButtonElement[] {
    return [...(panel?.querySelectorAll<HTMLButtonElement>('.dnd-menu-row') ?? [])]
  }

  function show() {
    if (open) {
      open = false
      return
    }
    const box = anchor?.getBoundingClientRect()
    spot = { top: (box?.bottom ?? 0) + 6, right: window.innerWidth - (box?.right ?? 0) }
    open = true
  }

  function raise(node: HTMLElement) {
    node.showPopover()
    rows()[0]?.focus()
  }

  function pick(value: string) {
    open = false
    onpick(value)
  }

  function onKey(event: KeyboardEvent) {
    if (!open) return
    if (event.key === 'Escape') {
      event.stopPropagation()
      event.preventDefault()
      open = false
      anchor?.querySelector('button')?.focus()
      return
    }
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
    event.preventDefault()
    const list = rows()
    const at = list.indexOf(document.activeElement as HTMLButtonElement)
    const step = event.key === 'ArrowDown' ? 1 : -1
    list[(at + step + list.length) % list.length]?.focus()
  }

  function onDown(event: PointerEvent) {
    if (!open) return
    const target = event.target as Node
    if (anchor?.contains(target) || panel?.contains(target)) return
    open = false
  }
</script>

<svelte:window onpointerdown={onDown} />

<span bind:this={anchor} class="dnd-menu">
  {#if glyph}
    <IconBtn title={title ?? label} expanded={open} onclick={show}><Glyph name={glyph} size="sm" /></IconBtn>
  {:else}
    <Button variant="secondary" size="sm" {title} onclick={show}>
      {label}<Glyph name={open ? 'chevronup' : 'chevrondown'} size="sm" />
    </Button>
  {/if}
</span>

{#if open}
  <div bind:this={panel} class="dnd-menu-panel" popover="manual" role="menu" tabindex="-1" aria-label={label} onkeydown={onKey} style:top="{spot.top}px" style:right="{spot.right}px" {@attach raise}>
    {#each groups as group (group.title)}
      {#if groups.length > 1 && group.title}<span class="dnd-menu-head" role="presentation">{group.title}</span>{/if}
      {#each group.items as item (item.value)}
        <button type="button" class="dnd-menu-row" role="menuitem" onclick={() => pick(item.value)}>{item.label}</button>
      {/each}
    {/each}
  </div>
{/if}

<style>
  .dnd-menu {
    display: inline-flex;
  }

  .dnd-menu-panel {
    position: fixed;
    inset: auto;
    left: auto;
    bottom: auto;
    margin: 0;
    display: grid;
    gap: var(--space-0);
    width: max-content;
    min-width: 13rem;
    max-width: min(22rem, calc(100vw - var(--space-5) * 2));
    overflow: visible;
    padding: var(--space-1);
    border: none;
    border-radius: var(--radius-lg);
    background: var(--ground-deep);
    box-shadow: var(--shadow-lg);
    color: var(--ink);
    font-family: var(--font-body);
    animation: dnd-menu-in var(--speed) var(--ease);
    transform-origin: top right;
  }

  @keyframes dnd-menu-in {
    from {
      opacity: 0;
      transform: translateY(calc(var(--space-1) * -1)) scale(0.98);
    }
  }

  .dnd-menu-head {
    padding: var(--space-2) var(--space-3) var(--space-1);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-menu-head:not(:first-child) {
    margin-top: var(--space-2);
  }

  .dnd-menu-row {
    display: block;
    width: 100%;
    padding: calc(var(--space-1) + var(--space-0)) var(--space-2);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink);
    text-align: start;
    cursor: pointer;
  }

  .dnd-menu-row:hover {
    background: var(--ground-veil);
  }

  .dnd-menu-row:focus-visible {
    outline: none;
    background: var(--ground-veil);
    box-shadow: var(--focus-ring);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-menu-panel {
      animation: none;
    }
  }
</style>
