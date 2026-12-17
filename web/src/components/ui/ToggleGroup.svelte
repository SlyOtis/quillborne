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
    --togglegroup-line: color-mix(in srgb, var(--ink) 10%, transparent);
    display: flex;
    align-items: stretch;
    align-self: center;
    block-size: max-content;
    min-width: 0;
    font-size: var(--text-sm);
  }

  .dnd-togglegroup-acts,
  .dnd-togglegroup-toggle {
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .dnd-togglegroup-acts {
    gap: var(--space-2);
    padding: 0 var(--space-2);
    padding-inline-end: calc(var(--togglegroup-radius) + var(--space-2));
    margin-inline-end: calc(-1 * var(--togglegroup-radius));
    border: var(--border-hair) solid var(--togglegroup-line);
    border-inline-end: none;
    border-radius: var(--togglegroup-radius) 0 0 var(--togglegroup-radius);
    background: var(--ground-veil);
    color: var(--ink);
  }

  .dnd-togglegroup-acts:empty {
    display: none;
  }

  .dnd-togglegroup-end .dnd-togglegroup-acts {
    order: 1;
    padding: 0 var(--space-2);
    padding-inline-start: calc(var(--togglegroup-radius) + var(--space-2));
    margin-inline: calc(-1 * var(--togglegroup-radius)) 0;
    border-inline-start: none;
    border-inline-end: var(--border-hair) solid var(--togglegroup-line);
    border-radius: 0 var(--togglegroup-radius) var(--togglegroup-radius) 0;
  }

  .dnd-togglegroup:not(:has(> .dnd-togglegroup-toggle > *)) .dnd-togglegroup-acts {
    padding: 0 var(--space-2);
    margin: 0;
    border: var(--border-hair) solid var(--togglegroup-line);
    border-radius: var(--togglegroup-radius);
  }

  .dnd-togglegroup-toggle {
    position: relative;
    z-index: 1;
    flex: none;
    align-items: stretch;
    overflow: hidden;
    border: var(--border-hair) solid var(--togglegroup-line);
    border-radius: var(--togglegroup-radius);
    background: var(--ground-lift);
    box-shadow: inset 0 var(--border-hair) 0 color-mix(in srgb, var(--ink) 14%, transparent);
  }

  .dnd-togglegroup-toggle:not(:has(> *)) {
    display: none;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-dim);
    aspect-ratio: auto;
    block-size: auto;
    min-block-size: var(--size-icon);
    max-block-size: none;
    padding: 0.25em 0.625em;
    border: none;
    border-radius: 0;
    background: transparent;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:focus-visible) {
    box-shadow: inset 0 0 0 calc(var(--border-hair) * 2) var(--metal-bright);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:first-child) {
    border-start-start-radius: inherit;
    border-end-start-radius: inherit;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:last-child) {
    border-start-end-radius: inherit;
    border-end-end-radius: inherit;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg) {
    inline-size: calc(var(--size-icon) * 0.5);
    block-size: calc(var(--size-icon) * 0.5);
  }

  .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-dim);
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
