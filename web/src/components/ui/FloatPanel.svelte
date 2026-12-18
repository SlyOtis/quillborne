<script lang="ts">
  import type { Snippet } from 'svelte'
  import { collapse } from '$lib/collapse'
  import { putQuery, query } from '$lib/navigation'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    title,
    side = 'end',
    openKey,
    id = 'open',
    glyph,
    docked = false,
    actions,
    children
  }: {
    /** The name written in the panel's head. */
    title: string
    /** The corner of the map the panel floats in: `start` the top left, `end` the top right. */
    side?: 'start' | 'end'
    /** The address key that holds the panel open. */
    openKey: string
    /** The value of the key while this panel stands open, so two panels of the same kind open apart. */
    id?: string
    /** The mark drawn before the title. */
    glyph?: GlyphName
    /** Drawn in a drawer rather than over the map: it fills its place and stands open. */
    docked?: boolean
    /** Controls set in the head before the fold. */
    actions?: Snippet
    /** What the panel holds. */
    children?: Snippet
  } = $props()

  const open = $derived(docked || $query.get(openKey) === id)

  function toggle() {
    putQuery({ [openKey]: open ? null : id })
  }
</script>

<div class="dnd-floatpanel dnd-floatpanel-{side}" class:dnd-floatpanel-docked={docked} role="region" aria-label={title}>
  <header class="dnd-floatpanel-head">
    {#if glyph}<Glyph name={glyph} />{/if}
    <span class="dnd-floatpanel-title">{title}</span>
    {@render actions?.()}
    {#if !docked}
      <IconBtn title={open ? `Collapse ${title}` : `Expand ${title}`} expanded={open} onclick={toggle}>
        <Glyph name="chevrondown" />
      </IconBtn>
    {/if}
  </header>

  <div class="dnd-floatpanel-fold" use:collapse={{ open }}>
    <div class="dnd-scroll dnd-floatpanel-body" inert={!open}>
      {@render children?.()}
    </div>
  </div>
</div>

<style>
  .dnd-floatpanel {
    position: absolute;
    top: var(--space-3);
    z-index: 6;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    inline-size: min(var(--size-chat-max), calc(50% - var(--space-5)));
    max-block-size: calc(100% - var(--space-6));
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    box-shadow: var(--shadow-lg);
    color: var(--ink);
    overflow: hidden;
  }

  .dnd-floatpanel-end {
    right: var(--space-3);
  }

  .dnd-floatpanel-start {
    left: var(--space-3);
  }

  .dnd-floatpanel-docked {
    position: static;
    inline-size: 100%;
    max-block-size: 100%;
    block-size: 100%;
    border-radius: 0;
    box-shadow: none;
  }

  .dnd-floatpanel-fold {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .dnd-floatpanel-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
    color: var(--metal);
  }

  .dnd-floatpanel-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-floatpanel-body {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-height: 0;
    overflow-y: auto;
    padding: 0 var(--space-3) var(--space-3);
  }
</style>
