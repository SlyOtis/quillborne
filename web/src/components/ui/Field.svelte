<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph from './Glyph.svelte'

  const {
    label,
    help,
    error,
    valid = false,
    required = false,
    inline = false,
    id,
    children,
    action
  }: {
    /** Text shown above the control. */
    label: string
    /** Sets the label beside the control when the row has room, above it when it does not. */
    inline?: boolean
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
  class="dnd-field"
  class:dnd-field-inline={inline}
  class:dnd-field-invalid={Boolean(error)}
  class:dnd-field-valid={valid && !error}
>
  <label class="dnd-field-label" for={id}>
    {label}
    {#if required}<span class="dnd-field-required" aria-hidden="true">*</span>{/if}
  </label>

  <div class="dnd-field-row">
    <div class="dnd-field-well">
      {@render children?.()}
      <span class="dnd-field-chevron" aria-hidden="true"><Glyph name="chevrondown" size="sm" /></span>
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
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-dim);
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

  .dnd-field-chevron {
    position: absolute;
    top: 50%;
    inset-inline-end: var(--field-end);
    display: none;
    transform: translateY(-50%);
    color: var(--ink-faint);
    pointer-events: none;
  }

  .dnd-field-well:has(> :global(select)) > .dnd-field-chevron {
    display: flex;
  }

  .dnd-field-well:has(> :global(select:disabled)) > .dnd-field-chevron {
    opacity: 0.4;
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

  .dnd-field-well:has(> :global(select)) > .dnd-field-mark,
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
  .dnd-field :global(textarea),
  .dnd-field :global(select) {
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

  .dnd-field :global(select) {
    padding-inline-end: calc(var(--field-end) + var(--space-5) + var(--space-3));
    appearance: none;
    cursor: pointer;
  }

  .dnd-field :global(select option) {
    background: var(--ground-raised);
    color: var(--ink);
  }

  .dnd-field :global(input[type="number"]) {
    padding-inline-end: var(--field-end);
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
  .dnd-field :global(textarea:hover),
  .dnd-field :global(select:hover) {
    background: color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-field-valid :global(input),
  .dnd-field-valid :global(textarea),
  .dnd-field-valid :global(select),
  .dnd-field-invalid :global(input),
  .dnd-field-invalid :global(textarea),
  .dnd-field-invalid :global(select) {
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--field-light) 60%, transparent);
  }

  .dnd-field :global(input:focus),
  .dnd-field :global(textarea:focus),
  .dnd-field :global(select:focus) {
    outline: none;
    box-shadow: var(--focus-ring);
  }
</style>
