<script lang="ts" module>
  import type {CharacterAction as Act, CharacterSpell} from "$lib/character.types";
  import type {RuleSystem} from "$lib/rules/spec.types";

  export const ACTION_TYPES = {Action: 'Action', Bonus: 'Bonus action', Reaction: 'Reaction', Other: 'Other'} as const

  /** The short-hand terms an attack is told by at its card's foot, the action type first: its type, at will, its range, its damage types, and to hit or the save. */
  export function getAttackTerms(action: Act, spells: CharacterSpell[], system: RuleSystem | null | undefined): string[] {
    const spell = action.spellId ? spells.find(one => one.id === action.spellId) : undefined
    const save = action.save?.type ?? spell?.save
    const far = Boolean(action.range && action.range.max > action.range.normal)
    const reach = action.range ? (far ? `${action.range.normal}/${action.range.max} ft` : `${action.range.normal} ft`) : ''
    return [
      ACTION_TYPES[action.type],
      action.atWill ? 'At will' : '',
      reach,
      ...new Set([...(action.damage ?? []), ...(action.alternate?.damage ?? [])].map(damage => damage.type).filter(Boolean)),
      save ? `${system?.attributes.find(one => one.id === save)?.short ?? save.toUpperCase()} save` : 'To hit'
    ].filter(Boolean)
  }
</script>

<script lang="ts">
  import { collapse } from "$lib/collapse";
  import { clock, getWhenTitle } from "$lib/dates";
  import type {CharacterAction, Damage} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {
    counted,
    getCastingLines,
    getFeatLeft,
    getHeld,
    getSpellCasting,
    getStatisticLines,
    getUseLine,
    isActionReady,
    postCast,
    postSaveCall,
    putActionUsed,
    putStatistics,
    putSuperCrit,
    rollAttack,
    rollAttackWithAmmo,
    rollDamage,
    rollDamageWithAmmo,
    superCrits,
    type CountedEntry
  } from "$lib/engine";
  import type {Statistics} from "$lib/character.types";
  import {getAmmunition, getAmmunitionType} from "$lib/rules/sheet";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Chip from "$components/ui/Chip.svelte";
  import {getQueryTerms, putQueryTerm, query} from "$lib/navigation";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";

  let {actions, now, compact = false}: {
    /** The attacks of one action type, one row each. */
    actions: CharacterAction[]
    /** The time held spells and forms are read against. */
    now: number
    /** Draws each attack as one dense row whose chips, notes and use stats open under it, for the one page layout's panel. */
    compact?: boolean
  } = $props()

  const {inventory, info, spells, feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  type Hurt = {damage: Damage, name: string, label: string, title: string}

  type Attack = {
    id: string
    action: CharacterAction
    kind: string
    glyph: GlyphName
    terms: string[]
    notes: string
    toHit: number
    save?: {dc: number, word: string}
    hurts: Hurt[]
    needs: string
    dry: boolean
    dryTitle: string
    used: boolean
    ammoId?: string
    entry?: CountedEntry
    counts?: Statistics
    leveled?: {title: string, level: number, slotLeft: boolean, free?: {title: string, left: number}}
  }

  const sign = (value: number) => `${value >= 0 ? '+' : ''}${value}`
  const renderDice = (damage: Damage) => `${damage.amount}d${damage.dice}${damage.bonus ? `${damage.bonus > 0 ? '+' : ''}${damage.bonus}` : ''}`

  const chosen = $derived(getQueryTerms($query, 'actionTerm'))
  let statted = $state<Record<string, boolean>>({})
  let unfolded = $state<Record<string, boolean>>({})
  const held = $derived(getHeld($info, now))
  const lines = $derived($rules.resolved ? getCastingLines($info.spells, $rules.resolved) : [])

  const rows = $derived(actions.map((action): Attack => {
    const system = $rules.system
    const spell = action.spellId ? $spells.find(one => one.id === action.spellId) : undefined
    const weapon = action.itemId ? $inventory.find(item => item.id === action.itemId) : undefined
    const casting = spell && $rules.resolved ? getSpellCasting(spell, lines, $rules.resolved.scope) : undefined
    const spends = weapon && system ? getAmmunitionType(weapon, system) : ''
    const ammo = weapon && system ? getAmmunition($inventory, weapon, system) : null
    const spent = (system?.items?.categories?.find(one => one.id === spends)?.title ?? spends).toLowerCase()
    const ready = isActionReady(action, held)
    const save = action.save ?? (spell?.save ? {dc: casting?.saveDc ?? 0, type: spell.save} : undefined)
    const category = weapon && system?.items?.weaponCategories?.find(one => one.id === weapon.properties?.weapon)?.title
    const leveled = spell && spell.level > 0 ? spell : undefined
    const feat = leveled?.feature ? $feats.find(one => one.id === leveled.feature) : undefined
    const alternate = action.alternate
    return {
      id: action.name,
      action,
      kind: weapon ? `${action.description === 'Ranged attack' ? 'Ranged' : 'Melee'} Weapon` : spell ? 'Spell' : action.description ?? '',
      glyph: weapon ? 'weapon' : spell ? 'sparkles' : 'bolt',
      terms: getAttackTerms(action, $spells, system),
      notes: [...(action.properties ?? []), category ?? ''].filter(Boolean).join(', '),
      toHit: casting && spell?.attack ? casting.attack : action.toHit ?? 0,
      save: save ? {dc: save.dc, word: system?.attributes.find(one => one.id === save.type)?.short ?? save.type.toUpperCase()} : undefined,
      hurts: [
        ...(action.damage ?? []).map(damage => ({damage, name: action.name, label: renderDice(damage), title: [renderDice(damage), damage.type].filter(Boolean).join(' ')})),
        ...(alternate?.damage ?? []).map(damage => ({damage, name: `${action.name} (${alternate?.note})`, label: renderDice(damage), title: [renderDice(damage), damage.type, alternate?.note].filter(Boolean).join(' ')}))
      ],
      needs: !ready && action.requires ? (system?.forms?.find(one => one.id === action.requires)?.title ?? $spells.find(one => one.id === action.requires)?.title ?? action.requires) : '',
      dry: !ready || (Boolean(spends) && !ammo),
      dryTitle: spends && !ammo ? `No ${spent} left` : '',
      used: ($info.used ?? []).includes(action.name),
      ammoId: ammo?.id,
      entry: weapon ? {part: 'inventory', id: weapon.id} : spell ? {part: 'spells', id: spell.id} : undefined,
      counts: weapon ?? spell,
      leveled: leveled && {
        title: leveled.title,
        level: leveled.level,
        slotLeft: Object.entries($info.spells?.slots ?? {}).some(([level, max]) => Number(level) >= leveled.level && max > ($info.spells?.expended?.[Number(level)] ?? 0)),
        free: feat ? {title: feat.title, left: getFeatLeft($feats, feat)} : undefined
      }
    }
  }).filter(row => chosen.every(term => row.terms.includes(term))).sort((a, b) => (b.counts?.last_used_at ?? '').localeCompare(a.counts?.last_used_at ?? '')))

  const putTerm = (term: string) => putQueryTerm('actionTerm', term)

  async function rollToHit(row: Attack) {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(row.action.name, true)
    if (row.entry) putStatistics(row.entry, {use: 1})
    const natural = row.ammoId
      ? await rollAttackWithAmmo(row.action.name, row.toHit, row.ammoId, row.entry)
      : await rollAttack(row.action.name, row.toHit, row.entry)
    putSuperCrit(row.action.name, natural === 20)
  }

  async function rollHurt(row: Attack, hurt: Hurt) {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(row.action.name, true)
    const {dice, amount, bonus} = hurt.damage
    const crit = $superCrits.includes(row.action.name)
    if (crit) putSuperCrit(row.action.name, false)
    if (row.entry && row.save) putStatistics(row.entry, {use: 1})
    if (row.ammoId) await rollDamageWithAmmo(hurt.name, dice, amount, bonus, row.ammoId, row.entry, crit)
    else await rollDamage(hurt.name, dice, amount, bonus, row.entry, crit)
  }

  async function rollBoth(row: Attack) {
    if (row.save) postSaveCall(row.action.name, row.save.dc, row.save.word)
    else await rollToHit(row)
    if (row.hurts[0]) await rollHurt(row, row.hurts[0])
  }

  async function cast(row: Attack, withFree: boolean) {
    const spell = $spells.find(one => one.id === row.action.spellId)
    if (!spell || !row.leveled) return
    const level = row.leveled.level
    const slot = withFree ? 0 : Object.keys($info.spells?.slots ?? {}).map(Number).sort((a, b) => a - b)
      .find(one => one >= level && ($info.spells?.slots?.[one] ?? 0) > ($info.spells?.expended?.[one] ?? 0))
    if (slot === undefined) return
    if (await postCast(spell, slot, $rules.resolved, withFree)) putActionUsed(row.action.name, true)
  }
</script>

{#snippet named(row: Attack)}
    <span class="name" class:dry={row.dry} title={row.action.name}>{row.action.name}</span>
{/snippet}

{#snippet noted(row: Attack)}
    {#if row.needs}<span class="sub need">Needs {row.needs}</span>{/if}
    {#if row.notes}<span class="note" title={row.notes}>{row.notes}</span>{/if}
{/snippet}

{#snippet acts(row: Attack)}
    <span class="dnd-attack-acts">
        {#if !row.save}
            <IconBtn disabled={row.dry} title={row.dryTitle || `Roll ${row.action.name} to hit`} onclick={() => rollToHit(row)}><Glyph name="bullseye" /></IconBtn>
        {/if}
        {#each row.hurts as hurt, at (at)}
            <IconBtn disabled={row.dry} title={row.dryTitle || `Roll ${hurt.name} damage, ${hurt.title}`} onclick={() => rollHurt(row, hurt)}><Glyph name="flame" /></IconBtn>
        {/each}
        {#if row.leveled}
            <IconBtn disabled={row.dry || !row.leveled.slotLeft} title="Cast {row.leveled.title} with the lowest slot left" onclick={() => cast(row, false)}><Glyph name="sparkles" /></IconBtn>
            {#if row.leveled.free}
                <IconBtn disabled={row.dry || row.leveled.free.left === 0} count={row.leveled.free.left} title="Cast {row.leveled.title} free from {row.leveled.free.title}, {row.leveled.free.left} left" onclick={() => cast(row, true)}><Glyph name="star" /></IconBtn>
            {/if}
        {/if}
        {#if row.hurts.length}
            <FrameBtn filled disabled={row.dry} title={row.dryTitle || (row.save ? `Call the DC ${row.save.dc} ${row.save.word} save and roll the damage` : `Roll ${row.action.name} to hit and the damage`)} onclick={() => rollBoth(row)}><Glyph name="dice" /></FrameBtn>
        {/if}
    </span>
{/snippet}

{#snippet chips(row: Attack)}
    <span class="dnd-attack-chips">
        {#each row.terms.filter(term => term !== 'To hit' && !term.endsWith(' save')) as term, at (term)}
            <Chip outline tone={at === 0 ? 'metal' : undefined} on={chosen.includes(term)} onclick={() => putTerm(term)}>{term}</Chip>
        {/each}
    </span>
{/snippet}

{#snippet stamp(row: Attack)}
    {#if row.counts}
        <button type="button" class="dnd-attack-stamp dnd-when" aria-expanded={statted[row.id] === true} title={getWhenTitle(row.counts.last_used_at ?? '', $clock)} onclick={() => (statted = {...statted, [row.id]: statted[row.id] !== true})}>{getUseLine(row.counts, $clock)}</button>
        <div inert={statted[row.id] !== true} use:collapse={{ open: statted[row.id] === true }}>
            <dl class="dnd-facts">{#each getStatisticLines(row.counts, $clock) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}</dl>
        </div>
    {/if}
{/snippet}

{#if compact}
<ul class="dnd-attack-rows">
    {#each rows as row (row.id)}
        {@const open = unfolded[row.id] === true}
        <li class="dnd-attack-row" class:dnd-attack-dry={row.dry} class:dnd-attack-used={row.used} class:dnd-attack-row-open={open} use:counted={row.entry}>
            <span class="dnd-attack-line">
                <span class="dnd-attack-glyph" title={row.kind}><Glyph name={row.glyph} /></span>
                <button type="button" class="dnd-attack-fold" aria-expanded={open} onclick={() => (unfolded = {...unfolded, [row.id]: !open})}>
                    {@render named(row)}
                    <span class="dnd-attack-key" class:dry={row.dry}>{row.save ? `DC ${row.save.dc} ${row.save.word}` : `${sign(row.toHit)} to hit`}{#if row.hurts.length}<small> · {row.hurts.map(hurt => hurt.title).join(' or ')}</small>{/if}</span>
                </button>
                {@render acts(row)}
            </span>
            <div class="dnd-attack-more" inert={!open} use:collapse={{ open }}>
                {@render chips(row)}
                {#if $superCrits.includes(row.action.name)}<small class="dnd-attack-crit"><Glyph name="bolt" />Super crit</small>{/if}
                {@render noted(row)}
                {@render stamp(row)}
            </div>
        </li>
    {/each}
</ul>
{:else}
<ul class="dnd-attacks dnd-cards">
    {#each rows as row (row.id)}
        <li class="dnd-attack dnd-frame dnd-frame-bracket" class:dnd-attack-dry={row.dry} class:dnd-attack-used={row.used} use:counted={row.entry}>
            <span class="dnd-attack-head">
                <span class="dnd-attack-glyph" title={row.kind}><Glyph name={row.glyph} /></span>
                {@render named(row)}
                {@render acts(row)}
            </span>
            {@render chips(row)}
            <span class="dnd-attack-figure" class:dry={row.dry}>
                {#if row.save}
                    <b>{row.save.dc}</b><small>DC, {row.save.word} save</small>
                {:else}
                    <b>{sign(row.toHit)}</b><small>to hit</small>
                {/if}
                {#if $superCrits.includes(row.action.name)}<small class="dnd-attack-crit"><Glyph name="bolt" />Super crit</small>{/if}
            </span>
            {#if row.hurts.length}
                <span class="dnd-attack-damage" class:dry={row.dry}>{row.hurts.map(hurt => hurt.title).join(' or ')}</span>
            {/if}
            {@render noted(row)}
            {@render stamp(row)}
        </li>
    {/each}
</ul>
{/if}

<style>
    .name {
        flex: 1 1 auto;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-weight: 600;
        font-size: var(--text-lg);
        color: var(--ink);
    }

    .sub {
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .need {
        color: var(--ember);
    }

    .note {
        display: block;
        min-width: 0;
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .dry {
        color: var(--ink-faint);
    }

    .dnd-attacks {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .dnd-attack {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        font-size: var(--text-sm);
        transition: background-color var(--speed) var(--ease);
    }

    .dnd-attack-used {
        background: var(--metal-wash);
    }

    .dnd-attack-dry {
        opacity: 0.6;
    }

    .dnd-attack-head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 2.25rem;
    }

    .dnd-attack-glyph {
        display: flex;
        flex: none;
        color: var(--metal);
    }

    .dnd-attack-acts {
        display: flex;
        flex: none;
        align-items: center;
        block-size: 2.25rem;
    }

    .dnd-attack-chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
    }

    .dnd-attack-crit {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        color: var(--ember);
    }

    .dnd-attack-figure {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        margin-block-start: var(--space-1);
    }

    .dnd-attack-figure b {
        font-family: var(--font-figures);
        font-size: var(--text-xl);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        letter-spacing: var(--tracking-tight);
        line-height: 1;
        color: var(--ink);
    }

    .dnd-attack-figure small {
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .dnd-attack-damage {
        min-width: 0;
        font-size: var(--text-md);
        color: var(--ink);
        overflow-wrap: anywhere;
    }

    .dnd-attack-stamp {
        align-self: flex-end;
        margin-block-start: auto;
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        font-size: var(--text-xs);
        color: var(--ink-faint);
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .dnd-attack-stamp:hover {
        color: var(--ink);
    }

    .dnd-attack-rows {
        display: flex;
        flex-direction: column;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .dnd-attack-row {
        display: flex;
        flex-direction: column;
        min-width: 0;
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .dnd-attack-row:last-child {
        background-image: none;
    }

    .dnd-attack-line {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 1.75em;
        padding: var(--space-1);
    }

    .dnd-attack-line .dnd-attack-acts {
        block-size: var(--size-icon);
    }

    .dnd-attack-fold {
        display: flex;
        flex: 1 1 auto;
        align-items: baseline;
        gap: var(--space-2);
        min-width: 0;
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        text-align: start;
        color: inherit;
        cursor: pointer;
    }

    .dnd-attack-fold .name {
        flex: 0 1 auto;
        font-size: var(--text-sm);
    }

    .dnd-attack-fold:hover .name,
    .dnd-attack-row-open .name {
        color: var(--metal-bright);
    }

    .dnd-attack-fold:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
    }

    .dnd-attack-key {
        flex: none;
        font-family: var(--font-figures);
        font-size: var(--text-sm);
        font-variant-numeric: lining-nums tabular-nums;
        white-space: nowrap;
        color: var(--ink);
    }

    .dnd-attack-key small {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-attack-more {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
        padding-inline: var(--space-1);
    }

    .dnd-attack-row-open .dnd-attack-more {
        padding-block-end: var(--space-2);
    }
</style>
