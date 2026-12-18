<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  export interface MenuGroup {
    title: string
    items: { value: string; label: string; on?: boolean; step?: { at: number; min: number; max: number } }[]
  }

  const {
    label,
    title,
    glyph,
    opener,
    groups,
    onpick
  }: {
    /** The word on the button that opens the menu, or its accessible name when a glyph stands in for it. */
    label: string
    /** Native tooltip of the button. */
    title?: string
    /** Opens the menu from a glyph button in place of the worded one. */
    glyph?: GlyphName
    /** Drawn inside a plain button that opens the menu, for an opener that shows a figure of its own, such as a coin and what is held of it. */
    opener?: Snippet
    /** The choices, each group under a quiet heading of its own. */
    groups: MenuGroup[]
    /** Runs with the value of the choice picked, then the menu closes; a stepped row runs it with its next number and stays open. */
    onpick: (value: string, step?: number) => void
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
    const first = rows()[0] ?? node.querySelector<HTMLInputElement>('.dnd-menu-step-at')
    first?.focus()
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
  {#if opener}
    <button type="button" class="dnd-menu-opener" title={title ?? label} aria-label={label} aria-expanded={open} onclick={show}>{@render opener()}</button>
  {:else if glyph}
    <IconBtn title={title ?? label} expanded={open} onclick={show}><Glyph name={glyph} /></IconBtn>
  {:else}
    <Button variant="secondary" size="sm" {title} onclick={show}>
      {label}<Glyph name={open ? 'chevronup' : 'chevrondown'} />
    </Button>
  {/if}
</span>

{#if open}
  <div bind:this={panel} class="dnd-menu-panel" popover="manual" role="menu" tabindex="-1" aria-label={label} onkeydown={onKey} style:top="{spot.top}px" style:right="{spot.right}px" {@attach raise}>
    {#each groups as group (group.title)}
      {#if groups.length > 1 && group.title}<span class="dnd-menu-head" role="presentation">{group.title}</span>{/if}
      {#each group.items as item (item.value)}
        {#if item.step || item.on !== undefined}
          <div class="dnd-menu-step" role="group" aria-label={item.label}>
            <span class="dnd-menu-step-word">{item.label}</span>
            {#if item.on !== undefined}
              <button type="button" class="dnd-menu-switch" role="switch" aria-checked={item.on} aria-label="Show {item.label}" onclick={() => onpick(item.value)}><span class="dnd-menu-switch-knob"></span></button>
            {/if}
            {#if item.step}
              {@const step = item.step}
              <IconBtn title="Fewer" disabled={step.at <= step.min} onclick={() => onpick(item.value, step.at - 1)}><Glyph name="minus" /></IconBtn>
              <input class="dnd-menu-step-at" type="number" min={step.min} max={step.max} value={step.at} aria-label={item.label} onchange={(event) => onpick(item.value, Math.min(step.max, Math.max(step.min, Math.floor(Number(event.currentTarget.value) || 0))))} />
              <IconBtn title="More" disabled={step.at >= step.max} onclick={() => onpick(item.value, step.at + 1)}><Glyph name="add" /></IconBtn>
            {/if}
          </div>
        {:else}
          <button type="button" class="dnd-menu-row" role="menuitem" onclick={() => pick(item.value)}>{item.label}</button>
        {/if}
      {/each}
    {/each}
  </div>
{/if}

<style>
  .dnd-menu {
    display: inline-flex;
  }

  .dnd-menu-panel {
    font-size: 0.875rem;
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
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    box-shadow: var(--shadow-float);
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
    border-radius: var(--radius-sm);
    background: none;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink);
    text-align: start;
    cursor: pointer;
  }

  .dnd-menu-step {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-0) var(--space-1) var(--space-0) var(--space-2);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-menu-switch {
    display: inline-flex;
    flex: none;
    align-items: center;
    inline-size: 2em;
    block-size: 1.125em;
    padding: var(--space-0);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-menu-switch-knob {
    inline-size: calc(1.125em - var(--space-0) * 2);
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: var(--ink-faint);
    transition: translate var(--speed) var(--ease), background-color var(--speed) var(--ease);
  }

  .dnd-menu-switch[aria-checked='true'] {
    background: var(--metal-wash);
  }

  .dnd-menu-switch[aria-checked='true'] .dnd-menu-switch-knob {
    translate: calc(2em - 1.125em) 0;
    background: var(--metal-bright);
  }

  .dnd-menu-switch:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-menu-step-word {
    flex: 1;
    min-width: 0;
  }

  .dnd-menu-step > :global(.dnd-iconbtn) {
    block-size: 1.75em;
  }

  .dnd-menu-opener {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-1);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font: inherit;
    color: inherit;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-menu-opener:hover,
  .dnd-menu-opener[aria-expanded='true'] {
    background: var(--ground-veil);
  }

  .dnd-menu-opener:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-menu-step-at {
    min-inline-size: 2ch;
    inline-size: 6ch;
    padding: var(--space-0) var(--space-1);
    border: none;
    border-radius: var(--radius-sm);
    background: var(--ground-veil);
    color: var(--ink);
    font-size: var(--text-sm);
    appearance: textfield;
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    text-align: center;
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
