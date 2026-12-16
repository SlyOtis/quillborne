<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getSlug, putHash } from '$lib/navigation'
  import Button from './Button.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    title,
    note,
    count = 0,
    actions,
    children
  }: {
    /** The name written on the divide. */
    title: string
    /** A short line written beside the name. */
    note?: string
    /** How many things the body lists. A grid of them opens on its first row and a sliver of the next under a fade, with Show all under it when more rows wait behind the fold. */
    count?: number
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

  let open = $state(false)
</script>

<section class="dnd-section" class:dnd-section-folds={count > 0} aria-label={title}>
  <header class="dnd-section-divide">
    <h2 class="dnd-section-title" id={mark}>{title}</h2>
    {#if note}<span class="dnd-section-note">{note}</span>{/if}
    <span class="dnd-section-run"></span>
    {#if count > 0}
      <span class="dnd-section-more dnd-section-more-head" class:dnd-section-more-on={open}>
        <IconBtn title="{open ? 'Collapse' : 'Expand'} {title}" expanded={open} onclick={() => (open = !open)}><Glyph name={open ? 'fold' : 'unfold'} size="sm" /></IconBtn>
      </span>
    {/if}
    {@render actions?.()}
  </header>

  <div class="dnd-section-fold" class:dnd-section-shut={count > 0 && !open} style:--section-count={count}>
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

  .dnd-section-note {
    font-family: var(--font-body);
    font-size: var(--text-sm);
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
    timeline-scope: --section-more;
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
    --section-reach: calc(var(--section-step) * var(--section-count));
    max-height: calc(var(--section-peek) + var(--section-open) * max(var(--section-reach) - var(--section-peek), 0px));
    margin: calc(var(--section-bleed) * -1) calc(var(--section-bleed) * -1) 0;
    padding: var(--section-bleed) var(--section-bleed) 0;
    overflow: hidden;
    transition: max-height 0.48s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-section .dnd-section-shut > :global(:first-child) {
    -webkit-mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-row, 18rem) * 0.2), transparent);
    mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-row, 18rem) * 0.2), transparent);
    scroll-timeline: --section-more block;
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-section-folds .dnd-section-fold > :global(:first-child) {
      transition: none;
    }
  }

  .dnd-section-more {
    visibility: hidden;
    max-block-size: 0;
    max-inline-size: 0;
    overflow: hidden;
    animation: dnd-section-more linear both;
    animation-timeline: --section-more;
  }

  .dnd-section-more-head {
    display: flex;
    margin-inline-start: calc(var(--space-3) * -1);
  }

  .dnd-section-more-foot {
    display: flex;
    flex-direction: column;
    margin-block-start: calc(var(--space-4) * -1);
  }

  .dnd-section-more-on {
    animation: none;
    visibility: visible;
    max-block-size: none;
    max-inline-size: none;
    margin: 0;
  }

  @keyframes dnd-section-more {
    from,
    to {
      visibility: visible;
      max-block-size: none;
      max-inline-size: none;
      margin: 0;
    }
  }

  @supports not (animation-timeline: scroll()) {
    .dnd-section-more {
      visibility: visible;
      max-block-size: none;
      max-inline-size: none;
      margin: 0;
    }
  }
</style>
