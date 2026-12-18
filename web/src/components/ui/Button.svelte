<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getRarityInk, type Rarity } from '$lib/resources'
  import StoredImage from './StoredImage.svelte'

  const {
    variant = 'primary',
    tone,
    size = 'md',
    type = 'button',
    form,
    disabled = false,
    fill = false,
    loading = false,
    title,
    label,
    expanded,
    rarity,
    image = '',
    onclick,
    children
  }: {
    /** Picks the tone of the button against the active theme. Plain is the words alone, with no fill. */
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'plain'
    /** Writes the words in a quieter ink than the variant's, `ink` the dim ink of body text that brightens on hover. */
    tone?: 'ink'
    /** Sets the height and the label size of the button. */
    size?: 'sm' | 'md' | 'lg'
    /** Native button type. Submit inside a form, button everywhere else. */
    type?: 'button' | 'submit' | 'reset'
    /** The id of the form a submit button outside it submits, as in a dialog's foot. */
    form?: string
    /** Blocks interaction and dims the button. */
    disabled?: boolean
    /** Stretches the button to the width of its container. */
    fill?: boolean
    /** Shows a spinner in place of the label and blocks interaction. */
    loading?: boolean
    /** Native tooltip text. */
    title?: string
    /** The accessible name, for when the words alone do not say what is pressed; it holds the words. */
    label?: string
    /** Says whether what the button opens is open, for a button that shows and hides a region. */
    expanded?: boolean
    /** Writes the words in the tone of their rarity. */
    rarity?: Rarity
    /** A round picture before the words, drawn with no ground behind it. */
    image?: string
    /** Runs when the button is pressed. */
    onclick?: (event: MouseEvent) => void
    /** The label content. */
    children?: Snippet
  } = $props()
</script>

<button
  {type}
  {form}
  {title}
  aria-label={label}
  aria-expanded={expanded}
  class="dnd-button dnd-button-{variant} dnd-button-{size}"
  class:dnd-button-ink={tone === 'ink'}
  class:dnd-button-fill={fill}
  class:dnd-button-loading={loading}
  class:dnd-button-imaged={Boolean(image)}
  style:--button-ink={rarity ? getRarityInk(rarity) : undefined}
  disabled={disabled || loading}
  {onclick}
>
  <span class="dnd-button-inner">
    {#if loading}
      <span class="dnd-button-spinner" aria-hidden="true"></span>
    {/if}
    {#if image}
      <span class="dnd-button-image"><StoredImage src={image} alt="" /></span>
    {/if}
    {@render children?.()}
  </span>
</button>

<style>
  .dnd-button {
    font-size: 0.875rem;
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: var(--button-fill);
    cursor: pointer;
    --button-h: 2rem;
    --button-pad: var(--space-4);
    --button-text: var(--text-sm);
    --button-fill: var(--ground-veil);
    --button-hover: color-mix(in srgb, var(--ink) 10%, transparent);
    --button-ink: var(--ink);
    min-height: var(--button-h);
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-button-sm {
    --button-h: 1.75rem;
    --button-pad: var(--space-3);
    --button-text: var(--text-xs);
  }

  .dnd-button-md {
    --button-h: 2rem;
    --button-pad: var(--space-4);
    --button-text: var(--text-sm);
  }

  .dnd-button-lg {
    --button-h: 2.5rem;
    --button-pad: var(--space-5);
    --button-text: var(--text-md);
  }

  .dnd-button::before {
    content: '';
    position: absolute;
    inset-inline: 0;
    inset-block: min(0rem, calc((2.25rem - var(--button-h)) / -2));
  }

  .dnd-button-imaged {
    border-radius: var(--radius-md);
  }

  .dnd-button-imaged .dnd-button-inner {
    padding-inline-start: var(--space-1);
    gap: var(--space-1);
  }

  .dnd-button-image {
    display: flex;
    flex: none;
    inline-size: calc(var(--button-h) - var(--space-1));
    aspect-ratio: 1;
    overflow: hidden;
    border-radius: var(--radius-pill);
  }

  .dnd-button-image :global(img) {
    inline-size: 100%;
    block-size: 100%;
    object-fit: cover;
  }

  .dnd-button-fill {
    width: 100%;
  }

  .dnd-button-inner {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    padding: 0 var(--button-pad);
    min-width: 0;
    min-height: var(--button-h);
    font-family: var(--font-body);
    font-size: var(--button-text);
    font-weight: 600;
    line-height: 1.1;
    color: var(--button-ink);
  }

  .dnd-button:hover:not(:disabled) {
    background: var(--button-hover);
  }

  .dnd-button:active:not(:disabled) {
    transform: scale(0.98);
  }

  .dnd-button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-button:disabled {
    cursor: not-allowed;
    opacity: 0.45;
  }

  .dnd-button-primary {
    --button-fill: var(--metal);
    --button-hover: color-mix(in srgb, var(--metal) 86%, var(--ink));
    --button-ink: var(--ink-on);
  }

  .dnd-button-secondary {
    --button-fill: var(--ground-veil);
    --button-ink: var(--ink);
  }

  .dnd-button-ghost {
    --button-fill: transparent;
    --button-ink: var(--ink-dim);
  }

  .dnd-button-ghost:hover:not(:disabled) {
    --button-ink: var(--ink);
  }

  .dnd-button-plain {
    --button-pad: 0;
    --button-fill: transparent;
    --button-hover: transparent;
    --button-ink: var(--metal);
  }

  .dnd-button-plain:hover:not(:disabled) {
    --button-ink: var(--metal-bright);
  }

  .dnd-button-plain:hover:not(:disabled) .dnd-button-inner {
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }

  .dnd-button-ink {
    --button-ink: var(--ink-dim);
  }

  .dnd-button-ink:hover:not(:disabled) {
    --button-ink: var(--ink);
  }

  .dnd-button-danger {
    --button-fill: color-mix(in srgb, var(--state-bad) 16%, transparent);
    --button-hover: color-mix(in srgb, var(--state-bad) 26%, transparent);
    --button-ink: var(--state-bad);
  }

  .dnd-button-spinner {
    width: 1em;
    height: 1em;
    border: var(--border-width) solid currentColor;
    border-top-color: transparent;
    border-radius: var(--radius-pill);
    animation: dnd-button-spin 0.7s linear infinite;
  }

  @keyframes dnd-button-spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
