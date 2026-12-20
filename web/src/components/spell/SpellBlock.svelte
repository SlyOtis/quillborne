<script lang="ts">
  import { getAssetTab } from '$lib/api'
  import type { Spell } from '$lib/api/types'
  import { getSpellLevel } from '$lib/resources'
  import { MarBlockReader } from '@nimling/marblocks/svelte/reader'
  import Chip from '$components/ui/Chip.svelte'

  const {
    spell
  }: {
    /** The spell drawn, as stored or as the builder holds it. */
    spell: Omit<Spell, 'id' | 'user_id' | 'owner_id' | 'created_at' | 'updated_at'>
  } = $props()

  const school = $derived(spell.school.trim())
  const kin = $derived(
    spell.level === 0 ? [school, 'cantrip'].filter(Boolean).join(' ') : [getSpellLevel(spell.level), school].filter(Boolean).join(' ')
  )
  const material = $derived(spell.components.includes('M') && spell.material.trim() ? spell.material.trim() : '')
  const facts = $derived(
    [
      { label: 'Level', value: getSpellLevel(spell.level) },
      { label: 'Casting time', value: `${spell.casting_time}${spell.is_ritual ? ' (ritual)' : ''}` },
      { label: 'Range/Area', value: spell.range_area },
      { label: 'Components', value: `${spell.components.join(', ')}${material ? ' *' : ''}` },
      { label: 'Duration', value: spell.is_concentration ? `Concentration, ${spell.duration}` : spell.duration },
      { label: 'School', value: school },
      { label: 'Attack/Save', value: spell.attack_save },
      { label: 'Damage/Effect', value: spell.damage_effect }
    ].map((one) => ({ ...one, value: one.value.trim() || 'None' }))
  )
  const source = $derived([spell.source.trim(), spell.source_page > 0 ? `page ${spell.source_page}` : ''].filter(Boolean).join(', '))
</script>

<article class="dnd-spell" aria-label={spell.name}>
  <header class="dnd-spell-head">
    <h2 class="dnd-spell-name">{spell.name}</h2>
    <p class="dnd-spell-kin">{kin}{spell.is_ritual ? ' (ritual)' : ''}</p>
  </header>

  <dl class="dnd-facts dnd-spell-facts">
    {#each facts as fact (fact.label)}
      <dt>{fact.label}</dt>
      <dd>{fact.value}</dd>
    {/each}
  </dl>

  {#if spell.description.trim()}
    <div class="dnd-spell-prose"><MarBlockReader value={spell.description} readonlyDisplay="block" openAsset={getAssetTab} /></div>
  {/if}

  {#if spell.higher_levels.trim()}
    <p class="dnd-spell-line"><b>At Higher Levels.</b> {spell.higher_levels}</p>
  {/if}

  {#if material}
    <p class="dnd-spell-note">* {material}</p>
  {/if}

  {#if spell.tags.length}
    <p class="dnd-spell-line dnd-spell-chips">
      <b>Spell tags</b>
      {#each spell.tags as tag (tag)}<Chip still>{tag}</Chip>{/each}
    </p>
  {/if}

  {#if spell.classes.length}
    <p class="dnd-spell-line dnd-spell-chips">
      <b>Available for</b>
      {#each spell.classes as one (one)}<Chip still>{one}</Chip>{/each}
    </p>
  {/if}

  {#if source}
    <p class="dnd-spell-note">
      {#if spell.source_url.trim()}
        <a class="dnd-spell-link" href={spell.source_url} target="_blank" rel="noreferrer">{source}</a>
      {:else}
        {source}
      {/if}
    </p>
  {/if}
</article>

<style>
  .dnd-spell {
    container-type: inline-size;
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-5);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    line-height: 1.5;
  }

  .dnd-spell-head {
    display: grid;
    gap: var(--space-1);
  }

  .dnd-spell-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.15;
    overflow-wrap: break-word;
    color: var(--ink);
  }

  .dnd-spell-kin {
    margin: 0;
    font-style: italic;
    color: var(--ink-dim);
  }

  .dnd-spell-kin::first-letter {
    text-transform: uppercase;
  }

  .dnd-spell-facts {
    gap: var(--space-1) var(--space-5);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .dnd-spell-facts dd {
    overflow-wrap: anywhere;
  }

  .dnd-spell-prose {
    min-width: 0;
    max-width: var(--size-read-max);
    font-family: var(--font-prose);
    line-height: 1.65;
  }

  .dnd-spell-line {
    margin: 0;
    max-width: var(--size-read-max);
    font-family: var(--font-prose);
    line-height: 1.65;
  }

  .dnd-spell-line b {
    font-weight: 600;
    font-style: italic;
    color: var(--ink);
  }

  .dnd-spell-chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    font-family: var(--font-body);
  }

  .dnd-spell-chips b {
    font-style: normal;
    font-weight: 500;
    color: var(--ink-faint);
  }

  .dnd-spell-note {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-spell-link {
    color: var(--metal);
    text-underline-offset: 0.2em;
  }

  .dnd-spell-link:hover {
    color: var(--metal-bright);
  }

  .dnd-spell-link:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  @container (min-width: 40rem) {
    .dnd-spell-facts {
      grid-template-columns: max-content minmax(0, 1fr) max-content minmax(0, 1fr);
    }
  }
</style>
