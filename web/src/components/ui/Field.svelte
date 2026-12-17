<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'

  const {
    label,
    help,
    error,
    valid = false,
    required = false,
    layout = 'stack',
    glyph,
    id,
    children,
    action
  }: {
    /** Text shown above the control. */
    label: string
    /** The label above the control, beside it when the row has room, or in the first column of a grid the Fields around it share. */
    layout?: 'stack' | 'inline' | 'column'
    /** A glyph set before the label, in the ink `--field-glyph-ink` names, metal when none does. */
    glyph?: GlyphName
    /** Guidance shown under the control when there is no error. */
    help?: string
    /** Replaces the help line and marks the field as invalid. */
    error?: string
    /** Marks the field as accepted and lights the rim green. */
    valid?: boolean
    /** Adds the required marker after the label. */
    required?: boolean
    /** Id of the control this label points at. */
    id: string
    /** The control itself. */
    children?: Snippet
    /** A button set beside the control, on its row. */
    action?: Snippet
  } = $props()
</script>

<div
  class="dnd-field dnd-field-{layout}"
  class:dnd-field-invalid={Boolean(error)}
  class:dnd-field-valid={valid && !error}
>
  <label class="dnd-field-label" for={id}>
    {#if glyph}<span class="dnd-field-glyph"><Glyph name={glyph} /></span>{/if}
    {label}
    {#if required}<span class="dnd-field-required" aria-hidden="true">*</span>{/if}
  </label>

  <div class="dnd-field-row">
    <div class="dnd-field-well">
      {@render children?.()}
      <span class="dnd-field-mark" aria-hidden="true"></span>
    </div>
    {#if action}
      {@render action()}
    {/if}
  </div>

  {#if error}
    <p class="dnd-field-message dnd-field-error">{error}</p>
  {:else if help}
    <p class="dnd-field-message">{help}</p>
  {/if}
</div>

<style>
  .dnd-field {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    --field-light: transparent;
    --field-end: var(--space-4);
  }

  .dnd-field-inline {
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
  }

  .dnd-field-inline > .dnd-field-label {
    flex: none;
  }

  .dnd-field-inline > .dnd-field-row {
    flex: 1 1 8rem;
  }

  .dnd-field-inline > .dnd-field-message {
    flex-basis: 100%;
  }

  .dnd-field-label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-dim);
  }

  .dnd-field-glyph {
    display: flex;
    color: var(--field-glyph-ink, var(--metal));
  }

  .dnd-field-column {
    display: grid;
    grid-template-columns: subgrid;
    grid-column: 1 / -1;
    align-items: center;
    gap: var(--space-1) var(--space-3);
  }

  .dnd-field-column > .dnd-field-label {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-field-column > .dnd-field-message {
    grid-column: 2;
  }

  .dnd-field-required {
    color: var(--state-bad);
    margin-inline-start: var(--space-1);
  }

  .dnd-field-row {
    display: flex;
    align-items: stretch;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-field-well {
    position: relative;
    display: flex;
    flex: 1;
    min-width: 0;
  }

  .dnd-field-mark {
    position: absolute;
    top: 50%;
    inset-inline-end: var(--space-3);
    width: 0.5rem;
    height: 0.5rem;
    transform: translateY(-50%);
    border-radius: var(--radius-pill);
    background: var(--field-light);
    pointer-events: none;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-field-well:has(> :global(.dnd-dropdown)) > .dnd-field-mark,
  .dnd-field-well:has(> :global(input[type="number"])) > .dnd-field-mark {
    inset-inline-end: calc(var(--field-end) + var(--space-5));
  }

  .dnd-field-message {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-field-error {
    color: var(--state-bad);
  }

  .dnd-field-valid {
    --field-light: var(--state-good);
  }

  .dnd-field-invalid {
    --field-light: var(--state-bad);
  }

  .dnd-field :global(input),
  .dnd-field :global(textarea) {
    width: 100%;
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-3);
    background: var(--ground-veil);
    border: none;
    border-radius: var(--radius-md);
    box-shadow: none;
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    transition: background-color var(--speed) var(--ease), box-shadow var(--speed) var(--ease);
  }

  .dnd-field :global(.dnd-dropdown) {
    flex: 1;
    width: 100%;
    min-height: 2.25rem;
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    color: var(--ink);
  }

  .dnd-field :global(.dnd-dropdown:hover) {
    background: color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-field :global(.dnd-dropdown-pick) {
    min-height: 2.25rem;
    padding: var(--space-1) calc(var(--field-end) + var(--space-5) + var(--space-3)) var(--space-1) var(--space-3);
    font-weight: 400;
    line-height: 1.5;
  }

  .dnd-field :global(.dnd-dropdown-chevron) {
    inset-inline-end: var(--field-end);
  }

  .dnd-field :global(input[type="number"]) {
    padding-inline-end: var(--field-end);
    appearance: textfield;
  }

  .dnd-field :global(input[type="number"]::-webkit-inner-spin-button),
  .dnd-field :global(input[type="number"]::-webkit-outer-spin-button) {
    margin: 0;
    -webkit-appearance: none;
    appearance: none;
  }

  .dnd-field :global(textarea) {
    resize: vertical;
    min-height: 6rem;
    line-height: 1.5;
  }

  .dnd-field :global(input::placeholder),
  .dnd-field :global(textarea::placeholder) {
    color: var(--ink-faint);
  }

  .dnd-field :global(input:hover),
  .dnd-field :global(textarea:hover) {
    background: color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-field-valid :global(input),
  .dnd-field-valid :global(textarea),
  .dnd-field-valid :global(.dnd-dropdown),
  .dnd-field-invalid :global(input),
  .dnd-field-invalid :global(textarea),
  .dnd-field-invalid :global(.dnd-dropdown) {
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--field-light) 60%, transparent);
  }

  .dnd-field :global(input:focus),
  .dnd-field :global(textarea:focus) {
    outline: none;
    box-shadow: none;
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }
</style>
