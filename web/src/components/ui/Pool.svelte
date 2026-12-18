<script lang="ts">
  import IconBtn from './IconBtn.svelte'
  import Stat from './Stat.svelte'

  const {
    title,
    note,
    max,
    current,
    view = 'plate',
    bare = false,
    onput
  }: {
    /** The name of the pool. */
    title: string
    /** When it is regained, written after the name. */
    note?: string
    /** How many points the pool holds when full. */
    max: number
    /** How many points are left in it. */
    current: number
    /** The design the pool is drawn in: a tile carrying the figure, one row of its name, small pips and the count, or a short run of dots after its mark. */
    view?: 'plate' | 'pips' | 'dots'
    /** Draws the dots with no name before them; the name stays in the tooltip. */
    bare?: boolean
    /** Runs with the new count when a pip or a dot is pressed; without it they only show. */
    onput?: (current: number) => void
  } = $props()

  const pips = $derived(Array.from({ length: Math.max(0, max) }, (_, index) => index))

  function press(index: number) {
    onput?.(Math.max(0, Math.min(max, index < current ? index : index + 1)))
  }
</script>

{#if view === 'pips'}
  <div class="dnd-pool dnd-pool-pips">
    <span class="dnd-pool-title">
      <span class="dnd-label">{title}</span>
      {#if note}<span class="dnd-pool-note">{note}</span>{/if}
    </span>

    <span class="dnd-pool-row">
      {#each pips as index (index)}
        {#if onput}
          <IconBtn active={index < current} title={`${index < current ? 'Spend' : 'Restore'} ${title} ${index + 1}`} onclick={() => press(index)}>
            <span class="dnd-pool-pip" class:dnd-pool-pip-on={index < current}></span>
          </IconBtn>
        {:else}
          <span class="dnd-pool-pip" class:dnd-pool-pip-on={index < current}></span>
        {/if}
      {/each}
    </span>

    <span class="dnd-pool-count">{current}<span class="dnd-pool-slash">/</span>{max}</span>
  </div>
{:else if view === 'dots'}
  <span class="dnd-pool-dots" title="{title}: {current} of {max} left{note ? `, ${note}` : ''}">
    {#if !bare}<span class="dnd-pool-mark">{title}</span>{/if}
    {#each pips as index (index)}
      {#if onput}
        <IconBtn title={`${index < current ? 'Spend' : 'Restore'} ${title} ${index + 1}`} onclick={() => press(index)}>
          <span class="dnd-pool-dot" class:dnd-pool-dot-on={index < current}></span>
        </IconBtn>
      {:else}
        <span class="dnd-pool-dot" class:dnd-pool-dot-on={index < current}></span>
      {/if}
    {/each}
  </span>
{:else}
  <div class="dnd-pool dnd-pool-plate">
    <Stat label={title} value={current} sub="of {max}" title={note} />
  </div>
{/if}

<style>
  .dnd-pool {
    display: flex;
    min-width: 0;
  }

  .dnd-pool-plate {
    flex-direction: column;
  }

  .dnd-pool-pips {
    align-items: center;
    gap: var(--space-3);
  }

  .dnd-pool-title {
    display: flex;
    flex: 1 1 auto;
    align-items: baseline;
    gap: var(--space-2);
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
  }

  .dnd-pool-title > :global(.dnd-label) {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dnd-pool-note {
    overflow: hidden;
    font-size: var(--text-xs);
    text-overflow: ellipsis;
    color: var(--ink-faint);
  }

  .dnd-pool-count {
    flex: none;
    font-family: var(--font-figures);
    font-size: var(--text-sm);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.2;
    color: var(--ink);
  }

  .dnd-pool-slash {
    color: var(--ink-faint);
    padding: 0 var(--space-0);
  }

  .dnd-pool-row {
    display: flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    justify-content: flex-end;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-pool-row:has(:global(.dnd-iconbtn)) {
    gap: 0;
  }

  .dnd-pool-row > :global(.dnd-iconbtn),
  .dnd-pool-dots > :global(.dnd-iconbtn) {
    inline-size: auto;
    block-size: auto;
    padding: var(--space-0);
  }

  .dnd-pool-row > :global(.dnd-iconbtn.dnd-iconbtn-on),
  .dnd-pool-dots > :global(.dnd-iconbtn) {
    background: none;
  }

  .dnd-pool-row > :global(.dnd-iconbtn:hover:not(:disabled)),
  .dnd-pool-dots > :global(.dnd-iconbtn:hover:not(:disabled)) {
    background: var(--ground-veil);
  }

  .dnd-pool-pip,
  .dnd-pool-dot {
    display: block;
    box-sizing: border-box;
    border: var(--border-hair) solid var(--metal);
    border-radius: var(--radius-pill);
    background: none;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-pool-pip {
    inline-size: 0.75rem;
    block-size: 0.75rem;
  }

  .dnd-pool-dot {
    inline-size: 0.5rem;
    block-size: 0.5rem;
  }

  .dnd-pool-pip-on,
  .dnd-pool-dot-on {
    background: var(--metal);
  }

  .dnd-pool-dots {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: var(--space-0);
  }

  .dnd-pool-dots:has(:global(.dnd-iconbtn)) {
    gap: 0;
  }

  .dnd-pool-mark {
    margin-inline-end: var(--space-0);
    font-size: var(--text-xs);
    white-space: nowrap;
    color: var(--ink-faint);
  }

  @media (max-width: 40rem) {
    .dnd-pool-dots > :global(.dnd-iconbtn) {
      min-inline-size: 0;
      min-block-size: 0;
    }
  }
</style>
