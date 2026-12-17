<script lang="ts">
  import type { Snippet } from 'svelte'
  import { collapse } from '$lib/collapse'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Menu, { type MenuGroup } from './Menu.svelte'

  const {
    title,
    count,
    glyph,
    open: shown = false,
    empty = false,
    folds = true,
    used = false,
    on = false,
    variant = 'band',
    size = 'md',
    ontoggle,
    menu,
    acts,
    meta,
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
    /** Whether the body holds anything this time; false draws the head alone, with no caret, as a row with nothing under it. */
    folds?: boolean
    /** Marks the row as spent for now: its ink dims, nothing else changes. */
    used?: boolean
    /** Marks the head as the page being read. */
    on?: boolean
    /** `band` is a header row, `row` a flush line in a list. */
    variant?: 'band' | 'row'
    /** `lg` is the taller header that heads a whole group of rows. */
    size?: 'md' | 'lg'
    /** Runs when the header is pressed. A fold with no body is a head alone: its glyph stands where the caret would. */
    ontoggle?: () => void
    /** What the head offers, kept behind three dots that show beside it on hover and focus. */
    menu?: MenuGroup[]
    /** The one act that stands at the end of the head, a bare icon button, the rest kept in `menu`. */
    acts?: Snippet
    /** What stands on a second line under the head, kept while the fold is shut. */
    meta?: Snippet
    /** Runs with the value of the action picked. */
    onact?: (value: string, step?: number) => void
    /** What the fold holds. */
    children?: Snippet
  } = $props()

  const open = $derived(shown && !empty)
  const leaf = $derived(!children || !folds)
</script>

<section class="dnd-fold dnd-fold-{variant} dnd-fold-{size}" class:dnd-fold-open={open} class:dnd-fold-empty={empty} class:dnd-fold-leaf={leaf} class:dnd-fold-used={used} class:dnd-fold-on={on}>
  <div class="dnd-fold-bar">
    {#if !leaf}
      <span class="dnd-fold-chevron">
        <IconBtn title="{open ? 'Fold' : 'Unfold'} {title}" expanded={open} disabled={empty} onclick={ontoggle}><Glyph name="chevrondown" /></IconBtn>
      </span>
    {/if}
    <button type="button" class="dnd-fold-head" aria-expanded={empty || leaf ? undefined : open} aria-current={on ? 'page' : undefined} disabled={empty} onclick={ontoggle}>
      {#if glyph}<span class="dnd-fold-glyph"><Glyph name={glyph} /></span>{/if}
      <span class="dnd-fold-title">{title}</span>
      {#if count !== undefined}
        <span class="dnd-fold-count">{count}</span>
      {/if}
    </button>
    {#if menu && menu.length > 0}
      <span class="dnd-fold-more"><Menu label="Actions for {title}" glyph="morevert" groups={menu} onpick={(value, step) => onact?.(value, step)} /></span>
    {/if}
    {#if acts}
      <span class="dnd-fold-acts">{@render acts()}</span>
    {/if}
  </div>

  {#if meta}
    <div class="dnd-fold-meta">{@render meta()}</div>
  {/if}

  {#if !leaf}
    <div class="dnd-fold-body" inert={!open} use:collapse={{ open }}>
      <div class="dnd-fold-inner">{@render children?.()}</div>
    </div>
  {/if}
</section>

<style>
  .dnd-fold {
    --fold-step: 1.5em;
    --fold-row: 1.75em;
    --fold-pad: var(--space-2);
    display: grid;
    gap: var(--space-1);
    min-width: 0;
    font-size: var(--text-sm);
  }

  .dnd-fold-bar {
    display: flex;
    align-items: center;
    min-width: 0;
    min-height: var(--fold-row);
  }

  .dnd-fold-chevron {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: var(--fold-step);
  }

  .dnd-fold-chevron :global(.dnd-iconbtn),
  .dnd-fold-more :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-faint);
  }

  .dnd-fold-more {
    --more-open: 0;
    display: flex;
    flex: none;
    max-width: calc(var(--more-open) * 1.5em);
    overflow: hidden;
    opacity: var(--more-open);
    transition: max-width var(--speed) var(--ease), opacity var(--speed) var(--ease);
  }

  .dnd-fold-bar:hover .dnd-fold-more,
  .dnd-fold-bar:focus-within .dnd-fold-more,
  .dnd-fold-more:has(:global([aria-expanded='true'])) {
    --more-open: 1;
  }

  .dnd-fold-head {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    min-height: var(--fold-row);
    padding: 0 var(--space-2) 0 var(--fold-pad);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--ink);
    font-family: var(--font-body);
    font-size: inherit;
    font-weight: 600;
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-fold-head:not(:has(.dnd-fold-glyph)) {
    padding-inline-start: calc(var(--fold-pad) + (var(--fold-step) - 0.875em) / 2);
  }

  .dnd-fold-glyph {
    display: flex;
    flex: none;
    color: var(--ink-faint);
    transition: color var(--speed) var(--ease);
  }

  .dnd-fold-glyph :global(svg) {
    width: 0.875em;
    height: 0.875em;
  }

  .dnd-fold-leaf .dnd-fold-glyph {
    justify-content: center;
    inline-size: var(--fold-step);
  }

  .dnd-fold-head:hover:not(:disabled),
  .dnd-fold-head:hover:not(:disabled) .dnd-fold-glyph {
    color: var(--metal-bright);
  }

  .dnd-fold-head:hover:not(:disabled) {
    background: var(--ground-veil);
  }

  .dnd-fold-on .dnd-fold-head,
  .dnd-fold-on .dnd-fold-glyph {
    color: var(--metal-bright);
  }

  .dnd-fold-on .dnd-fold-head {
    background: var(--metal-wash);
  }

  .dnd-fold-head:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-fold-lg {
    font-size: var(--text-lg);
  }

  .dnd-fold-lg .dnd-fold-head {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    letter-spacing: var(--tracking-tight);
  }

  .dnd-fold-empty .dnd-fold-head {
    opacity: 0.5;
    cursor: default;
  }

  .dnd-fold-empty .dnd-fold-chevron {
    visibility: hidden;
  }

  .dnd-fold-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .dnd-fold-count {
    flex: none;
    color: var(--ink-faint);
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    font-weight: 500;
  }

  .dnd-fold-row .dnd-fold-inner {
    padding-inline-start: calc(var(--fold-step) + var(--fold-pad));
  }

  .dnd-fold-meta {
    min-width: 0;
    padding-inline-start: calc(var(--fold-step) + var(--fold-pad));
  }

  .dnd-fold-leaf .dnd-fold-meta {
    padding-inline-start: var(--fold-pad);
  }

  .dnd-fold-inner {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
    padding-block: var(--space-1);
    opacity: 0;
    transition: opacity 0.3s var(--ease);
  }

  .dnd-fold-open .dnd-fold-inner {
    opacity: 1;
  }

  .dnd-fold-row {
    gap: 0;
  }

  .dnd-fold-used .dnd-fold-head,
  .dnd-fold-used .dnd-fold-glyph {
    color: var(--ink-faint);
  }

  .dnd-fold-acts {
    display: flex;
    flex: none;
    align-items: center;
  }

  .dnd-fold-row .dnd-fold-bar {
    border-radius: var(--radius-sm);
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-fold-row .dnd-fold-bar:hover {
    background: var(--ground-veil);
  }

  .dnd-fold-row .dnd-fold-head:hover:not(:disabled) {
    background: none;
  }

  .dnd-fold-row .dnd-fold-inner {
    padding-block: 0 var(--space-1);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-fold-inner {
      transition: none;
    }
  }
</style>
