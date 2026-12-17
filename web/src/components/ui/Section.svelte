<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getSlug, putHash } from '$lib/navigation'
  import Button from './Button.svelte'
  import Glyph, { ACTION_GLYPHS } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  let {
    title,
    note,
    count = 0,
    open = $bindable(false),
    seat,
    name,
    actions,
    children
  }: {
    /** The name written on the divide. */
    title: string
    /** A short line written beside the name. */
    note?: string
    /** How many things the body lists. A grid of them that runs past its first row opens on that row and a sliver of the next under a fade, with Show all under it. */
    count?: number
    /** Whether a folded grid shows all it holds; bound by a page that opens it to reach a mark inside. */
    open?: boolean
    /** The narrowest a card in its grid stands, a length on the space scale; the columns it gives decide whether the grid runs past its first row. */
    seat?: string
    /** Drawn as the name in place of the title text, for a name made of its own controls; the title still names the section for a reader. */
    name?: Snippet
    /** Controls placed at the tail of the divide, after the fold. */
    actions?: Snippet
    /** What the section holds. */
    children: Snippet
  } = $props()

  const mark = $derived(getSlug(title))
  let seen: boolean | null = null

  $effect(() => {
    const now = open
    if (seen === false && now) putHash(mark)
    seen = now
  })
</script>

<section class="dnd-section" class:dnd-section-folds={count > 0} aria-label={title} style:--section-count={count} style:--section-seat={seat}>
  <header class="dnd-section-divide">
    <h2 class="dnd-section-title" id={mark}>{#if name}{@render name()}{:else}{title}{/if}</h2>
    <span class="dnd-section-run"></span>
    {#if note}<span class="dnd-section-note">{note}</span>{/if}
    {#if count > 0}
      <span class="dnd-section-more dnd-section-more-head" class:dnd-section-more-on={open}>
        <IconBtn title="{open ? 'Collapse' : 'Expand'} {title}" expanded={open} onclick={() => (open = !open)}><Glyph name={ACTION_GLYPHS.fold} /></IconBtn>
      </span>
    {/if}
    {@render actions?.()}
  </header>

  <div class="dnd-section-fold" class:dnd-section-shut={count > 0 && !open}>
    {@render children()}
  </div>

  {#if count > 0 && !open}
    <span class="dnd-section-more dnd-section-more-foot">
      <Button variant="plain" size="sm" fill onclick={() => (open = true)}>Show all</Button>
    </span>
  {/if}
</section>

<style>
  .dnd-section {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
  }

  .dnd-section-divide {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-3);
    min-width: 0;
  }

  .dnd-section-title {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.2;
    color: var(--ink);
  }

  .dnd-section-title::before {
    content: '';
    width: 0.38em;
    aspect-ratio: 1;
    background: var(--metal);
    transform: rotate(45deg);
  }

  .dnd-section-fold :global(.dnd-section-title) {
    font-size: var(--text-lg);
  }

  .dnd-section-note {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    white-space: nowrap;
    color: var(--ink-faint);
  }

  .dnd-section-run {
    flex: 1;
    min-width: 0;
    align-self: center;
    height: 0.45rem;
    background: color-mix(in srgb, var(--metal) 55%, transparent);
    -webkit-mask:
      var(--mark-diamond) right center / 0.45rem no-repeat,
      linear-gradient(90deg, var(--ink), transparent) left center / calc(100% - 0.8rem) var(--border-hair) no-repeat;
    mask:
      var(--mark-diamond) right center / 0.45rem no-repeat,
      linear-gradient(90deg, var(--ink), transparent) left center / calc(100% - 0.8rem) var(--border-hair) no-repeat;
  }

  .dnd-section-divide > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-faint);
  }

  .dnd-section-divide > :global(.dnd-iconbtn:hover:not(:disabled)) {
    --icon-tone: var(--ink);
  }

  .dnd-section-folds {
    container-type: inline-size;
  }

  .dnd-section-folds > * {
    --section-cols: max(1, round(down, (100cqi + var(--space-4)) / (var(--section-seat, 100cqi) + var(--space-4)), 1));
    --section-more: clamp(0, var(--section-count) - var(--section-cols), 1);
  }

  .dnd-section-fold {
    --section-bleed: var(--space-4);
    --section-open: 1;
    min-width: 0;
    margin: calc(var(--section-bleed) * -1);
    padding: var(--section-bleed);
  }

  .dnd-section-shut {
    --section-open: 0;
  }

  .dnd-section-folds .dnd-section-fold > :global(:first-child) {
    --section-step: calc(var(--section-row, 18rem) + var(--section-gap, var(--space-4)));
    --section-peek: calc(var(--section-row, 18rem) * 1.2 + var(--section-gap, var(--space-4)));
    --section-reach: calc(var(--section-step) * (round(up, var(--section-count) / var(--section-cols, 1), 1) + 0.5));
    max-height: calc(var(--section-peek) + max(var(--section-open), 1 - var(--section-more)) * max(var(--section-reach) - var(--section-peek), 0px));
    margin: calc(var(--section-bleed) * -1) calc(var(--section-bleed) * -1) 0;
    padding: var(--section-bleed) var(--section-bleed) 0;
    overflow: hidden;
    transition: max-height 0.48s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-section .dnd-section-shut > :global(:first-child) {
    -webkit-mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-row, 18rem) * 0.2 * var(--section-more)), transparent calc(100% + (1 - var(--section-more)) * 1px));
    mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-row, 18rem) * 0.2 * var(--section-more)), transparent calc(100% + (1 - var(--section-more)) * 1px));
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-section-folds .dnd-section-fold > :global(:first-child) {
      transition: none;
    }
  }

  .dnd-section-more {
    display: flex;
    overflow: hidden;
    animation: dnd-section-more 1s step-end both paused;
    animation-delay: calc(var(--section-more) * -1s);
  }

  .dnd-section-more-head {
    --section-pull-x: calc(var(--space-3) * -1);
  }

  .dnd-section-more-foot {
    --section-pull-y: calc(var(--space-4) * -1);
    flex-direction: column;
  }

  .dnd-section-more-on {
    animation: none;
  }

  @keyframes dnd-section-more {
    from {
      visibility: hidden;
      max-block-size: 0;
      max-inline-size: 0;
      margin-inline-start: var(--section-pull-x, 0);
      margin-block-start: var(--section-pull-y, 0);
    }

    to {
      visibility: visible;
      max-block-size: none;
      max-inline-size: none;
      margin: 0;
    }
  }
</style>
