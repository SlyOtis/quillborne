<script lang="ts">
  import IconBtn from './IconBtn.svelte'
  import Stat from './Stat.svelte'

  const {
    title,
    note,
    max,
    current,
    view = 'plate',
    onput
  }: {
    /** The name of the pool. */
    title: string
    /** When it is regained, written under the name. */
    note?: string
    /** How many points the pool holds when full. */
    max: number
    /** How many points are left in it. */
    current: number
    /** The design the pool is drawn in: a tile carrying the figure, a row of pips spent one by one, or a short run of dots after its name. */
    view?: 'plate' | 'pips' | 'dots'
    /** Runs with the new count when a pip is pressed; without it the pips only show. */
    onput?: (current: number) => void
  } = $props()

  const pips = $derived(Array.from({ length: Math.max(0, max) }, (_, index) => index))

  function press(index: number) {
    onput?.(Math.max(0, Math.min(max, index < current ? index : index + 1)))
  }
</script>

{#if view === 'pips'}
  <div class="dnd-pool dnd-pool-pips">
    <header class="dnd-pool-head">
      <span class="dnd-pool-title">
        <span class="dnd-label">{title}</span>
        {#if note}<span class="dnd-pool-note">{note}</span>{/if}
      </span>
      <span class="dnd-pool-count">{current}<span class="dnd-pool-slash">/</span>{max}</span>
    </header>

    <div class="dnd-pool-row">
      {#each pips as index (index)}
        {#if onput}
          <IconBtn tone="ember" active={index < current} title={`Toggle ${title} point ${index + 1}`} onclick={() => press(index)}>
            <span class="dnd-pool-pip" class:dnd-pool-pip-on={index < current}></span>
          </IconBtn>
        {:else}
          <span class="dnd-pool-pip" class:dnd-pool-pip-on={index < current}></span>
        {/if}
      {/each}
    </div>
  </div>
{:else if view === 'dots'}
  <span class="dnd-pool-dots" title="{title}: {current} of {max} left{note ? `, ${note}` : ''}">
    <span class="dnd-pool-mark">{title}</span>
    {#each pips as index (index)}
      <span class="dnd-pool-dot" class:dnd-pool-dot-on={index < current}></span>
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
    flex-direction: column;
    min-width: 0;
  }

  .dnd-pool-pips {
    justify-content: space-between;
    gap: var(--space-2);
  }

  .dnd-pool-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: var(--space-3);
  }

  .dnd-pool-title {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    min-width: 0;
  }

  .dnd-pool-note {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-pool-count {
    font-family: var(--font-figures);
    font-size: var(--text-lg);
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
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-pool-row:has(:global(.dnd-iconbtn)) {
    gap: 0;
    margin-inline-start: calc(var(--space-2) * -1);
  }

  .dnd-pool-pip {
    display: block;
    inline-size: 0.75rem;
    block-size: 0.75rem;
    border-radius: var(--radius-pill);
    background: var(--stone);
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-pool-pip-on {
    background: var(--metal);
  }

  .dnd-pool-dots {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: var(--space-0);
  }

  .dnd-pool-mark {
    margin-inline-end: var(--space-0);
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-pool-dot {
    inline-size: 0.5rem;
    block-size: 0.5rem;
    border-radius: var(--radius-pill);
    background: var(--stone);
  }

  .dnd-pool-dot-on {
    background: var(--metal);
  }

  .dnd-pool-row :global(.dnd-iconbtn.dnd-iconbtn-on) {
    background: none;
  }

  .dnd-pool-row :global(.dnd-iconbtn:hover:not(:disabled)) {
    background: var(--ground-veil);
  }
</style>
