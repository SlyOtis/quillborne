<script lang="ts">
  import Button from './Button.svelte'
  import Glyph from './Glyph.svelte'

  export interface MenuGroup {
    title: string
    items: { value: string; label: string }[]
  }

  const {
    label,
    title,
    groups,
    onpick
  }: {
    /** The word on the button that opens the menu. */
    label: string
    /** Native tooltip of the button. */
    title?: string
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
  <Button variant="secondary" size="sm" {title} onclick={show}>
    {label}<Glyph name={open ? 'chevronup' : 'chevrondown'} size="sm" />
  </Button>
</span>

{#if open}
  <div bind:this={panel} class="dnd-menu-panel" popover="manual" role="menu" tabindex="-1" aria-label={label} onkeydown={onKey} style:top="{spot.top}px" style:right="{spot.right}px" {@attach raise}>
    {#each groups as group (group.title)}
      <span class="dnd-menu-head" role="presentation">{group.title}</span>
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
    width: max-content;
    min-width: 13rem;
    max-width: min(22rem, calc(100vw - var(--space-5) * 2));
    overflow: visible;
    padding: var(--space-2);
    border: none;
    border-radius: var(--radius-sm);
    background: var(--texture-noise), linear-gradient(180deg, var(--ground-raised) 0%, var(--ground-deep) 100%);
    box-shadow: var(--rim-thin), inset 0 0 16px 2px var(--shade-hard), var(--shadow-lg);
    color: var(--ink);
    font-family: var(--font-body);
    animation: dnd-menu-in 0.16s ease-out;
    transform-origin: top right;
  }

  @keyframes dnd-menu-in {
    from {
      opacity: 0;
      transform: translateY(calc(var(--space-1) * -1)) scale(0.97);
    }
  }

  .dnd-menu-head {
    padding: var(--space-2) var(--space-3) var(--space-1);
    font-family: var(--font-display);
    font-size: var(--text-xs);
    letter-spacing: var(--tracking-wide);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-menu-head:not(:first-child) {
    margin-top: var(--space-1);
    border-top: var(--border-hair) solid var(--metal-dim);
  }

  .dnd-menu-row {
    display: block;
    width: 100%;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font-family: var(--font-body);
    font-size: var(--text-md);
    color: var(--ink);
    text-align: start;
    cursor: pointer;
  }

  .dnd-menu-row:hover,
  .dnd-menu-row:focus-visible {
    outline: none;
    background: linear-gradient(90deg, color-mix(in srgb, var(--ember) 16%, transparent) 0%, transparent 90%);
    box-shadow: inset 0 0 0 var(--border-hair) var(--metal-dim);
    color: var(--metal-bright);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-menu-panel {
      animation: none;
    }
  }
</style>
