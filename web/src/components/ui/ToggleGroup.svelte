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
    display: flex;
    align-items: stretch;
    gap: var(--space-0);
    min-width: 0;
    padding: var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
  }

  .dnd-togglegroup-acts,
  .dnd-togglegroup-toggle {
    display: flex;
    align-items: center;
    gap: var(--space-0);
    min-width: 0;
  }

  .dnd-togglegroup-toggle {
    flex: none;
  }

  .dnd-togglegroup-end .dnd-togglegroup-acts {
    order: 1;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
    inline-size: auto;
    block-size: auto;
    min-inline-size: 2rem;
    min-block-size: 2rem;
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-pill);
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn > svg),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn > svg) {
    inline-size: 1em;
    block-size: 1em;
  }

  .dnd-togglegroup-toggle > :global(.dnd-iconbtn.dnd-iconbtn-on),
  .dnd-togglegroup-acts > :global(.dnd-iconbtn.dnd-iconbtn-on) {
    background: var(--ground-lift);
    color: var(--metal-bright);
  }

  @media (max-width: 40rem) {
    .dnd-togglegroup-toggle > :global(.dnd-iconbtn),
    .dnd-togglegroup-acts > :global(.dnd-iconbtn) {
      min-inline-size: 2.75rem;
      min-block-size: 2.75rem;
    }
  }
</style>
