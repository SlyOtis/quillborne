<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    tone = 'metal',
    count,
    active = false,
    filled = false,
    disabled = false,
    title,
    onclick,
    children
  }: {
    /** Colours the glyph. */
    tone?: 'metal' | 'ember' | 'verdigris' | 'arcane' | 'bane'
    /** Draws a charge count in the lower right of the circle. */
    count?: number
    /** Lights the circle to mark the sigil as chosen. */
    active?: boolean
    /** Draws the one filled act of a card, the die or the cast, as a gold square with the glyph in ink-on. */
    filled?: boolean
    /** Blocks interaction and dims the sigil. */
    disabled?: boolean
    /** Reads as the accessible name and the native tooltip. */
    title: string
    /** Runs when the sigil is pressed. */
    onclick?: (event: MouseEvent) => void
    /** The glyph inside the circle. */
    children?: Snippet
  } = $props()
</script>

<button
  type="button"
  class="dnd-sigil dnd-sigil-{tone}"
  class:dnd-sigil-active={active}
  class:dnd-sigil-filled={filled}
  aria-pressed={active || undefined}
  aria-label={title}
  {title}
  {disabled}
  {onclick}
>
  <span class="dnd-sigil-glyph">{@render children?.()}</span>
  {#if count !== undefined}
    <span class="dnd-sigil-count">{count}</span>
  {/if}
</button>

<style>
  .dnd-sigil {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    cursor: pointer;
    --sigil-d: var(--size-sigil);
    --sigil-tone: var(--metal);
    aspect-ratio: 1;
    inline-size: auto;
    block-size: var(--sigil-d);
    max-block-size: 100%;
    color: var(--sigil-tone);
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-sigil-filled {
    border-radius: var(--radius-md);
    background: var(--metal);
    color: var(--ink-on);
  }

  .dnd-sigil-filled:hover:not(:disabled),
  .dnd-sigil-filled.dnd-sigil-active {
    background: var(--metal-bright);
    color: var(--ink-on);
  }

  .dnd-sigil-filled :global(svg),
  .dnd-sigil-filled:hover:not(:disabled) :global(svg) {
    filter: none;
  }

  .dnd-sigil-metal {
    --sigil-tone: var(--metal);
  }

  .dnd-sigil-ember {
    --sigil-tone: var(--ember);
  }

  .dnd-sigil-verdigris {
    --sigil-tone: var(--verdigris);
  }

  .dnd-sigil-arcane {
    --sigil-tone: var(--metal-bright);
  }

  .dnd-sigil-bane {
    --sigil-tone: var(--state-bad);
  }

  .dnd-sigil-glyph {
    display: flex;
    align-items: center;
    justify-content: center;
    font-family: var(--font-display);
    font-size: calc(var(--sigil-d) * 0.42);
    line-height: 1;
  }

  .dnd-sigil-count {
    position: absolute;
    right: calc(var(--space-1) * -1);
    bottom: calc(var(--space-1) * -1);
    min-width: 1.1rem;
    padding: 0 var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--metal);
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    line-height: 1.4;
    color: var(--ink-on);
  }

  .dnd-sigil :global(svg) {
    transition: filter var(--speed) var(--ease);
  }

  .dnd-sigil:hover:not(:disabled) {
    color: var(--metal-bright);
    background: var(--ground-veil);
  }

  .dnd-sigil:hover:not(:disabled) :global(svg),
  .dnd-sigil-active :global(svg) {
    filter: drop-shadow(0 0 var(--space-1) color-mix(in srgb, currentColor 55%, transparent));
  }

  .dnd-sigil-active,
  .dnd-sigil-active:hover:not(:disabled) {
    color: var(--metal-bright);
  }

  .dnd-sigil:active:not(:disabled) {
    transform: scale(0.98);
  }

  .dnd-sigil:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }

  .dnd-sigil:focus-visible {
    outline: none;
    background: var(--ground-veil);
    box-shadow: var(--focus-ring);
  }
</style>
