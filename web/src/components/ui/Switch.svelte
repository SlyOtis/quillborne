<script lang="ts">
  const {
    label,
    id,
    on = false,
    disabled = false,
    onchange
  }: {
    /** Reads as the accessible name of the switch. */
    label: string
    /** The id a Field's label points at, so pressing the label turns the switch. */
    id?: string
    /** Whether the switch is on. */
    on?: boolean
    /** Blocks the switch and dims it. */
    disabled?: boolean
    /** Runs with the state the reader turned the switch to. */
    onchange?: (on: boolean) => void
  } = $props()
</script>

<button
  type="button"
  role="switch"
  {id}
  class="dnd-switch"
  class:dnd-switch-on={on}
  aria-checked={on}
  aria-label={label}
  title={label}
  {disabled}
  onclick={() => onchange?.(!on)}
>
  <span class="dnd-switch-thumb" aria-hidden="true"></span>
</button>

<style>
  .dnd-switch {
    position: relative;
    display: inline-flex;
    flex: none;
    align-items: center;
    inline-size: 2.25rem;
    block-size: 1.25rem;
    padding: var(--space-0);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-lift);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-switch-thumb {
    display: block;
    inline-size: calc(1.25rem - var(--space-0) * 2);
    block-size: calc(1.25rem - var(--space-0) * 2);
    border-radius: var(--radius-pill);
    background: var(--ink-faint);
    transition: transform var(--speed) var(--ease), background-color var(--speed) var(--ease);
  }

  .dnd-switch:hover:not(:disabled) .dnd-switch-thumb {
    background: var(--ink-dim);
  }

  .dnd-switch-on {
    background: var(--metal-wash);
  }

  .dnd-switch-on .dnd-switch-thumb,
  .dnd-switch-on:hover:not(:disabled) .dnd-switch-thumb {
    transform: translateX(1rem);
    background: var(--metal);
  }

  .dnd-switch:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }

  .dnd-switch:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-switch-thumb {
      transition: none;
    }
  }
</style>
