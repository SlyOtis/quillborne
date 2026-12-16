<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    title,
    tone = 'metal',
    frame = 'none',
    active = false,
    expanded,
    disabled = false,
    count,
    onclick,
    onpointerdown,
    children
  }: {
    /** Reads as the accessible name and the native tooltip. */
    title: string
    /** Colours the glyph. */
    tone?: 'metal' | 'ember' | 'verdigris' | 'bane' | 'ink'
    /** Draws the button plain, with a corner flourish at its top right and bottom left, as a bordered square tile, or as a solid gold tile, for the one main action of a row. */
    frame?: 'none' | 'corners' | 'tile' | 'solid'
    /** Lights the glyph to mark it as chosen. */
    active?: boolean
    /** Says whether what the button opens is open, for a button that shows and hides a region. */
    expanded?: boolean
    /** Blocks the press and dims the glyph. */
    disabled?: boolean
    /** Draws a figure in the lower right corner of the glyph. */
    count?: number
    /** Runs when the button is pressed. */
    onclick?: (event: MouseEvent) => void
    /** Runs when the pointer lands, for a control that drags. */
    onpointerdown?: (event: PointerEvent) => void
    /** The glyph the button carries and nothing else. */
    children?: Snippet
  } = $props()
</script>

<button
  type="button"
  class="dnd-iconbtn dnd-iconbtn-{tone} dnd-iconbtn-{frame}"
  class:dnd-iconbtn-on={active}
  class:dnd-iconbtn-counted={count !== undefined}
  aria-pressed={active || undefined}
  aria-expanded={expanded}
  aria-label={title}
  {title}
  {disabled}
  {onclick}
  {onpointerdown}
>
  {@render children?.()}
  {#if count !== undefined}
    <span class="dnd-iconbtn-count">{count}</span>
  {/if}
</button>

<style>
  .dnd-iconbtn {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    inline-size: 2.125rem;
    block-size: 2.125rem;
    padding: var(--space-2);
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--icon-tone);
    cursor: pointer;
    --icon-tone: var(--metal);
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-iconbtn-metal {
    --icon-tone: var(--metal);
  }

  .dnd-iconbtn-ember {
    --icon-tone: var(--ember);
  }

  .dnd-iconbtn-verdigris {
    --icon-tone: var(--verdigris);
  }

  .dnd-iconbtn-bane {
    --icon-tone: var(--state-bad);
  }

  .dnd-iconbtn-ink {
    --icon-tone: var(--ink-dim);
  }

  .dnd-iconbtn > :global(svg) {
    display: block;
    inline-size: 100%;
    block-size: 100%;
    margin: 0;
  }

  .dnd-iconbtn > :global(svg) {
    transition: filter var(--speed) var(--ease);
  }

  .dnd-iconbtn:hover:not(:disabled) {
    background: var(--ground-veil);
  }

  .dnd-iconbtn-on > :global(svg) {
    filter: drop-shadow(0 0 var(--space-1) color-mix(in srgb, currentColor 55%, transparent));
  }

  .dnd-iconbtn-ink:hover:not(:disabled) {
    color: var(--ink);
  }

  .dnd-iconbtn:active:not(:disabled) {
    transform: scale(0.98);
  }

  .dnd-iconbtn-count {
    position: absolute;
    right: 0;
    bottom: 0;
    min-width: 1.1em;
    padding: 0 var(--space-0);
    border-radius: var(--radius-pill);
    background: var(--metal);
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    line-height: 1.3;
    text-align: center;
    color: var(--ink-on);
    pointer-events: none;
  }

  .dnd-iconbtn-on,
  .dnd-iconbtn-on:hover:not(:disabled) {
    color: var(--metal-bright);
  }

  .dnd-iconbtn-corners {
    border-radius: var(--radius-sm);
  }

  .dnd-iconbtn-corners::after {
    content: '';
    position: absolute;
    inset: 0;
    background: color-mix(in srgb, var(--metal) 70%, transparent);
    -webkit-mask:
      var(--frame-bracket-tr) right top / var(--frame-arm-sm) no-repeat,
      var(--frame-bracket-bl) left bottom / var(--frame-arm-sm) no-repeat;
    mask:
      var(--frame-bracket-tr) right top / var(--frame-arm-sm) no-repeat,
      var(--frame-bracket-bl) left bottom / var(--frame-arm-sm) no-repeat;
    pointer-events: none;
  }

  .dnd-iconbtn-tile,
  .dnd-iconbtn-solid {
    inline-size: auto;
    min-inline-size: 2.125rem;
    block-size: 2.125rem;
    padding: 0 var(--space-2);
    border: var(--border-hair) solid var(--stone);
    border-radius: var(--radius-sm);
    background: var(--ground-lift);
  }

  .dnd-iconbtn-tile > :global(svg),
  .dnd-iconbtn-solid > :global(svg) {
    inline-size: 1.125rem;
    block-size: 1.125rem;
  }

  .dnd-iconbtn-tile:hover:not(:disabled) {
    border-color: var(--metal);
    background: var(--ground-lift);
    color: var(--metal);
  }

  .dnd-iconbtn-solid {
    border-color: var(--metal);
    background: var(--metal);
    color: var(--ink-on);
  }

  .dnd-iconbtn-solid:hover:not(:disabled) {
    background: var(--metal);
    color: var(--ink-on);
    filter: brightness(1.08);
  }

  .dnd-iconbtn-tile > :global(svg),
  .dnd-iconbtn-solid > :global(svg),
  .dnd-iconbtn-tile:hover > :global(svg),
  .dnd-iconbtn-solid:hover > :global(svg) {
    filter: none;
  }

  .dnd-iconbtn:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }

  .dnd-iconbtn:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  @media (max-width: 40rem) {
    .dnd-iconbtn {
      min-inline-size: 2.75rem;
      min-block-size: 2.75rem;
      padding: calc(var(--space-2) + var(--space-0));
    }
  }
</style>
