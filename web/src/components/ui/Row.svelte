<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getRarityInk, type Rarity } from '$lib/resources'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import StoredImage from './StoredImage.svelte'

  const {
    title,
    sub,
    mark,
    image,
    tone = 'metal',
    rarity,
    on = false,
    onclick,
    onopen,
    acts,
    children
  }: {
    /** The name written at the head of the row. */
    title: string
    /** A quieter line beside the name. */
    sub?: string
    /** Short word set at the end of the row. */
    mark?: string
    /** A picture drawn square at the start of the row. */
    image?: string
    /** Colours the hover accent against the active theme. */
    tone?: 'metal' | 'ember' | 'verdigris'
    /** Writes the name in the tone of its rarity. */
    rarity?: Rarity
    /** Marks the row as the one being read. */
    on?: boolean
    /** Runs when the row is pressed. */
    onclick?: (event: MouseEvent) => void
    /** Draws an Open action at the end of the row and runs when it is pressed. */
    onopen?: () => void
    /** Controls drawn at the end of the row, before Open. */
    acts?: Snippet
    /** The columns written between the name and the mark. */
    children?: Snippet
  } = $props()
</script>

<div
  class="dnd-row dnd-row-{tone}"
  class:dnd-row-on={on}
  aria-current={on ? 'page' : undefined}
  style:--row-ink={rarity ? getRarityInk(rarity) : undefined}
>
  <button type="button" class="dnd-row-press" {onclick}>
    {#if image}
      <span class="dnd-row-face"><StoredImage src={image} alt="" /></span>
    {/if}

    <span class="dnd-row-head">
      <span class="dnd-row-title">{title}</span>
      {#if sub}<span class="dnd-row-sub">{sub}</span>{/if}
      {#if children}
        <span class="dnd-row-cols">{@render children()}</span>
      {/if}
    </span>

    {#if mark}
      <span class="dnd-row-mark">{mark}</span>
    {/if}
  </button>

  {#if acts || onopen}
    <span class="dnd-row-acts">
      {@render acts?.()}
      {#if onopen}
        <IconBtn title="Open" onclick={onopen}>
          <Glyph name="forward" size="sm" />
        </IconBtn>
      {/if}
    </span>
  {/if}
</div>

<style>
  .dnd-row {
    --row-light: var(--metal);
    display: flex;
    align-items: stretch;
    gap: 0;
    width: 100%;
    min-width: 0;
    min-block-size: var(--space-7);
    border: none;
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
    border-radius: 0;
    background: transparent;
    transition: background var(--speed) var(--ease);
  }

  .dnd-row-ember {
    --row-light: var(--ember);
  }

  .dnd-row-verdigris {
    --row-light: var(--verdigris);
  }

  .dnd-row:hover {
    background: var(--ground-veil);
  }

  .dnd-row-on,
  .dnd-row-on:hover {
    background: var(--metal-wash);
  }

  .dnd-row-press {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    flex: 1;
    min-width: 0;
    padding: var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    text-align: start;
    color: inherit;
    cursor: pointer;
    transition: transform var(--speed) var(--ease);
  }

  .dnd-row-press:active {
    transform: scale(0.99);
  }

  .dnd-row-press:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-row-face {
    display: block;
    flex: none;
    width: var(--space-6);
    height: var(--space-6);
    overflow: hidden;
    border-radius: var(--radius-sm);
    background: var(--ground-lift);
  }

  .dnd-row-face :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-row-head {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-0);
    min-width: 0;
  }

  .dnd-row-title {
    max-width: 100%;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--row-ink, var(--ink));
    transition: color var(--speed) var(--ease);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-row:hover .dnd-row-title {
    color: var(--row-ink, var(--metal-bright));
  }

  .dnd-row-on .dnd-row-title {
    color: var(--row-ink, var(--metal-bright));
  }

  .dnd-row-sub {
    max-width: 100%;
    font-size: var(--text-sm);
    color: var(--ink-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-row-cols {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-4);
    max-width: 100%;
    font-family: var(--font-body);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-row-mark {
    flex: none;
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }

  .dnd-row-on .dnd-row-mark {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-row-acts {
    display: flex;
    flex: none;
    align-self: center;
    align-items: center;
    gap: var(--space-1);
    padding-inline: var(--space-1) var(--space-2);
  }
</style>
