<script lang="ts" module>
  import type { GlyphName } from './Glyph.svelte'

  export type PillTab = {
    value: string
    label: string
    glyph?: GlyphName
  }
</script>

<script lang="ts">
  import Glyph from './Glyph.svelte'

  let {
    value = $bindable(),
    options,
    even = false,
    name = '',
    onchange
  }: {
    /** Value of the active option. */
    value: string
    /** Tab options rendered as pill buttons. */
    options: PillTab[]
    /** Stretches the track to full width with every tab taking an equal share. */
    even?: boolean
    /** Names the tabs and the panels they control, `<name>-tab-<value>` and `<name>-panel-<value>`. */
    name?: string
    /** Runs with the value of the tab the reader picked. */
    onchange?: (value: string) => void
  } = $props()

  let root = $state<HTMLElement>()

  function pick(next: string) {
    value = next
    onchange?.(next)
  }

  function step(event: KeyboardEvent) {
    const by = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
    if (!by) return
    event.preventDefault()
    const at = options.findIndex((one) => one.value === value)
    const next = options[(at + by + options.length) % options.length].value
    pick(next)
    root?.querySelector<HTMLElement>(`[data-value="${next}"]`)?.focus()
  }
</script>

<div bind:this={root} class="dnd-pilltabs" class:dnd-pilltabs-even={even} role="tablist">
  {#each options as one, at (one.value)}
    <button
      type="button"
      role="tab"
      class="dnd-pilltabs-tab"
      class:dnd-pilltabs-tab-on={value === one.value}
      id={name ? `${name}-tab-${one.value}` : undefined}
      aria-selected={value === one.value}
      aria-controls={name ? `${name}-panel-${one.value}` : undefined}
      tabindex={value === one.value || (at === 0 && !options.some((each) => each.value === value)) ? 0 : -1}
      data-value={one.value}
      onclick={() => pick(one.value)}
      onkeydown={step}
    >
      {#if one.glyph}<Glyph name={one.glyph} />{/if}
      {one.label}
    </button>
  {/each}
</div>

<style>
  .dnd-pilltabs {
    font-size: 0.875rem;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: max-content;
    justify-content: start;
    width: 100%;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--metal) 45%, transparent);
  }

  .dnd-pilltabs-tab {
    display: inline-flex;
    position: relative;
    isolation: isolate;
    align-items: center;
    justify-content: center;
    gap: calc(var(--space-1) + var(--space-0));
    min-width: 0;
    padding: var(--space-2) calc(var(--space-2) + var(--space-0));
    border: none;
    border-radius: 0;
    background: transparent;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xs);
    font-weight: 500;
    line-height: 1.4;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    white-space: nowrap;
    color: var(--ink-faint);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-pilltabs-tab > :global(svg) {
    flex: none;
  }

  .dnd-pilltabs-tab::before {
    content: '';
    position: absolute;
    inset: var(--space-1) var(--space-0);
    z-index: -1;
    border-radius: var(--radius-sm);
    background: transparent;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-pilltabs-tab:hover:not(.dnd-pilltabs-tab-on) {
    color: var(--ink);
  }

  .dnd-pilltabs-tab:hover:not(.dnd-pilltabs-tab-on)::before {
    background: var(--ground-veil);
  }

  .dnd-pilltabs-tab-on {
    color: var(--metal-bright);
  }

  .dnd-pilltabs-tab-on::before {
    background: var(--metal-wash);
  }

  .dnd-pilltabs-tab:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-pilltabs-even {
    grid-auto-columns: 1fr;
    justify-content: stretch;
  }
</style>
