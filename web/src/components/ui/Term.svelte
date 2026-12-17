<script lang="ts">
  const {
    label,
    tone = 'ink',
    title,
    on = false,
    onclick
  }: {
    /** The short-hand word the term writes. */
    label: string
    /** Colours the word: `metal` is the gold kept for the cast time, `ink` every other term. */
    tone?: 'metal' | 'ink'
    /** Tooltip naming what pressing the term does. */
    title?: string
    /** Marks the term as a filter already set on the tab. */
    on?: boolean
    /** Runs when the term is pressed, adding it as a filter. */
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button
  type="button"
  class="dnd-term dnd-term-{tone}"
  class:dnd-term-on={on}
  aria-pressed={on}
  title={title ?? (on ? `Stop showing only ${label}` : `Show only ${label}`)}
  {onclick}
>{label}</button>

<style>
  .dnd-term {
    display: inline;
    padding: 0;
    border: none;
    background: none;
    font: inherit;
    color: var(--ink-dim);
    text-decoration-line: underline;
    text-decoration-color: transparent;
    text-decoration-thickness: var(--border-hair);
    text-underline-offset: 0.2em;
    cursor: pointer;
    transition: color var(--speed) var(--ease), text-decoration-color var(--speed) var(--ease);
  }

  .dnd-term-metal {
    color: var(--metal);
  }

  .dnd-term:hover,
  .dnd-term-on {
    color: var(--ink);
    text-decoration-color: currentColor;
  }

  .dnd-term-metal:hover,
  .dnd-term-metal.dnd-term-on {
    color: var(--metal-bright);
  }

  .dnd-term:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }
</style>
