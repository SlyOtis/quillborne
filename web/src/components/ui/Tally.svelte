<script lang="ts">
  import Glyph, { type GlyphName } from './Glyph.svelte'

  const {
    lines,
    total,
    name = '',
    score = false,
    variant = 'line'
  }: {
    /** The parts the total is made of, each its name, its figure, the glyph of where it comes from and a quiet note. */
    lines: { title: string; value: number; glyph?: string; note?: string }[]
    /** What the parts come to. */
    total: number
    /** The short name the equation opens on, such as AC. */
    name?: string
    /** The total is a score, such as armor class, written without a sign; a modifier is written signed. */
    score?: boolean
    /** One equation on a line, or a row per part with the total under a rule. */
    variant?: 'line' | 'rows'
  } = $props()

  function getSigned(value: number): string {
    return value < 0 ? `−${Math.abs(value)}` : `+${value}`
  }

  const sum = $derived(score ? String(total) : getSigned(total))
</script>

{#if variant === 'rows'}
  <div class="dnd-tally dnd-tally-rows">
    <dl class="dnd-tally-list">
      {#each lines as line, at (at)}
        <div class="dnd-tally-row">
          <dt>
            {#if line.glyph}<Glyph name={line.glyph as GlyphName} />{/if}
            <span>{line.title}{#if line.note}<span class="dnd-tally-note"> {line.note}</span>{/if}</span>
          </dt>
          <dd class="dnd-tally-figure">{score && at === 0 ? line.value : getSigned(line.value)}</dd>
        </div>
      {/each}
    </dl>
    <hr class="dnd-rule" />
    <div class="dnd-tally-row dnd-tally-sum">
      <span>Total</span>
      <b class="dnd-tally-figure">{sum}</b>
    </div>
  </div>
{:else}
  <p class="dnd-tally dnd-tally-line">
    {#if name}<span class="dnd-tally-name">{name}</span>{/if}
    <b class="dnd-tally-total">{sum}</b>
    <span class="dnd-tally-op">=</span>
    {#each lines as line, at (at)}
      {#if at > 0}<span class="dnd-tally-op">{line.value < 0 ? '−' : '+'}</span>{/if}
      <span class="dnd-tally-part">{line.title}{#if line.note}<span class="dnd-tally-note"> ({line.note})</span>{/if} <b class="dnd-tally-figure">{at > 0 ? Math.abs(line.value) : line.value < 0 ? `−${Math.abs(line.value)}` : line.value}</b></span>
    {/each}
  </p>
{/if}

<style>
  .dnd-tally-line {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: center;
    gap: var(--space-1) var(--space-2);
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-tally-name {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-variant-caps: all-small-caps;
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    color: var(--ink-faint);
  }

  .dnd-tally-total {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1;
    color: var(--ink);
  }

  .dnd-tally-op {
    color: var(--ink-faint);
  }

  .dnd-tally-part {
    white-space: nowrap;
  }

  .dnd-tally-figure {
    font-family: var(--font-figures);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink);
  }

  .dnd-tally-note {
    color: var(--ink-faint);
  }

  .dnd-tally-rows {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .dnd-tally-list {
    display: flex;
    flex-direction: column;
    margin: 0;
  }

  .dnd-tally-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-block-size: 1.75em;
    padding: var(--space-1) 0;
    background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    font-size: var(--text-sm);
  }

  .dnd-tally-list .dnd-tally-row:last-child {
    background-image: none;
  }

  .dnd-tally-row dt {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    color: var(--ink);
  }

  .dnd-tally-row dt > :global(svg) {
    flex: none;
    color: var(--ink-faint);
  }

  .dnd-tally-row dd {
    margin: 0;
  }

  .dnd-tally-rows .dnd-rule {
    margin: var(--space-2) 0;
  }

  .dnd-tally-sum {
    background: none;
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-tally-sum .dnd-tally-figure {
    font-size: var(--text-lg);
  }
</style>
