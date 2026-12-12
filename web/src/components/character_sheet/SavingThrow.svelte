<script lang="ts">
  import {rollSave} from "$lib/engine";

  const {title, short, modifier, proficient}: {
    /** The name of the save, written in the roll log. */
    title: string
    /** The caps abbreviation shown on the row. */
    short: string
    /** The bonus added to the die. */
    modifier: number
    /** Marks the save as one the character is proficient in. */
    proficient: boolean
  } = $props()

  const sign = $derived(modifier < 0 ? '' : '+')

  function roll() {
    window.dispatchEvent(new CustomEvent('playButtonClick'));
    rollSave(title, modifier, proficient ? 1 : 0)
  }
</script>

<button type="button" class="save" class:save-proficient={proficient} title="Roll {title} save" onclick={roll}>
  <span class="save-pip"></span>
  <span class="save-short">{short}</span>
  <span class="save-bonus">{sign}{modifier}</span>
</button>

<style>
  .save {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    min-block-size: 2.25rem;
    padding: var(--space-1) var(--space-2);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    font: inherit;
    color: var(--ink);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .save:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
  }

  .save:active {
    transform: scale(0.98);
  }

  .save:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .save-pip {
    flex: none;
    inline-size: 0.45rem;
    block-size: 0.45rem;
    border-radius: var(--radius-pill);
    background: var(--stone);
  }

  .save-proficient .save-pip {
    background: var(--metal);
  }

  .save-short {
    flex: 1;
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-align: start;
    color: var(--ink-dim);
  }

  .save-bonus {
    flex: none;
    min-inline-size: 2.75rem;
    padding: 0 var(--space-2);
    border-radius: var(--radius-pill);
    font-family: var(--font-figures);
    font-size: var(--text-md);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.6;
    text-align: end;
    color: var(--ink-dim);
  }

  .save-proficient .save-bonus {
    background: var(--metal-wash);
    text-align: center;
    color: var(--metal-bright);
  }
</style>
