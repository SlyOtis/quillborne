<script lang="ts">
  import {rollSave} from "$lib/engine";

  const {title, short, modifier, proficient, open = false, compact = false, oninfo}: {
    /** Draws the row at the slim height of the One page layout. */
    compact?: boolean
    /** The name of the save, written in the roll log. */
    title: string
    /** The caps abbreviation shown on the row. */
    short: string
    /** The bonus added to the die. */
    modifier: number
    /** Marks the save as one the character is proficient in. */
    proficient: boolean
    /** Whether its definition is showing. */
    open?: boolean
    /** Opens what the save is and how its bonus is made. */
    oninfo?: () => void
  } = $props()

  const sign = $derived(modifier < 0 ? '' : '+')

  function roll() {
    window.dispatchEvent(new CustomEvent('playButtonClick'));
    rollSave(title, modifier, proficient ? 1 : 0)
  }
</script>

<div class="save" class:save-proficient={proficient} class:save-compact={compact}>
  <span class="save-pip"></span>
  <button type="button" class="save-short" title="What the {title} save is" aria-expanded={open} onclick={oninfo}>{short}</button>
  <button type="button" class="save-bonus" title="Roll {title} save" onclick={roll}>{sign}{modifier}</button>
</div>

<style>
  .save {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    min-block-size: 2.25rem;
    padding: 0 var(--space-2);
    background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    color: var(--ink);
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
    padding: 0;
    border: none;
    background: none;
    font-family: inherit;
    cursor: pointer;
    transition: color var(--speed) var(--ease);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-align: start;
    color: var(--ink-dim);
  }

  .save-short:hover {
    color: var(--metal-bright);
  }

  .save-short:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .save-bonus {
    flex: none;
    min-inline-size: 2.25rem;
    min-block-size: 2.25rem;
    padding: 0;
    border: none;
    border-radius: var(--radius-md);
    background: none;
    font-family: var(--font-figures);
    font-size: var(--text-md);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.6;
    text-align: center;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .save-bonus:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
  }

  .save-bonus:active {
    transform: scale(0.98);
  }

  .save-bonus:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .save-proficient .save-bonus {
    color: var(--metal-bright);
  }

  .save-compact,
  .save-compact .save-bonus {
    min-block-size: 1.75em;
  }
</style>
