<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    title,
    tone = 'metal',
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
  class="dnd-iconbtn dnd-iconbtn-{tone}"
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
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    inline-size: 1.75em;
    block-size: 1.75em;
    padding: 0.3em;
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--icon-tone);
    cursor: pointer;
    --icon-tone: var(--metal);
    transition: color 0.15s ease, box-shadow 0.15s ease, filter 0.15s ease;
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

  .dnd-iconbtn:hover:not(:disabled) {
    color: var(--metal-bright);
    background: color-mix(in srgb, var(--metal) 16%, transparent);
  }

  .dnd-iconbtn:active:not(:disabled) {
    box-shadow:
      inset 0 0 0 1px var(--keyline),
      inset 0 0 0 2px var(--metal-dim),
      inset 0 0 0 3px var(--keyline),
      inset 0 3px 5px var(--shade-hard);
    filter: brightness(0.85);
  }

  .dnd-iconbtn-counted {
    position: relative;
  }

  .dnd-iconbtn-count {
    position: absolute;
    right: 0;
    bottom: 0;
    min-width: 1.1em;
    padding: 0 var(--space-0);
    border-radius: var(--radius-sm);
    background: linear-gradient(180deg, var(--ground) 0%, var(--ground-deep) 100%);
    box-shadow: inset 0 0 0 var(--border-hair) var(--metal-dim);
    font-family: var(--font-figures);
    font-size: 0.55em;
    line-height: 1.4;
    text-align: center;
    color: var(--metal-bright);
    pointer-events: none;
  }

  .dnd-iconbtn-on {
    color: var(--metal-bright);
    box-shadow:
      inset 0 0 0 1px var(--keyline),
      inset 0 0 0 2px var(--metal-bright),
      inset 0 0 0 3px var(--keyline),
      inset 0 0 12px var(--ember-glow),
      0 0 8px var(--ember-glow);
  }

  .dnd-iconbtn:disabled {
    cursor: not-allowed;
    opacity: 0.4;
    filter: grayscale(0.85);
  }

  .dnd-iconbtn:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn:hover:not(:disabled) {
    color: var(--icon-tone);
    background: var(--metal-wash);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn-ink:hover:not(:disabled) {
    color: var(--ink);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn:active:not(:disabled) {
    box-shadow: none;
    filter: brightness(0.92);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn-on,
  :global(:root[data-design='plain']) .dnd-iconbtn-on:hover:not(:disabled) {
    color: var(--keyline);
    background: var(--metal);
    box-shadow: none;
  }

  :global(:root[data-design='plain']) .dnd-iconbtn-count {
    border-radius: var(--radius-pill);
    background: var(--metal);
    box-shadow: none;
    color: var(--keyline);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn-on .dnd-iconbtn-count {
    background: var(--ground);
    color: var(--metal);
  }

  :global(:root[data-design='plain']) .dnd-iconbtn:focus-visible {
    box-shadow: var(--focus-ring);
  }
</style>
