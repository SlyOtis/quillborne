<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'

  const {
    label,
    value,
    score,
    sub,
    over,
    unit,
    glyph,
    tone = 'metal',
    frame = 'none',
    lit = false,
    title,
    onclick,
    children
  }: {
    /** The small line written under the figure. */
    label: string
    /** The figure shown on the tile. */
    value: string | number
    /** A second figure shown under the label. */
    score?: string | number
    /** A small line written beside the figure, under it. */
    sub?: string
    /** A small caps line written above the figure. */
    over?: string
    /** A small unit written beside the figure, on its baseline. */
    unit?: string
    /** A mark drawn above the label, as a shield tile carries it. */
    glyph?: GlyphName
    /** Colours the figure when the tile is lit. */
    tone?: 'metal' | 'ember' | 'verdigris' | 'bane'
    /** Draws the tile plain, with the corner flourish, or cut as a shield inside a gold line with the corner flourish. */
    frame?: 'none' | 'corners' | 'shield'
    /** Lights the tile to mark it as spent or charged. */
    lit?: boolean
    /** Native tooltip text and the accessible name when the tile is pressable. */
    title?: string
    /** Makes the tile pressable and runs when it is pressed. */
    onclick?: (event: MouseEvent) => void
    /** Drawn under the label in the tone of the tile, such as a spark line of the figure's history. */
    children?: Snippet
  } = $props()

  const worded = $derived(String(value).length > 4)
</script>

<div class="dnd-stat dnd-stat-{tone} dnd-stat-{frame}" class:dnd-frame={frame !== 'none'} class:dnd-frame-sm={frame === 'corners'} class:dnd-stat-lit={lit} class:dnd-stat-worded={worded}>
  {#if glyph}<span class="dnd-stat-glyph"><Glyph name={glyph} /></span>{/if}

  {#if onclick}
    <button type="button" class="dnd-stat-face" aria-label={title ?? label} title={title ?? label} {onclick}>
      {#if over}<span class="dnd-stat-over">{over}</span>{/if}
      <span class="dnd-stat-value">{value}{#if unit}<span class="dnd-stat-unit">{unit}</span>{/if}</span>
      {#if sub}<span class="dnd-stat-sub">{sub}</span>{/if}
    </button>
  {:else}
    <span class="dnd-stat-face" {title}>
      {#if over}<span class="dnd-stat-over">{over}</span>{/if}
      <span class="dnd-stat-value">{value}{#if unit}<span class="dnd-stat-unit">{unit}</span>{/if}</span>
      {#if sub}<span class="dnd-stat-sub">{sub}</span>{/if}
    </span>
  {/if}

  <span class="dnd-stat-label"><span class="dnd-stat-name">{label}</span></span>

  {#if children}<span class="dnd-stat-extra">{@render children()}</span>{/if}

  {#if score !== undefined}
    <span class="dnd-stat-score">{score}</span>
  {/if}
</div>

<style>
  .dnd-stat {
    position: relative;
    container-type: inline-size;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.25em;
    min-width: 0;
    min-height: 5.5em;
    padding: 0.75em 0.5em;
    border-radius: 0.5em;
    background: var(--ground-veil);
    --stat-light: var(--metal);
    transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-stat-ember {
    --stat-light: var(--ember);
  }

  .dnd-stat-verdigris {
    --stat-light: var(--verdigris);
  }

  .dnd-stat-bane {
    --stat-light: var(--state-bad);
  }

  .dnd-stat-face {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--ink);
    font: inherit;
  }

  button.dnd-stat-face {
    cursor: pointer;
  }

  button.dnd-stat-face::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: inherit;
  }

  .dnd-stat-none:has(button.dnd-stat-face) {
    outline: var(--border-hair) solid color-mix(in srgb, var(--metal) 16%, transparent);
    outline-offset: calc(var(--border-hair) * -1);
  }

  .dnd-stat-none:has(button.dnd-stat-face:hover) {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .dnd-stat-corners {
    background: var(--ground-raised);
  }

  .dnd-stat-corners:has(button.dnd-stat-face:hover) {
    background: var(--ground-lift);
  }

  .dnd-stat-shield {
    gap: 0;
    min-height: 0;
    padding-block: 0.75em 1em;
    border-radius: 0;
    background: color-mix(in srgb, var(--metal) 55%, var(--ground-raised));
    clip-path: var(--shape-shield);
  }

  .dnd-stat-shield::before {
    content: '';
    position: absolute;
    inset: calc(var(--border-hair) * 1.5);
    z-index: -1;
    background: var(--ground-raised);
    clip-path: var(--shape-shield);
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-stat-shield::after {
    inset: var(--space-1);
    background: var(--metal);
    opacity: 0.6;
  }

  .dnd-stat-glyph {
    font-size: 1.5em;
    display: flex;
    order: -2;
    color: var(--metal);
  }

  .dnd-stat-shield .dnd-stat-label {
    order: -1;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    color: var(--ink-faint);
  }

  .dnd-stat-shield:has(button.dnd-stat-face:hover)::before {
    background: var(--ground-lift);
  }

  .dnd-stat-shield.dnd-stat-lit {
    background: color-mix(in srgb, var(--metal) 55%, var(--ground-raised));
  }

  .dnd-stat-shield.dnd-stat-lit::before {
    background: var(--metal-wash), var(--ground-raised);
  }

  .dnd-stat:has(button.dnd-stat-face:hover) .dnd-stat-value {
    color: var(--metal-bright);
  }

  .dnd-stat:has(button.dnd-stat-face:active) {
    transform: scale(0.98);
  }

  button.dnd-stat-face:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-stat-value {
    font-family: var(--font-figures);
    font-size: min(2.25em, 30cqi);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    letter-spacing: var(--tracking-tight);
    line-height: 1.05;
    color: var(--ink);
    transition: color var(--speed) var(--ease);
  }

  .dnd-stat-worded .dnd-stat-value {
    max-width: 100%;
    font-size: min(1.2em, 16cqi);
    line-height: 1.2;
    text-align: center;
    text-wrap: balance;
    overflow-wrap: anywhere;
  }

  .dnd-stat-unit {
    margin-inline-start: var(--space-1);
    font-family: var(--font-body);
    font-size: 0.45em;
    font-weight: 500;
    letter-spacing: 0;
    color: var(--ink-dim);
  }

  .dnd-stat-sub {
    font-size: 0.8em;
    line-height: 1.2;
    color: var(--ink-faint);
  }

  .dnd-stat-over {
    font-size: 0.8em;
    font-weight: 500;
    line-height: 1.2;
    white-space: nowrap;
    color: var(--ink-faint);
  }

  .dnd-stat-label {
    display: flex;
    justify-content: center;
    max-width: 100%;
    font-size: min(0.8em, 11cqi);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    line-height: 1.2;
    text-align: center;
    white-space: nowrap;
    color: var(--ink-dim);
  }

  .dnd-stat-name {
    min-width: min-content;
  }

  .dnd-stat-score {
    --stat-rule: linear-gradient(90deg, transparent, color-mix(in srgb, var(--metal) 70%, transparent) 20% 80%, transparent);
    position: relative;
    min-inline-size: 2.75em;
    padding: 0.125em 1em;
    background: var(--stat-rule) top / 100% var(--border-hair) no-repeat, var(--stat-rule) bottom / 100% var(--border-hair) no-repeat;
    font-family: var(--font-figures);
    font-size: 0.9em;
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    letter-spacing: var(--tracking-caps);
    line-height: 1.5;
    text-align: center;
    color: var(--ink);
  }

  .dnd-stat-score::before,
  .dnd-stat-score::after {
    content: '';
    position: absolute;
    inset-block-start: 50%;
    inline-size: 0.4rem;
    block-size: 0.4rem;
    background: var(--metal);
    -webkit-mask: var(--mark-diamond) center / contain no-repeat;
    mask: var(--mark-diamond) center / contain no-repeat;
    transform: translateY(-50%);
    pointer-events: none;
  }

  .dnd-stat-score::before {
    inset-inline-start: var(--space-0);
  }

  .dnd-stat-score::after {
    inset-inline-end: var(--space-0);
  }

  .dnd-stat-lit {
    background: var(--metal-wash);
  }

  .dnd-stat-lit .dnd-stat-value {
    color: var(--stat-light);
  }

  .dnd-stat-extra {
    display: flex;
    align-self: stretch;
    min-width: 0;
    color: var(--stat-light);
  }

</style>
