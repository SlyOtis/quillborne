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
  {#each options as one (one.value)}
    <button
      type="button"
      role="tab"
      class="dnd-pilltabs-tab"
      class:dnd-pilltabs-tab-on={value === one.value}
      id={name ? `${name}-tab-${one.value}` : undefined}
      aria-selected={value === one.value}
      aria-controls={name ? `${name}-panel-${one.value}` : undefined}
      tabindex={value === one.value ? 0 : -1}
      data-value={one.value}
      onclick={() => pick(one.value)}
      onkeydown={step}
    >
      {#if one.glyph}<Glyph name={one.glyph} size="sm" />{/if}
      {one.label}
    </button>
  {/each}
</div>

<style>
  .dnd-pilltabs {
    display: inline-grid;
    grid-auto-flow: column;
    flex: none;
    gap: var(--space-0);
    min-width: 0;
    padding: var(--space-1);
    max-width: 100%;
    overflow-x: auto;
    scrollbar-width: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
  }

  .dnd-pilltabs:not(.dnd-pilltabs-even) > .dnd-pilltabs-tab {
    min-width: max-content;
  }

  .dnd-pilltabs-tab {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-1);
    min-width: 0;
    min-height: 2rem;
    padding: var(--space-1) var(--space-3);
    border: none;
    border-radius: var(--radius-pill);
    background: transparent;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    white-space: nowrap;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-pilltabs-tab > :global(svg) {
    flex: none;
  }

  .dnd-pilltabs-tab:hover:not(.dnd-pilltabs-tab-on) {
    color: var(--ink);
  }

  .dnd-pilltabs-tab-on {
    background: var(--ground-lift);
    color: var(--metal-bright);
  }

  .dnd-pilltabs-tab::after {
    content: '';
    position: absolute;
    inset-inline: 30%;
    inset-block-end: var(--space-0);
    height: var(--border-hair);
    background: linear-gradient(90deg, transparent, var(--metal), transparent);
    opacity: 0;
    transition: opacity var(--speed) var(--ease);
    pointer-events: none;
  }

  .dnd-pilltabs-tab-on::after {
    opacity: 1;
  }

  .dnd-pilltabs-tab:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-pilltabs-even {
    display: grid;
    grid-auto-columns: 1fr;
    width: 100%;
  }
</style>
