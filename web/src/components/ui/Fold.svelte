<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import Menu, { type MenuGroup } from './Menu.svelte'

  const {
    title,
    count,
    glyph,
    open: shown = false,
    empty = false,
    on = false,
    variant = 'band',
    size = 'md',
    ontoggle,
    acts,
    onact,
    children
  }: {
    /** The name written in the header. */
    title: string
    /** A figure written at the end of the header. */
    count?: string | number
    /** A mark drawn before the title. */
    glyph?: GlyphName
    /** Draws the body when it is set. */
    open?: boolean
    /** Holds nothing: the head is dimmed, has no caret and does not open. */
    empty?: boolean
    /** Marks the head as the page being read. */
    on?: boolean
    /** `band` is a header row, `row` a flush line in a list. */
    variant?: 'band' | 'row'
    /** `lg` is the taller header that heads a whole group of rows. */
    size?: 'md' | 'lg'
    /** Runs when the header is pressed. A fold with no body is a head alone: its glyph stands where the caret would. */
    ontoggle?: () => void
    /** What the head offers, kept behind three dots that show beside it on hover and focus. */
    acts?: MenuGroup[]
    /** Runs with the value of the action picked. */
    onact?: (value: string) => void
    /** What the fold holds. */
    children?: Snippet
  } = $props()

  const open = $derived(shown && !empty)
  const leaf = $derived(!children)
</script>

<section class="dnd-fold dnd-fold-{variant} dnd-fold-{size}" class:dnd-fold-marked={Boolean(glyph)} class:dnd-fold-open={open} class:dnd-fold-empty={empty} class:dnd-fold-leaf={leaf} class:dnd-fold-on={on}>
  <div class="dnd-fold-bar">
    <button type="button" class="dnd-fold-head" aria-expanded={empty || leaf ? undefined : open} aria-current={on ? 'page' : undefined} disabled={empty} onclick={ontoggle}>
      {#if !leaf}<span class="dnd-fold-caret" aria-hidden="true"></span>{/if}
      {#if glyph}<span class="dnd-fold-glyph"><Glyph name={glyph} size={size === 'lg' ? 'lg' : 'sm'} /></span>{/if}
      <span class="dnd-fold-title">{title}</span>
      {#if count !== undefined}
        <span class="dnd-fold-count">{count}</span>
      {/if}
    </button>
    {#if acts && acts.length > 0}
      <span class="dnd-fold-more"><Menu label="Actions for {title}" glyph="morevert" groups={acts} onpick={(value) => onact?.(value)} /></span>
    {/if}
  </div>

  {#if !leaf}
    <div class="dnd-fold-body" inert={!open} style:--fold-reach={typeof count === 'number' ? `max(${count + 1} * var(--fold-row) * 1.5, var(--space-8) * 16)` : undefined}>
      <div class="dnd-fold-inner">{@render children?.()}</div>
    </div>
  {/if}
</section>

<style>
  .dnd-fold {
    --fold-row: 2.5rem;
    --fold-caret: 0.4rem;
    display: grid;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-fold-bar {
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .dnd-fold-bar > .dnd-fold-head {
    flex: 1;
    min-width: 0;
  }

  .dnd-fold-more {
    display: flex;
    flex: none;
    opacity: 0;
    transition: opacity var(--speed) var(--ease);
  }

  .dnd-fold-bar:hover .dnd-fold-more,
  .dnd-fold-bar:focus-within .dnd-fold-more,
  .dnd-fold-more:has(:global([aria-expanded='true'])) {
    opacity: 1;
  }

  .dnd-fold-more :global(.dnd-iconbtn) {
    inline-size: calc(var(--fold-row) - var(--space-3));
    block-size: calc(var(--fold-row) - var(--space-3));
    padding: var(--space-1);
  }

  .dnd-fold-head {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    min-height: var(--fold-row);
    padding: 0 var(--space-1);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-fold-marked .dnd-fold-head {
    grid-template-columns: auto auto minmax(0, 1fr) auto;
  }

  .dnd-fold-leaf .dnd-fold-head {
    grid-template-columns: auto minmax(0, 1fr) auto;
  }

  .dnd-fold-leaf .dnd-fold-glyph {
    margin-inline-start: var(--space-1);
  }

  .dnd-fold-on .dnd-fold-head {
    background: var(--ground-veil);
    color: var(--metal-bright);
  }

  .dnd-fold-lg {
    --fold-row: 3rem;
    --fold-caret: 0.46rem;
  }

  .dnd-fold-lg .dnd-fold-head {
    gap: var(--space-3);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    letter-spacing: var(--tracking-tight);
  }

  .dnd-fold-lg .dnd-fold-count {
    font-size: var(--text-sm);
  }

  .dnd-fold-glyph {
    display: flex;
    color: var(--metal);
  }

  .dnd-fold-head:hover:not(:disabled) {
    background: var(--ground-veil);
  }

  .dnd-fold-head:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-fold-caret {
    width: var(--fold-caret);
    height: var(--fold-caret);
    margin-inline: var(--space-1);
    border-block-end: var(--border-width) solid var(--ink-faint);
    border-inline-end: var(--border-width) solid var(--ink-faint);
    transform: rotate(-45deg);
    transition: transform var(--speed) var(--ease), border-color var(--speed) var(--ease);
  }

  .dnd-fold-open .dnd-fold-caret {
    transform: rotate(45deg);
  }

  .dnd-fold-empty .dnd-fold-head {
    opacity: 0.5;
    cursor: default;
  }

  .dnd-fold-empty .dnd-fold-caret {
    visibility: hidden;
  }

  .dnd-fold-head:hover:not(:disabled) .dnd-fold-caret {
    border-color: var(--ink-dim);
  }

  .dnd-fold-title {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .dnd-fold-count {
    color: var(--ink-faint);
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    font-weight: 500;
  }

  .dnd-fold-body {
    --fold-open: 0;
    min-width: 0;
    max-height: calc(var(--fold-open) * var(--fold-reach, calc(var(--space-8) * 16)));
    overflow: hidden;
    transition: max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-fold-open .dnd-fold-body {
    --fold-open: 1;
  }

  .dnd-fold-inner {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
    opacity: 0;
    transition: opacity 0.3s var(--ease);
  }

  .dnd-fold-open .dnd-fold-inner {
    opacity: 1;
    padding-block: var(--space-1);
  }

  .dnd-fold-row {
    gap: 0;
  }

  .dnd-fold-row .dnd-fold-head {
    border-radius: 0;
  }

  .dnd-fold-row.dnd-fold-open .dnd-fold-inner {
    padding-block: 0 var(--space-3);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-fold-body,
    .dnd-fold-inner {
      transition: none;
    }
  }
</style>
