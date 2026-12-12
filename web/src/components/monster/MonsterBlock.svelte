<script lang="ts">
  import type { Monster } from '$lib/api/types'
  import { getInline, type Marks } from '$lib/blocks'
  import { rollAttack, rollDamage } from '$lib/engine'
  import { getDamageDice, getFeatureRuns, getHitDice, getMonsterAction, getMonsterBlock, getMonsterStats, getSigned } from '$lib/rules/monster'
  import type { MonsterFeature, MonsterFeatureKind, MonsterSystem } from '$lib/rules/monster.types'
  import Button from '$components/ui/Button.svelte'
  import Chip from '$components/ui/Chip.svelte'

  const {
    system,
    monster,
    layout = 'full',
    rolls = false
  }: {
    /** The monster system every word and figure on the block is taken from. */
    system: MonsterSystem
    /** The monster drawn, as stored or as the builder holds it. */
    monster: Pick<Monster, 'name' | 'size' | 'type' | 'alignment' | 'challenge' | 'stats'>
    /** Full draws every line of the block; compact leaves out the hit points and the languages and writes the abilities on one line, for a fight. */
    layout?: 'full' | 'compact'
    /** Draws a button for every to-hit and damage roll of a feature, written to the roll log. */
    rolls?: boolean
  } = $props()

  const stats = $derived(getMonsterStats(system, monster.stats))
  const block = $derived(getMonsterBlock(system, monster))
  const words = $derived(system.labels)
  const compact = $derived(layout === 'compact')
  const proficient = $derived(system.tiers.find((one) => one.value === 1)?.name ?? '')
  const kin = $derived(stats.subtypes.length ? `${block.type} (${stats.subtypes.join(', ')})` : block.type)
  const speeds = $derived(block.speeds.map((one) => `${one.name} ${one.value} ${system.distance}`).join(', '))
  const senses = $derived(block.senses.map((one) => `${one.name} ${one.value} ${system.distance}`).join(', '))
  const defences = $derived(
    [
      { label: words.vulnerabilities, names: block.vulnerabilities },
      { label: words.resistances, names: block.resistances },
      { label: words.immunities, names: block.immunities },
      { label: words.conditionImmunities, names: block.conditionImmunities }
    ].filter((one) => one.names.length > 0)
  )
  const sections = $derived(system.features.filter((kind) => (stats.features[kind.id] ?? []).length > 0))
</script>

{#snippet marked(text: string, marks: Marks | undefined)}
  {#if marks?.italic}
    <em>{@render marked(text, { ...marks, italic: false })}</em>
  {:else if marks?.bold}
    <strong>{@render marked(text, { ...marks, bold: false })}</strong>
  {:else}{text}{/if}
{/snippet}

{#snippet prose(text: string)}
  {#each getInline(text) as run, index (index)}
    {#if 'ref' in run && run.ref === 'break'}
      <br />
    {:else if 'ref' in run}
      {run.mark}{run.label}
    {:else}
      {@render marked(run.text, run.marks)}
    {/if}
  {/each}
{/snippet}

{#snippet roll(title: string, word: string, onclick: () => void)}
  <Button variant="secondary" size="sm" {title} label={title} {onclick}>{word}</Button>
{/snippet}

{#snippet feat(kind: MonsterFeatureKind, feature: MonsterFeature)}
  {@const action = getMonsterAction(system, block, feature)}
  {@const named = `${monster.name} ${feature.name}`}
  <p class="dnd-monster-feat">{#each getFeatureRuns(system, kind, feature, action) as run, index (index)}{#if run.mark === 'name'}<b>{run.text}</b>{:else if run.mark === 'lead'}<i>{run.text}</i>{:else}{run.text}{/if}{/each}{@render prose(feature.text)}</p>
  {#if rolls && (action.attack !== null || action.hit.length || action.failure.length)}
    <div class="dnd-monster-rolls">
      {#if action.attack !== null}
        {@const bonus = action.attack}
        {@render roll(`Roll ${feature.name} to hit`, getSigned(bonus), () => void rollAttack(named, bonus))}
      {/if}
      {#each [...action.hit, ...action.failure].filter((one) => one.dice > 0) as one, index (index)}
        {@render roll(`Roll ${feature.name} ${one.type} damage`, `${getDamageDice(one)} ${one.type}`, () => void rollDamage(named, one.die, one.dice, one.flat))}
      {/each}
    </div>
  {/if}
{/snippet}

<article class="dnd-monster" class:dnd-monster-compact={compact} aria-label={monster.name}>
  <div class="dnd-monster-flow" class:dnd-monster-flow-split={sections.length > 0}>
    <div class="dnd-monster-top">
      <header class="dnd-monster-head">
        <h2 class="dnd-monster-name">{monster.name}</h2>
        <p class="dnd-monster-kin">{block.size} {kin}, {block.alignment}</p>
        {#if block.flags.length}
          <p class="dnd-monster-flags">
            {#each block.flags as flag (flag)}<Chip still>{flag}</Chip>{/each}
          </p>
        {/if}
      </header>

      <dl class="dnd-facts dnd-monster-facts">
        <dt>{words.armorClass}</dt>
        <dd>{stats.ac}{#if stats.ac_note}{' '}<span class="dnd-monster-aside">({stats.ac_note})</span>{/if}</dd>
        <dt>{words.initiative}</dt>
        <dd>{getSigned(block.initiative)} ({block.initiativeScore})</dd>
        {#if !compact}
          <dt>{words.hitPoints}</dt>
          <dd>{block.hitPoints} ({getHitDice(stats.hit_dice, block)})</dd>
        {/if}
        <dt>{words.speed}</dt>
        <dd>{speeds || `0 ${system.distance}`}</dd>
      </dl>

      <div class="dnd-monster-abilities" role="list">
        {#each block.abilities as ability (ability.id)}
          <div class="dnd-monster-ability" class:dnd-monster-lit={ability.proficient} role="listitem">
            <abbr class="dnd-monster-short" title={ability.name}>{ability.short}</abbr>
            {#if !compact}<span class="dnd-monster-figure">{ability.score}</span>{/if}
            <span class="dnd-monster-mod" title={words.modifier}>{getSigned(ability.mod)}</span>
            <span class="dnd-monster-save" title="{words.save}{ability.proficient ? `, ${proficient}` : ''}">
              {#if ability.proficient}<span class="dnd-monster-mark" role="img" aria-label={proficient}></span>{/if}
              {words.save} {getSigned(ability.save)}
            </span>
          </div>
        {/each}
      </div>

      <dl class="dnd-facts dnd-monster-facts">
        {#if block.skills.length}
          <dt>{words.skills}</dt>
          <dd>{block.skills.map((one) => `${one.name} ${getSigned(one.value)}`).join(', ')}</dd>
        {/if}
        {#each defences as one (one.label)}
          <dt>{one.label}</dt>
          <dd>{one.names.join(', ')}</dd>
        {/each}
        <dt>{words.senses}</dt>
        <dd>{senses ? `${senses}; ` : ''}{words.passivePerception} {block.passivePerception}</dd>
        {#if !compact}
          <dt>{words.languages}</dt>
          <dd>{block.languages.join(', ') || words.none}</dd>
        {/if}
        <dt>{words.challenge}</dt>
        <dd>{block.challenge?.name ?? ''} ({words.experience} {(block.challenge?.xp ?? 0).toLocaleString('en-US')}; {words.proficiency} {getSigned(block.prof)})</dd>
      </dl>
    </div>

    {#each sections as kind (kind.id)}
      <section class="dnd-monster-part" aria-label={kind.name}>
        <div class="dnd-monster-lead">
          <h3 class="dnd-monster-part-name">{kind.name}</h3>
          {#if kind.legendary && stats.legendary_uses}
            <p class="dnd-monster-feat">
              <b>{words.legendaryUses}:</b>
              {stats.legendary_uses}{#if stats.legendary_lair_uses}{' '}({stats.legendary_lair_uses} {words.inLair}){/if}.
            </p>
          {/if}
          {@render feat(kind, stats.features[kind.id][0])}
        </div>
        {#each stats.features[kind.id].slice(1) as feature, index (index)}
          {@render feat(kind, feature)}
        {/each}
      </section>
    {/each}
  </div>
</article>

<style>
  .dnd-monster {
    container-type: inline-size;
    min-width: 0;
    padding: var(--space-5);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    line-height: 1.5;
  }

  .dnd-monster-flow {
    min-width: 0;
  }

  .dnd-monster-top {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    break-inside: avoid;
  }

  .dnd-monster-head {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-monster-name {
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

  .dnd-monster-kin {
    margin: 0;
    font-style: italic;
    color: var(--ink-dim);
  }

  .dnd-monster-flags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: var(--space-1) 0 0;
  }

  .dnd-monster-facts {
    grid-template-columns: minmax(min(7rem, 35%), max-content) minmax(0, 1fr);
    gap: var(--space-1) var(--space-5);
  }

  .dnd-monster-aside {
    color: var(--ink-dim);
  }

  .dnd-monster-abilities {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-monster-ability {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-0);
    min-width: 0;
    padding: var(--space-2) var(--space-1);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    text-align: center;
  }

  .dnd-monster-short {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    text-decoration: none;
    color: var(--ink-faint);
  }

  .dnd-monster-figure {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1.1;
    color: var(--ink);
  }

  .dnd-monster-mod {
    font-family: var(--font-figures);
    font-size: var(--text-sm);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }

  .dnd-monster-save {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums lining-nums;
    white-space: nowrap;
    color: var(--ink-faint);
  }

  .dnd-monster-lit .dnd-monster-save {
    color: var(--metal-bright);
  }

  .dnd-monster-mark {
    display: inline-block;
    width: 0.4em;
    height: 0.4em;
    border-radius: var(--radius-pill);
    background: var(--metal);
  }

  .dnd-monster-part {
    min-width: 0;
  }

  .dnd-monster-lead {
    break-inside: avoid;
  }

  .dnd-monster-part-name {
    margin: var(--space-5) 0 var(--space-2);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.2;
    color: var(--ink);
  }

  .dnd-monster-feat {
    margin: 0 0 var(--space-3);
    font-family: var(--font-prose);
    font-size: var(--text-sm);
    line-height: 1.65;
    color: var(--ink);
    break-inside: avoid;
  }

  .dnd-monster-feat b {
    font-weight: 600;
    font-style: italic;
    color: var(--ink);
  }

  .dnd-monster-feat i {
    color: var(--ink-dim);
  }

  .dnd-monster-rolls {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin: calc(var(--space-1) * -1) 0 var(--space-3);
    break-inside: avoid;
  }

  .dnd-monster-compact {
    padding: var(--space-4);
  }

  .dnd-monster-compact .dnd-monster-name {
    font-size: var(--text-xl);
  }

  .dnd-monster-compact .dnd-monster-mod {
    font-size: var(--text-md);
    color: var(--ink);
  }

  @container (max-width: 30rem) {
    .dnd-monster-abilities {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  @container (min-width: 46rem) {
    .dnd-monster-flow-split {
      columns: 2;
      column-gap: var(--space-7);
    }

    .dnd-monster-flow-split .dnd-monster-top {
      margin-block-end: var(--space-2);
    }
  }
</style>
