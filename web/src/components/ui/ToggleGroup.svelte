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
    --togglegroup-row: 1.75em;
    display: flex;
    align-items: stretch;
    align-self: stretch;
    min-width: 0;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-size: var(--text-sm);
  }

  .dnd-togglegroup-acts,
  .dnd-togglegroup-toggle {
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .dnd-togglegroup-acts {
    gap: var(--space-1);
    padding-inline: var(--space-1);
  }

  .dnd-togglegroup-toggle {
    flex: none;
    align-items: stretch;
    overflow: hidden;
    border-radius: inherit;
    background: var(--ground-veil);
  }

  .dnd-togglegroup-end .dnd-togglegroup-acts {
    order: 1;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-dim);
    inline-size: auto;
    block-size: auto;
    min-block-size: var(--togglegroup-row);
    padding: var(--space-1) calc(var(--space-2) + var(--space-0));
    border-radius: 0;
  }

  .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-dim);
    inline-size: var(--togglegroup-row);
    block-size: var(--togglegroup-row);
    padding: var(--space-1);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg) {
    inline-size: 1.125em;
    block-size: 1.125em;
  }

  .dnd-togglegroup-acts > :global(.dnd-iconbtn > svg) {
    inline-size: 0.875em;
    block-size: 0.875em;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:hover:not(:disabled)),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn:hover:not(:disabled)) {
    --icon-tone: var(--ink);
    background: var(--ground-veil);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn.dnd-iconbtn-on),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn.dnd-iconbtn-on) {
    --icon-tone: var(--metal-bright);
    background: var(--metal-wash);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-toggle > :global(.dnd-iconbtn:hover > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn:hover > svg) {
    filter: none;
  }
</style>
