<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import { getRarityInk, type Rarity } from '$lib/resources'

  const {
    on = false,
    still = false,
    glyph,
    rarity,
    onclick,
    children
  }: {
    /** Lights the chip to mark it as picked. */
    on?: boolean
    /** Draws the chip as a plain mark that cannot be pressed. */
    still?: boolean
    /** The glyph drawn at the start of the chip. */
    glyph?: GlyphName
    /** Writes the word in the tone of its rarity. */
    rarity?: Rarity
    /** Runs when the chip is pressed. */
    onclick?: (event: MouseEvent) => void
    /** The word the chip carries. */
    children?: Snippet
  } = $props()
</script>

{#if still}
  <span
    class="dnd-chip dnd-chip-still"
    class:dnd-chip-rarity={Boolean(rarity)}
    style:--chip-ink={rarity ? getRarityInk(rarity) : undefined}
  >
    {#if glyph}<span class="dnd-chip-glyph"><Glyph name={glyph} size="sm" /></span>{/if}
    <span class="dnd-chip-word">{@render children?.()}</span>
  </span>
{:else}
  <button
    type="button"
    class="dnd-chip"
    class:dnd-chip-on={on}
    class:dnd-chip-rarity={Boolean(rarity)}
    style:--chip-ink={rarity ? getRarityInk(rarity) : undefined}
    aria-pressed={on}
    {onclick}
  >
    {#if glyph}<span class="dnd-chip-glyph"><Glyph name={glyph} size="sm" /></span>{/if}
    <span class="dnd-chip-word">{@render children?.()}</span>
  </button>
{/if}

<style>
  .dnd-chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-0) var(--space-2);
    border: var(--border-hair) solid color-mix(in srgb, var(--metal-dim) 80%, transparent);
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    font-family: var(--font-display);
    font-size: var(--text-xs);
    letter-spacing: var(--tracking-wide);
    white-space: nowrap;
    color: var(--ink-dim);
    cursor: pointer;
    transition: color 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
  }

  .dnd-chip-word {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dnd-chip-glyph {
    display: flex;
    flex: none;
    color: var(--metal);
  }

  .dnd-chip:hover {
    border-color: var(--metal);
    color: var(--metal-bright);
  }

  .dnd-chip:active {
    filter: brightness(0.85);
  }

  .dnd-chip-on {
    border-color: var(--metal);
    color: var(--metal-bright);
    box-shadow: inset 0 0 8px var(--ember-glow), 0 0 12px var(--ember-glow);
  }

  .dnd-chip-still,
  .dnd-chip-still:hover {
    border-color: color-mix(in srgb, var(--metal-dim) 80%, transparent);
    cursor: default;
    color: var(--metal);
  }

  .dnd-chip-rarity {
    color: color-mix(in srgb, var(--chip-ink) 65%, var(--ink-faint));
  }

  .dnd-chip-rarity:hover,
  .dnd-chip-rarity.dnd-chip-on,
  .dnd-chip-rarity.dnd-chip-still {
    color: var(--chip-ink);
  }

  .dnd-chip-rarity.dnd-chip-on {
    border-color: var(--chip-ink);
    box-shadow: inset 0 0 8px color-mix(in srgb, var(--chip-ink) 45%, transparent), 0 0 12px color-mix(in srgb, var(--chip-ink) 45%, transparent);
  }

  .dnd-chip:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  :global(:root[data-design='plain']) .dnd-chip {
    padding: var(--space-0) var(--space-3);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-family: var(--font-body);
    letter-spacing: 0;
  }

  :global(:root[data-design='plain']) .dnd-chip:hover {
    color: var(--metal);
  }

  :global(:root[data-design='plain']) .dnd-chip-on,
  :global(:root[data-design='plain']) .dnd-chip-on:hover {
    background: var(--metal);
    box-shadow: none;
    font-weight: 600;
    color: var(--keyline);
  }

  :global(:root[data-design='plain']) .dnd-chip-on .dnd-chip-glyph {
    color: inherit;
  }

  :global(:root[data-design='plain']) .dnd-chip-still,
  :global(:root[data-design='plain']) .dnd-chip-still:hover {
    color: var(--ink-dim);
  }

  :global(:root[data-design='plain']) .dnd-chip-rarity,
  :global(:root[data-design='plain']) .dnd-chip-rarity:hover,
  :global(:root[data-design='plain']) .dnd-chip-rarity.dnd-chip-still {
    color: var(--chip-ink);
  }

  :global(:root[data-design='plain']) .dnd-chip-rarity.dnd-chip-on {
    background: var(--chip-ink);
    box-shadow: none;
    color: var(--keyline);
  }

  :global(:root[data-design='plain']) .dnd-chip:focus-visible {
    box-shadow: var(--focus-ring);
  }
</style>
