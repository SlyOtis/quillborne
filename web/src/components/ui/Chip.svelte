<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import { getRarityInk, type Rarity } from '$lib/resources'

  const {
    on = false,
    still = false,
    outline = false,
    tone,
    glyph,
    rarity,
    title,
    onclick,
    title,
    action,
    children
  }: {
    /** Lights the chip to mark it as picked. */
    on?: boolean
    /** Draws the chip as a plain mark that cannot be pressed. */
    still?: boolean
    /** Draws the chip as an outlined mark on the card's ground, as the artifact draws a card's facts. */
    outline?: boolean
    /** Writes the word and its outline in gold small caps, kept for the action or cast time. */
    tone?: 'metal'
    /** The glyph drawn at the start of the chip. */
    glyph?: GlyphName
    /** Writes the word in the tone of its rarity. */
    rarity?: Rarity
    /** The words of the one tooltip, saying what pressing the chip does or what the mark means. */
    title?: string
    /** Runs when the chip is pressed. */
    onclick?: (event: MouseEvent) => void
    /** Native tooltip text, saying what pressing the chip does. */
    title?: string
    /** An `IconBtn` set at the end of the chip, filling the chip's height; given, the chip is a mark and the button is what is pressed. */
    action?: Snippet
    /** The word the chip carries. */
    children?: Snippet
  } = $props()
</script>

{#if still || action}
  <span
    {title}
    class="dnd-chip dnd-chip-still"
    class:dnd-chip-on={on}
    class:dnd-chip-outline={outline}
    class:dnd-chip-metal={tone === 'metal'}
    class:dnd-chip-rarity={Boolean(rarity)}
    style:--chip-ink={rarity ? getRarityInk(rarity) : undefined}
  >
    {#if glyph}<span class="dnd-chip-glyph"><Glyph name={glyph} /></span>{/if}
    <span class="dnd-chip-word">{@render children?.()}</span>
    {@render action?.()}
  </span>
{:else}
  <button
    type="button"
    {title}
    class="dnd-chip"
    class:dnd-chip-on={on}
    class:dnd-chip-outline={outline}
    class:dnd-chip-metal={tone === 'metal'}
    class:dnd-chip-rarity={Boolean(rarity)}
    style:--chip-ink={rarity ? getRarityInk(rarity) : undefined}
    aria-pressed={on}
    {title}
    {onclick}
  >
    {#if glyph}<span class="dnd-chip-glyph"><Glyph name={glyph} /></span>{/if}
    <span class="dnd-chip-word">{@render children?.()}</span>
  </button>
{/if}

<style>
  .dnd-chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-0) var(--space-3);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 500;
    line-height: 1.45;
    white-space: nowrap;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-chip-outline,
  .dnd-chip-outline.dnd-chip-still {
    background: none;
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--ink) 18%, transparent);
  }

  .dnd-chip-outline:hover:not(.dnd-chip-still) {
    background: var(--ground-veil);
  }

  .dnd-chip-metal {
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--metal) 60%, transparent);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--metal);
  }

  .dnd-chip-outline.dnd-chip-on,
  .dnd-chip-outline.dnd-chip-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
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
    background: color-mix(in srgb, var(--ink) 10%, transparent);
    color: var(--ink);
  }

  .dnd-chip:active {
    transform: scale(0.98);
  }

  .dnd-chip-on,
  .dnd-chip-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-chip-on .dnd-chip-glyph {
    color: inherit;
  }

  .dnd-chip-still,
  .dnd-chip-still:hover {
    background: var(--ground-veil);
    cursor: default;
    color: var(--ink-dim);
  }

  .dnd-chip-still:active {
    transform: none;
  }

  .dnd-chip-still.dnd-chip-on,
  .dnd-chip-still.dnd-chip-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-chip:has(> :global(.dnd-iconbtn)) {
    padding-inline-end: var(--space-0);
  }

  .dnd-chip > :global(.dnd-iconbtn) {
    block-size: 1lh;
  }

  .dnd-chip-rarity,
  .dnd-chip-rarity:hover,
  .dnd-chip-rarity.dnd-chip-still {
    color: var(--chip-ink);
  }

  .dnd-chip-rarity.dnd-chip-on {
    background: color-mix(in srgb, var(--chip-ink) 16%, transparent);
    color: var(--chip-ink);
  }

  .dnd-chip:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  @media (max-width: 40rem) {
    .dnd-chip {
      min-height: 2.75rem;
      padding-inline: var(--space-4);
    }
  }
</style>
