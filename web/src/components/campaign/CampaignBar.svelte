<script lang="ts" module>
  export type BarStop = { id: string; label: string }

  export const SECTIONS: { id: string; label: string; under: BarStop[] }[] = [
    { id: 'overview', label: 'Overview', under: [] },
    {
      id: 'story',
      label: 'Story',
      under: [
        { id: 'sessions', label: 'Sessions' },
        { id: 'entries', label: 'Lore' }
      ]
    },
    {
      id: 'people',
      label: 'Party',
      under: [
        { id: 'party', label: 'Characters' },
        { id: 'npcs', label: 'NPCs' },
        { id: 'members', label: 'Players' }
      ]
    },
    {
      id: 'world',
      label: 'World',
      under: [
        { id: 'maps', label: 'Maps' },
        { id: 'places', label: 'Places' },
        { id: 'vehicles', label: 'Vehicles' }
      ]
    },
    {
      id: 'gear',
      label: 'Gear',
      under: [
        { id: 'items', label: 'Items' }
      ]
    },
    {
      id: 'table',
      label: 'Table',
      under: [{ id: 'encounter', label: 'Encounter' }]
    }
  ]

  /** Names the section a stop belongs to, so a page opened straight from a link shows the right one. */
  export function getSection(stop: string): string {
    return SECTIONS.find((entry) => entry.under.some((one) => one.id === stop))?.id ?? 'overview'
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    stop,
    onopen,
    tail
  }: {
    /** The sub navigation entry the page is showing. */
    stop: string
    /** Runs with the stop the reader picked. */
    onopen: (stop: string) => void
    /** Controls placed at the end of the bar. */
    tail?: Snippet
  } = $props()

  const section = $derived(getSection(stop))
  const under = $derived(SECTIONS.find((entry) => entry.id === section)?.under ?? [])
</script>

{#if under.length > 0}
<nav class="camp-bar" aria-label="Campaign">
  {#each under as entry (entry.id)}
    <button
      type="button"
      class="camp-jump"
      class:camp-jump-on={entry.id === stop}
      aria-current={entry.id === stop ? 'page' : undefined}
      onclick={() => onopen(entry.id)}
    >
      {entry.label}
    </button>
  {/each}

  <span class="camp-bar-run"></span>

  {#if tail}{@render tail()}{/if}
</nav>
{/if}

<style>
  .camp-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
    width: 100%;
    max-width: min(100%, var(--shell-hold-max, 100%));
    min-width: 0;
    margin-inline: auto;
    padding-block: var(--space-2);
    padding-inline: var(--shell-hold-pad, var(--space-4));
  }

  .camp-jump {
    flex: none;
    min-height: calc(var(--space-6) + var(--space-1));
    padding: var(--space-1) var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: transparent;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .camp-jump:hover {
    background: var(--ground-veil);
    color: var(--ink);
  }

  .camp-jump:active {
    transform: scale(0.98);
  }

  .camp-jump-on,
  .camp-jump-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .camp-jump:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .camp-bar-run {
    flex: 1;
    min-width: 0;
  }
</style>
