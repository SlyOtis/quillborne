<script lang="ts" module>
  import type { GlyphName } from './Glyph.svelte'

  export type PageTabItem = {
    id: string
    label: string
    glyph?: GlyphName
  }
</script>

<script lang="ts">
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Menu, { type MenuGroup } from './Menu.svelte'

  const {
    value = null,
    tabs,
    glyph = 'scroll',
    addLabel = '',
    choices,
    onchange,
    onadd
  }: {
    /** Id of the tab currently open; the first tab reads as open without one. */
    value?: string | null
    /** Tabs rendered across the strip, in order. */
    tabs: PageTabItem[]
    /** Glyph used for a tab that carries none of its own. */
    glyph?: GlyphName
    /** Tooltip of the trailing add button; its presence adds the button. */
    addLabel?: string
    /** What the add button offers in a menu in place of adding at once; the pick reaches onadd. */
    choices?: MenuGroup['items']
    /** Runs with the id of the tab the reader picked. */
    onchange?: (id: string) => void
    /** Runs when the add button is pressed. */
    onadd?: (choice?: string) => void
  } = $props()

  let listEl = $state<HTMLElement>()
  let before = $state(false)
  let after = $state(false)

  const active = $derived(value ?? tabs[0]?.id ?? null)

  $effect(() => {
    const list = listEl
    const tab = list?.querySelectorAll<HTMLElement>('[role=tab]')[tabs.findIndex((one) => one.id === active)]
    if (!list || !tab) return
    const watch = new ResizeObserver(() => {
      measure()
      const box = list.getBoundingClientRect()
      const at = tab.getBoundingClientRect()
      if (box.width === 0 || (at.left >= box.left && at.right <= box.right)) return
      list.scrollBy({ left: at.left - box.left - (box.width - at.width) / 2 })
    })
    watch.observe(list)
    return () => watch.disconnect()
  })

  function measure() {
    const list = listEl
    if (!list) return
    before = list.scrollLeft > 1
    after = list.scrollLeft + list.clientWidth < list.scrollWidth - 1
  }

  function scrollBy(direction: number) {
    const list = listEl
    if (!list) return
    list.scrollBy({ left: direction * list.clientWidth * 0.7, behavior: 'smooth' })
  }
</script>

<div class="dnd-pagetab">
  {#if before || after}
    <IconBtn title="Earlier pages" disabled={!before} onclick={() => scrollBy(-1)}>
      <Glyph name="chevronleft" />
    </IconBtn>
  {/if}

  <div bind:this={listEl} class="dnd-pagetab-list" class:dnd-pagetab-list-before={before} class:dnd-pagetab-list-after={after} onscroll={measure}>
    <div class="dnd-pagetab-tabs" role="tablist">
      {#each tabs as tab (tab.id)}
        <button
          type="button"
          role="tab"
          aria-selected={tab.id === active}
          class="dnd-pagetab-item"
          class:dnd-pagetab-item-on={tab.id === active}
          title={tab.label}
          onclick={() => onchange?.(tab.id)}
        >
          <span class="dnd-pagetab-glyph"><Glyph name={tab.glyph ?? glyph} /></span>
          <span class="dnd-pagetab-label">{tab.label}</span>
        </button>
      {/each}
    </div>
  </div>

  {#if before || after}
    <IconBtn title="Later pages" disabled={!after} onclick={() => scrollBy(1)}>
      <Glyph name="chevronright" />
    </IconBtn>
  {/if}

  {#if addLabel && choices}
    <Menu label={addLabel} title={addLabel} glyph="add" groups={[{ title: addLabel, items: choices }]} onpick={(choice) => onadd?.(choice)} />
  {:else if addLabel}
    <IconBtn title={addLabel} onclick={() => onadd?.()}>
      <Glyph name="add" />
    </IconBtn>
  {/if}
</div>

<style>
  .dnd-pagetab {
    font-size: 0.875rem;
    container-type: inline-size;
    display: flex;
    align-items: center;
    gap: var(--space-1);
    width: 100%;
    min-width: 0;
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--metal) 35%, transparent);
  }

  :global(.dnd-rail) .dnd-pagetab {
    border-block-end: none;
  }

  .dnd-pagetab-list {
    --pagetab-fade-start: 0rem;
    --pagetab-fade-end: 0rem;
    display: flex;
    align-items: stretch;
    align-self: flex-end;
    flex: 1 1 auto;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
    -webkit-mask-image: linear-gradient(90deg, transparent 0, var(--ground) var(--pagetab-fade-start), var(--ground) calc(100% - var(--pagetab-fade-end)), transparent 100%);
    mask-image: linear-gradient(90deg, transparent 0, var(--ground) var(--pagetab-fade-start), var(--ground) calc(100% - var(--pagetab-fade-end)), transparent 100%);
  }

  .dnd-pagetab-list-before {
    --pagetab-fade-start: var(--space-6);
  }

  .dnd-pagetab-list-after {
    --pagetab-fade-end: var(--space-6);
  }

  .dnd-pagetab-list::-webkit-scrollbar {
    display: none;
  }

  .dnd-pagetab-tabs {
    display: flex;
    align-items: stretch;
    gap: var(--space-1);
    flex: 1 0 auto;
  }

  .dnd-pagetab-item {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    flex: 0 0 auto;
    min-width: 0;
    position: relative;
    isolation: isolate;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: 0;
    background: transparent;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xs);
    font-weight: 600;
    line-height: 1.5;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    white-space: nowrap;
    color: var(--ink-faint);
    cursor: pointer;
    transition: color var(--speed) var(--ease), background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-pagetab-item::before {
    content: '';
    position: absolute;
    inset: var(--space-1) var(--space-0);
    z-index: -1;
    border-radius: var(--radius-sm);
    background: transparent;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-pagetab-item:hover {
    background: none;
    color: var(--ink);
  }

  .dnd-pagetab-item:hover::before {
    background: var(--ground-veil);
  }

  .dnd-pagetab-item:active {
    transform: scale(0.98);
  }

  .dnd-pagetab-item-on,
  .dnd-pagetab-item-on:hover {
    background: none;
    color: var(--metal-bright);
  }

  .dnd-pagetab-item-on::before,
  .dnd-pagetab-item-on:hover::before {
    background: var(--metal-wash);
  }

  .dnd-pagetab-item:focus-visible {
    box-shadow: var(--focus-ring);
  }

  .dnd-pagetab-glyph {
    display: flex;
    flex: none;
    color: inherit;
  }

  .dnd-pagetab-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  @container (max-width: 36rem) {
    .dnd-pagetab-tabs {
      flex: 1 1 auto;
    }

    .dnd-pagetab-item {
      flex: 1 1 0;
      justify-content: center;
      padding-inline: var(--space-2);
    }

    .dnd-pagetab-label {
      position: absolute;
      inline-size: var(--border-hair);
      block-size: var(--border-hair);
      clip-path: inset(50%);
      white-space: nowrap;
    }
  }
</style>
