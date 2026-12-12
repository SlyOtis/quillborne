<script lang="ts">
  import { getAssetTab } from '$lib/api'
  import type { Spell } from '$lib/api/types'
  import { getSpellLevel } from '$lib/resources'
  import BlockReader from '$components/ui/BlockReader.svelte'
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
    <span class="dnd-spell-rule" aria-hidden="true"></span>
    <p class="dnd-spell-kin">{kin}{spell.is_ritual ? ' (ritual)' : ''}</p>
  </header>

  <dl class="dnd-spell-facts">
    {#each facts as fact (fact.label)}
      <div class="dnd-spell-fact">
        <dt class="dnd-label">{fact.label}</dt>
        <dd>{fact.value}</dd>
      </div>
    {/each}
  </dl>

  <span class="dnd-spell-rule" aria-hidden="true"></span>

  {#if spell.description.trim()}
    <BlockReader value={spell.description} openAsset={getAssetTab} />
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
    gap: var(--space-3);
    min-width: 0;
    padding: var(--space-4) var(--space-5) var(--space-5);
    border-radius: var(--radius-lg);
    background:
      radial-gradient(ellipse 70% 30% at 50% 0%, color-mix(in srgb, var(--ember) 6%, transparent) 0%, transparent 70%),
      var(--texture-noise),
      var(--ground-plate);
    box-shadow: var(--rim-thin), inset 0 0 16px 2px var(--shade-hard), var(--shadow-sm);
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
    font-size: var(--text-xl);
    font-weight: 700;
    font-variant-caps: small-caps;
    letter-spacing: var(--tracking-wide);
    line-height: 1.15;
    overflow-wrap: break-word;
    color: var(--metal-bright);
    text-shadow: 0 1px 0 var(--shadow-ink), 0 0 10px color-mix(in srgb, var(--ember-glow) 50%, transparent);
  }

  .dnd-spell-rule {
    display: block;
    height: var(--border-hair);
    background: linear-gradient(90deg, var(--metal), var(--metal-dim) 45%, transparent);
    box-shadow: 0 1px 0 var(--shadow-ink);
  }

  .dnd-spell-kin {
    margin: var(--space-1) 0 0;
    font-style: italic;
    color: var(--ink-dim);
    text-transform: capitalize;
  }

  .dnd-spell-facts {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--space-3) var(--space-4);
    margin: 0;
  }

  .dnd-spell-fact {
    display: grid;
    align-content: start;
    gap: var(--space-0);
    min-width: 0;
  }

  .dnd-spell-fact dd {
    margin: 0;
    overflow-wrap: anywhere;
    color: var(--ink);
  }

  .dnd-spell-line {
    margin: 0;
  }

  .dnd-spell-line b {
    font-family: var(--font-display);
    font-weight: 700;
    letter-spacing: var(--tracking-wide);
    color: var(--metal);
    text-shadow: 0 1px 0 var(--shadow-ink);
  }

  .dnd-spell-chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
  }

  .dnd-spell-note {
    margin: 0;
    font-size: var(--text-xs);
    font-style: italic;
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

  @container (max-width: 34rem) {
    .dnd-spell-facts {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  :global(:root[data-design='plain']) .dnd-spell {
    background: var(--ground);
    box-shadow: none;
  }

  :global(:root[data-design='plain']) .dnd-spell-rule {
    background: var(--metal);
    box-shadow: none;
  }
</style>
