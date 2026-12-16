<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getSlug, putHash } from '$lib/navigation'
  import Button from './Button.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import { unfold } from '$lib/unfold'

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
    /** How many things the body lists. Anything there can be folded to its first row under a fade, with Show all under it. */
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

  let open = $state(true)
  let fold = $state<HTMLElement>()
  let row = $state(0)

  $effect(() => {
    const box = fold
    if (!box || count === 0) return
    const watch = new ResizeObserver(() => (row = getRow(box)))
    watch.observe(box)
    return () => watch.disconnect()
  })

  function getRow(box: HTMLElement) {
    const list = box.firstElementChild
    if (!(list instanceof HTMLElement)) return 0
    const items = [...list.children].filter((one): one is HTMLElement => one instanceof HTMLElement)
    if (items.length === 0) return list.offsetHeight
    const top = items[0].offsetTop
    const base = items[0].offsetParent === list ? 0 : list.offsetTop
    return Math.max(...items.filter((one) => one.offsetTop === top).map((one) => one.offsetTop + one.offsetHeight)) - base
  }
</script>

<section class="dnd-section" aria-label={title}>
  <header class="dnd-section-divide">
    <h2 class="dnd-section-title" id={mark}>{title}</h2>
    {#if note}<span class="dnd-section-note">{note}</span>{/if}
    <span class="dnd-section-run"></span>
    {#if count > 0}
      <IconBtn title="{open ? 'Collapse' : 'Expand'} {title}" onclick={() => (open = !open)}><Glyph name={open ? 'fold' : 'unfold'} size="sm" /></IconBtn>
    {/if}
    {@render actions?.()}
  </header>

  <div bind:this={fold} class="dnd-section-fold" class:dnd-section-shut={!open} style:--section-row="{row}px" use:unfold={open}>
    {@render children()}
  </div>

  {#if !open}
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

  .dnd-section-fold {
    --section-bleed: var(--space-4);
    --section-fade: calc(var(--space-8) * 1.5);
    --unfold-rest: calc(var(--section-bleed) + var(--section-row, 0px) + var(--section-fade));
    --unfold-time: 0.48s;
    min-width: 0;
    margin: calc(var(--section-bleed) * -1);
    padding: var(--section-bleed);
  }

  .dnd-section-shut {
    -webkit-mask-image: linear-gradient(180deg, var(--ground-deep) calc(var(--section-bleed) + var(--section-row, 0px)), transparent var(--unfold-rest));
    mask-image: linear-gradient(180deg, var(--ground-deep) calc(var(--section-bleed) + var(--section-row, 0px)), transparent var(--unfold-rest));
  }
</style>
