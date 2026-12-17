<script lang="ts">
  import type { Snippet } from 'svelte'
  import { collapse } from '$lib/collapse'
  import { getSlug, putHash } from '$lib/navigation'
  import Button from './Button.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    title,
    note,
    peek = false,
    name,
    actions,
    children
  }: {
    /** The name written on the divide. */
    title: string
    /** A short line written beside the name. */
    note?: string
    /** The body is a grid that, when it runs past its first row, opens on that row and a sliver of the next under a fade, with Show all under it. */
    peek?: boolean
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

  let open = $state(false)
  let sliver = $state(0)
  const more = $derived(sliver > 0)

  function getRows(body: HTMLElement) {
    const cards = [...(body.firstElementChild?.children ?? [])].map((card) => card.getBoundingClientRect())
    const first = cards[0]
    const next = first && cards.find((card) => card.top >= first.bottom)
    if (!next) return { reach: body.scrollHeight, sliver: 0 }
    return { reach: next.top - body.getBoundingClientRect().top + first.height * 0.2, sliver: first.height * 0.2 }
  }

  function measureRows(body: HTMLElement) {
    sliver = getRows(body).sliver
  }
</script>

<section class="dnd-section" aria-label={title}>
  <header class="dnd-section-divide">
    <h2 class="dnd-section-title" id={mark}>{#if name}{@render name()}{:else}{title}{/if}</h2>
    <span class="dnd-section-run"></span>
    {#if note}<span class="dnd-section-note">{note}</span>{/if}
    {#if more}
      <IconBtn title="{open ? 'Collapse' : 'Expand'} {title}" expanded={open} onclick={() => (open = !open)}><Glyph name={open ? 'fold' : 'unfold'} /></IconBtn>
    {/if}
    {@render actions?.()}
  </header>

  <div class="dnd-section-fold" class:dnd-section-shut={more && !open} style:--section-sliver="{sliver}px" use:collapse={{ open: open || !peek, closed: (body) => getRows(body).reach, onmeasure: peek ? measureRows : undefined }}>
    {@render children()}
  </div>

  {#if more && !open}
    <Button variant="plain" size="sm" fill onclick={() => (open = true)}>Show all</Button>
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

  .dnd-section-fold {
    --section-bleed: var(--space-4);
    margin: calc(var(--section-bleed) * -1);
    padding: var(--section-bleed);
  }

  .dnd-section-shut {
    -webkit-mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-sliver)), transparent);
    mask-image: linear-gradient(180deg, var(--ground-deep) calc(100% - var(--section-sliver)), transparent);
  }
</style>
