<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { CharacterInventoryItem } from '$lib/character.types'
  import { getChargesLine, getDamageLine, getGrantLines } from '$lib/resources'
  import type { RuleSystem } from '$lib/rules/spec.types'

  const {
    item,
    system,
    charges,
    facts
  }: {
    /** The item as a sheet carries it. */
    item: CharacterInventoryItem
    /** The rule system whose names its grants and damage are written in. */
    system: RuleSystem | null
    /** Drawn in place of the plain charge count, such as a stepper that spends them. */
    charges?: Snippet
    /** Facts about this one copy written before the item's own, such as where it is stored. */
    facts?: Snippet
  } = $props()

  const grants = $derived(item.grants)
  const shape = $derived(item.properties)
  const lines = $derived(grants && system ? getGrantLines({ ...grants, spells: [], features: [], charges: { ...grants.charges, max: 0 } }, system) : [])

  function getOrdinal(level: number): string {
    const tail = level % 100 >= 11 && level % 100 <= 13 ? 'th' : (['th', 'st', 'nd', 'rd'][level % 10] ?? 'th')
    return `${level}${tail}`
  }

  function getCost(spell: { charges: number; note: string }): string {
    if (spell.charges > 0) return `${spell.charges} ${spell.charges === 1 ? 'charge' : 'charges'}`
    return spell.note ? spell.note.charAt(0).toUpperCase() + spell.note.slice(1) : 'At will'
  }
</script>

<div class="dnd-item-card">
  {#if grants && grants.charges.max > 0 && system}
    <div class="item-card-charges">
      {#if charges}
        {@render charges()}
      {:else}
        <span><b class="item-card-label">Charges</b> <b>{grants.charges.max}</b></span>
      {/if}
      {#if grants.charges.regain || grants.charges.last}
        <p class="item-card-quiet">Regains {getChargesLine(grants.charges, system).replace(/^\d+, regains /, '')}</p>
      {/if}
    </div>
  {/if}
  {#if grants?.spells.length}
    <ul class="item-card-spells" aria-label="Spells {item.title} casts">
      {#each grants.spells as spell, index (index)}
        <li>
          <span><i>{spell.name}</i> <span class="item-card-quiet">({spell.level === 0 ? 'Cantrip' : getOrdinal(spell.level)})</span></span>
          <span>{getCost(spell)}</span>
        </li>
      {/each}
    </ul>
  {/if}
  <dl class="dnd-facts item-card-facts">
    {#if item.attunement?.required}<dt>Attunement</dt><dd>{item.attunement.attuned ? 'Attuned' : 'Required, not attuned'}</dd>{/if}
    {@render facts?.()}
    {#if shape?.damage}<dt>Damage</dt><dd>{getDamageLine(shape.damage, system)}{shape.magic ? `, +${shape.magic} magic` : ''}</dd>{/if}
    {#if shape?.versatile}<dt>Two hands</dt><dd>{getDamageLine(shape.versatile, system)}</dd>{/if}
    {#if shape?.range}<dt>Range</dt><dd>{shape.range.normal}/{shape.range.max} ft</dd>{/if}
    {#if shape?.ac}<dt>Armor class</dt><dd>{shape.ac.base}{shape.ac.bonus ? ` + ${shape.ac.bonus}` : ''}</dd>{/if}
    {#if shape?.strength}<dt>Strength</dt><dd>{shape.strength} or slowed</dd>{/if}
    {#if shape?.stealth}<dt>Stealth</dt><dd>Disadvantage while worn</dd>{/if}
    {#if shape?.use}<dt>When used</dt><dd>{system?.items?.uses?.find((one) => one.id === shape.use?.effect)?.title ?? shape.use.effect} {shape.use.roll}</dd>{/if}
    {#if (shape?.capacity ?? 0) > 0 && !facts}<dt>Holds</dt><dd>{shape?.capacity} lb{shape?.weightless ? ', weighing nothing' : ''}</dd>{/if}
    {#each lines as line, index (index)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}
    <dt>Weight</dt><dd>{item.weight} lb</dd>
    <dt>Worth</dt><dd>{item.value.amount} {item.value.currency}</dd>
  </dl>
  {#each grants?.features ?? [] as feature, index (index)}
    <p class="item-card-prose">{#if feature.name}<b>{feature.name}.</b>{' '}{/if}{feature.text}</p>
  {/each}
  {#if item.description}<p class="item-card-prose">{item.description}</p>{/if}
</div>

<style>
  .dnd-item-card {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .item-card-facts {
    grid-template-columns: minmax(0, 8rem) minmax(0, 1fr);
    gap: 0 var(--space-4);
  }

  .item-card-facts :global(dt),
  .item-card-facts :global(dd) {
    display: flex;
    align-items: center;
    min-block-size: 1.75em;
    padding-block: var(--space-1);
    background: linear-gradient(color-mix(in srgb, var(--ink) 8%, transparent), color-mix(in srgb, var(--ink) 8%, transparent)) bottom / 100% var(--border-hair) no-repeat;
  }

  .item-card-facts :global(dd) {
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
  }

  .item-card-label {
    font-family: var(--font-display);
    letter-spacing: var(--tracking-wide);
    color: var(--metal);
  }

  .item-card-quiet {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .item-card-charges {
    display: grid;
    gap: var(--space-1);
    padding-block: var(--space-2);
    border-block: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .item-card-spells {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-1);
    margin: 0;
    padding: 0 0 var(--space-2);
    list-style: none;
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .item-card-spells li {
    display: flex;
    justify-content: space-between;
    gap: var(--space-3);
    font-size: var(--text-sm);
  }

  .item-card-spells li > span:last-child {
    flex: none;
    color: var(--ink-dim);
  }

  .item-card-prose {
    margin: 0;
    max-inline-size: var(--size-read-max);
    line-height: 1.6;
    font-family: var(--font-prose);
    color: var(--ink);
  }
</style>
