<script lang="ts">
  import { getContext } from 'svelte'
  import type { Readable } from 'svelte/store'
  import type { RulesState } from '$lib/rules/store'
  import type { PanelField, ResolvedCharacter } from '$lib/rules/spec.types'
  import Pool from '$components/ui/Pool.svelte'

  const {
    skip = []
  }: {
    /** Panel ids the bespoke sheet layout already renders. */
    skip?: string[]
  } = $props()

  const rules = getContext<Readable<RulesState>>('rules')

  const panels = $derived($rules.resolved?.panels.filter((panel) => !skip.includes(panel.id)) ?? [])

  function getEntry(resolved: ResolvedCharacter, field: PanelField) {
    if (field.source === 'attribute') {
      const entry = resolved.attributes.find((candidate) => candidate.id === field.id)
      return entry && { title: entry.title, value: entry.value, note: String(entry.score) }
    }
    if (field.source === 'skill') {
      const entry = resolved.skills.find((candidate) => candidate.id === field.id)
      return entry && { title: entry.title, value: entry.value, note: entry.tier }
    }
    if (field.source === 'save') {
      const entry = resolved.saves.find((candidate) => candidate.id === field.id)
      return entry && { title: entry.title, value: entry.value, note: entry.tier }
    }
    if (field.source === 'sense') {
      const entry = resolved.senses.find((candidate) => candidate.id === field.id)
      return entry && { title: entry.title, value: entry.value, note: entry.unit }
    }
    const entry = resolved.derived.find((candidate) => candidate.id === field.id)
    return entry && { title: entry.title, value: entry.value, note: entry.unit }
  }
</script>

{#if $rules.error}
  <div class="dnd-rule-panels-error">{$rules.error}</div>
{:else if $rules.resolved}
  {#each panels as panel (panel.id)}
    <section class="dnd-rule-panel">
      <h3 class="dnd-rule-panel-title">{panel.title}</h3>
      <div class="dnd-rule-panel-body dnd-rule-panel-{panel.layout}">
        {#each panel.fields as field (field.source + field.id)}
          {#if field.source === 'pool'}
            {@const pool = $rules.resolved.pools.find((candidate) => candidate.id === field.id)}
            {#if pool}
              <Pool title={pool.title} note={pool.description} max={pool.max} current={pool.remaining} view={pool.view} />
            {/if}
          {:else}
            {@const entry = getEntry($rules.resolved, field)}
            {#if entry}
              <div class="dnd-rule-panel-entry">
                <span class="dnd-rule-panel-value">{entry.value}</span>
                {#if entry.note}<span class="dnd-rule-panel-note">{entry.note}</span>{/if}
                <span class="dnd-rule-panel-label">{entry.title}</span>
              </div>
            {/if}
          {/if}
        {/each}
      </div>
    </section>
  {/each}
{/if}

<style>
  .dnd-rule-panel {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-5);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
  }

  .dnd-rule-panel-title {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.25;
    color: var(--ink);
  }

  .dnd-rule-panel-body {
    display: grid;
    gap: var(--space-2);
  }

  .dnd-rule-panel-grid {
    grid-template-columns: repeat(auto-fit, minmax(min(var(--space-8), 100%), 1fr));
  }

  .dnd-rule-panel-row {
    grid-auto-flow: column;
    grid-auto-columns: minmax(var(--space-8), 1fr);
    overflow-x: auto;
  }

  .dnd-rule-panel-list {
    grid-template-columns: 1fr;
  }

  .dnd-rule-panel-body > :global(.dnd-pool-pips) {
    grid-column: 1 / -1;
  }

  .dnd-rule-panel-entry {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-1);
    padding: var(--space-3) var(--space-2);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .dnd-rule-panel-value {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    font-variant-numeric: lining-nums tabular-nums;
    line-height: 1.1;
    color: var(--ink);
  }

  .dnd-rule-panel-label {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    text-align: center;
    color: var(--ink-faint);
  }

  .dnd-rule-panel-note {
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-rule-panels-error {
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    color: var(--ink);
    font-size: var(--text-sm);
  }
</style>
