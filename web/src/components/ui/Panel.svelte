<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getSlug } from '$lib/navigation'

  const {
    title,
    pad = 'md',
    span = 'one',
    actions,
    children
  }: {
    /** The name written at the head of the panel. */
    title: string
    /** Sets the room inside the scrolling body. */
    pad?: 'none' | 'sm' | 'md'
    /** How many columns the panel takes when it sits in a grid. */
    span?: 'one' | 'two'
    /** Controls placed at the tail of the header. */
    actions?: Snippet
    /** The scrolling body of the panel. */
    children?: Snippet
  } = $props()
</script>

<section class="dnd-panel dnd-panelbox dnd-panelbox-pad-{pad} dnd-panelbox-span-{span}" aria-label={title}>
  <header class="dnd-panelbox-head">
    <h2 class="dnd-heading dnd-panelbox-title" id={getSlug(title)}>{title}</h2>
    {#if actions}
      <div class="dnd-panelbox-actions">{@render actions()}</div>
    {/if}
  </header>

  <div class="dnd-scroll dnd-panelbox-body">
    {@render children?.()}
  </div>
</section>

<style>
  .dnd-panelbox-span-two {
    grid-column: span 2;
  }

  .dnd-panelbox {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    height: 100%;
    min-height: 0;
    overflow: hidden;
    border-radius: var(--radius-lg);
  }

  .dnd-panelbox-head {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: var(--space-2) var(--space-3);
    padding: var(--space-4) var(--space-5) 0;
  }

  .dnd-panelbox-title {
    min-width: 0;
    font-size: var(--text-lg);
  }

  .dnd-panelbox-actions {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-panelbox-body {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-height: 0;
  }

  .dnd-panelbox-pad-none .dnd-panelbox-body {
    padding: 0;
  }

  .dnd-panelbox-pad-sm .dnd-panelbox-body {
    padding: var(--space-3);
  }

  .dnd-panelbox-pad-md .dnd-panelbox-body {
    padding: var(--space-4) var(--space-5) var(--space-5);
  }
</style>
