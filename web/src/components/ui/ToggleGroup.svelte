<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    label,
    side = 'start',
    actions,
    children
  }: {
    /** The accessible name of the group. */
    label: string
    /** Side the actions strip attaches to; `start` keeps the toggles at the end of the group. */
    side?: 'start' | 'end'
    /** The controls fused to the toggles on `side`, `IconBtn`s drawn in the group's own design. */
    actions?: Snippet
    /** The toggles, each an `IconBtn` carrying its own `active` state. */
    children?: Snippet
  } = $props()
</script>

<div class="dnd-togglegroup dnd-togglegroup-{side}" role="group" aria-label={label}>
  {#if actions}
    <div class="dnd-togglegroup-acts">{@render actions()}</div>
  {/if}
  {#if children}
    <div class="dnd-togglegroup-toggle">{@render children()}</div>
  {/if}
</div>

<style>
  .dnd-togglegroup {
    --togglegroup-radius: var(--radius-md);
    display: flex;
    align-items: stretch;
    align-self: center;
    block-size: 2.25rem;
    min-width: 0;
    font-size: 0.875rem;
  }

  .dnd-togglegroup-acts,
  .dnd-togglegroup-toggle {
    font-size: var(--text-sm);
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .dnd-togglegroup-acts {
    gap: var(--space-1);
    padding: 0 var(--space-1);
    padding-inline-end: calc(var(--togglegroup-radius) + var(--space-1));
    margin-inline-end: calc(-1 * var(--togglegroup-radius));
    border-radius: var(--togglegroup-radius) 0 0 var(--togglegroup-radius);
    background: var(--ground-veil);
    color: var(--ink);
  }

  .dnd-togglegroup-acts:empty {
    display: none;
  }

  .dnd-togglegroup-end .dnd-togglegroup-acts {
    order: 1;
    padding: 0 var(--space-1);
    padding-inline-start: calc(var(--togglegroup-radius) + var(--space-1));
    margin-inline: calc(-1 * var(--togglegroup-radius)) 0;
    border-radius: 0 var(--togglegroup-radius) var(--togglegroup-radius) 0;
  }

  .dnd-togglegroup:not(:has(> .dnd-togglegroup-toggle > *)) .dnd-togglegroup-acts {
    padding: 0 var(--space-1);
    margin: 0;
    border-radius: var(--togglegroup-radius);
  }

  .dnd-togglegroup-toggle {
    position: relative;
    z-index: 1;
    flex: none;
    align-items: stretch;
    overflow: hidden;
    border-radius: var(--togglegroup-radius);
    background: var(--ground-lift);
  }

  .dnd-togglegroup-toggle:not(:has(> *)) {
    display: none;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-dim);
    aspect-ratio: 1;
    inline-size: auto;
    block-size: 100%;
    max-block-size: none;
    padding: 0;
    border: none;
    border-radius: 0;
    background: transparent;
  }

  .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
    border-radius: var(--radius-pill);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn.dnd-iconbtn),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn.dnd-iconbtn) {
    min-inline-size: 0;
    min-block-size: 0;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:first-child) {
    border-start-start-radius: inherit;
    border-end-start-radius: inherit;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:last-child) {
    border-start-end-radius: inherit;
    border-end-end-radius: inherit;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn > svg) {
    inline-size: calc(var(--size-icon) * 0.7);
    block-size: calc(var(--size-icon) * 0.7);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:focus-visible) {
    box-shadow: inset 0 0 0 calc(var(--border-hair) * 2) var(--metal-bright);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:hover:not(:disabled):not(.dnd-iconbtn-on)),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn:hover:not(:disabled):not(.dnd-iconbtn-on)) {
    --icon-tone: var(--ink);
    background: var(--ground-veil);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn.dnd-iconbtn-on) {
    --icon-tone: var(--metal-bright);
    background: var(--metal-wash);
  }

  .dnd-togglegroup-acts > :global(.dnd-iconbtn.dnd-iconbtn-on) {
    --icon-tone: var(--ink);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:hover > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn:hover > svg) {
    filter: none;
  }
</style>
