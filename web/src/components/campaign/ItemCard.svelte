<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { CharacterInventoryItem } from '$lib/character.types'
  import { getChargesLine, getDamageLine, getGrantLines } from '$lib/resources'
  import type { RuleSystem } from '$lib/rules/spec.types'
  import Chip from '$components/ui/Chip.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'

  const {
    item,
    system,
    type,
    face = '',
    charges,
    facts,
    acts
  }: {
    /** The item as a sheet carries it. */
    item: CharacterInventoryItem
    /** The rule system whose names its grants and damage are written in. */
    system: RuleSystem | null
    /** The type line under the picture. */
    type: string
    /** A picture drawn square at the head of the card. */
    face?: string
    /** Drawn in place of the plain charge count, such as a stepper that spends them. */
    charges?: Snippet
    /** Facts about this one copy written before the item's own, such as where it is stored. */
    facts?: Snippet
    /** The buttons at the foot of the card. */
    acts?: Snippet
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
  {#if face}
    <span class="item-card-face"><StoredImage src={face} alt={item.title} /></span>
  {/if}
  <span class="item-card-line">
    <span>{type}</span>
    <Chip still rarity={item.rarity}>{item.rarity}</Chip>
    {#if item.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
  </span>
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
  {#if acts}<span class="item-card-acts">{@render acts()}</span>{/if}
</div>

<style>
  .dnd-item-card {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .item-card-facts {
    grid-template-columns: minmax(0, 8rem) minmax(0, 1fr);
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

  .item-card-face {
    display: block;
    aspect-ratio: 1;
    overflow: hidden;
    border-radius: var(--radius-md);
  }

  .item-card-face :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .item-card-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    color: var(--ink-dim);
  }

  .item-card-prose {
    margin: 0;
    font-family: var(--font-prose);
    color: var(--ink);
  }

  .item-card-acts {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
</style>
