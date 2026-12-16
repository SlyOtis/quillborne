<script lang="ts">
  import type { Snippet } from 'svelte'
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
    /** How many things the body lists. Anything past its first row opens folded under a fade, with Show all under it. */
    count?: number
    /** Controls placed at the tail of the divide, after the fold. */
    actions?: Snippet
    /** What the section holds. */
    children: Snippet
  } = $props()

  let open = $state(false)
  let fold = $state<HTMLElement>()
  let row = $state(0)
  let all = $state(0)
  const more = $derived(count > 0 && all > row + 1)

  $effect(() => {
    const box = fold
    if (!box || count === 0) return
    const read = () => {
      const list = box.firstElementChild
      row = getRow(box)
      all = list instanceof HTMLElement ? list.offsetHeight : 0
    }
    const size = new ResizeObserver(read)
    const watch = () => {
      size.disconnect()
      size.observe(box)
      if (box.firstElementChild) size.observe(box.firstElementChild)
      read()
    }
    const swap = new MutationObserver(watch)
    swap.observe(box, { childList: true })
    watch()
    return () => {
      size.disconnect()
      swap.disconnect()
    }
  })

  $effect(() => {
    const box = fold
    if (!box) return
    const shut = more && !open
    void row
    const items = getItems(box)
    const top = items[0]?.offsetTop
    for (const one of items) one.inert = shut && one.offsetTop !== top
  })

  function getItems(box: HTMLElement) {
    const list = box.firstElementChild
    return list instanceof HTMLElement ? [...list.children].filter((one): one is HTMLElement => one instanceof HTMLElement) : []
  }

  function getRow(box: HTMLElement) {
    const list = box.firstElementChild
    if (!(list instanceof HTMLElement)) return 0
    const items = getItems(box)
    if (items.length === 0) return list.offsetHeight
    const top = items[0].offsetTop
    const base = items[0].offsetParent === list ? 0 : list.offsetTop
    return Math.max(...items.filter((one) => one.offsetTop === top).map((one) => one.offsetTop + one.offsetHeight)) - base
  }
</script>

<section class="dnd-section" aria-label={title}>
  <header class="dnd-section-divide">
    <h2 class="dnd-section-title">{title}</h2>
    {#if note}<span class="dnd-section-note">{note}</span>{/if}
    <span class="dnd-section-run"></span>
    {#if more}
      <IconBtn title="{open ? 'Collapse' : 'Expand'} {title}" expanded={open} onclick={() => (open = !open)}><Glyph name={open ? 'fold' : 'unfold'} size="sm" /></IconBtn>
    {/if}
    {@render actions?.()}
  </header>

  <div bind:this={fold} class="dnd-section-fold" class:dnd-section-shut={more && !open} style:--section-row="{row}px" style:--section-all={all > 0 ? `calc(${all}px + 2 * var(--section-bleed))` : undefined}>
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
    --section-rest: calc(var(--section-bleed) + var(--section-row, 0px) + var(--section-fade));
    min-width: 0;
    max-height: var(--section-all, none);
    margin: calc(var(--section-bleed) * -1);
    padding: var(--section-bleed);
    overflow: hidden;
    transition: max-height 0.48s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-section-shut {
    max-height: var(--section-rest);
    -webkit-mask-image: linear-gradient(180deg, var(--ground-deep) calc(var(--section-bleed) + var(--section-row, 0px)), transparent var(--section-rest));
    mask-image: linear-gradient(180deg, var(--ground-deep) calc(var(--section-bleed) + var(--section-row, 0px)), transparent var(--section-rest));
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-section-fold {
      transition: none;
    }
  }
</style>
