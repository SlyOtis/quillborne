<script lang="ts">
  import type {CharacterAction, Damage} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {
    counted,
    getCastingLines,
    getFeatLeft,
    getHeld,
    getSpellCasting,
    getUseLine,
    isActionReady,
    postCast,
    putActionUsed,
    putStatistics,
    rollAttack,
    rollAttackWithAmmo,
    rollDamage,
    rollDamageWithAmmo,
    type CountedEntry
  } from "$lib/engine";
  import type {Statistics} from "$lib/character.types";
  import {getAmmunition, getAmmunitionType} from "$lib/rules/sheet";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Table, {type TableColumn, type TableRow} from "$components/ui/Table.svelte";

  let {actions, now, view = 'tab'}: {
    /** The attacks of one action type, one row each. */
    actions: CharacterAction[]
    /** The time held spells and forms are read against. */
    now: number
    /** `tab` lists the attacks as rows of a table, `page` as cards with their figures large. */
    view?: 'tab' | 'page'
  } = $props()

  const {inventory, info, spells, feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const columns: TableColumn[] = [
    {key: 'title', label: 'Attack', width: 'minmax(6em, 2fr)'},
    {key: 'range', label: 'Range', width: '6.5em'},
    {key: 'hit', label: 'Hit / DC', width: '5.5em'},
    {key: 'damage', label: 'Damage', width: '6.5em'},
    {key: 'notes', label: 'Notes', width: 'minmax(6em, 2fr)'},
    {key: 'actions', label: ''}
  ]

  type Hurt = {damage: Damage, name: string, label: string, title: string}

  type Attack = TableRow & {
    action: CharacterAction
    kind: string
    range: string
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
    const far = Boolean(action.range && action.range.max > action.range.normal)
    const reach = action.range ? (far ? `${action.range.normal} (${action.range.max})` : `${action.range.normal} ft.${weapon ? ' Reach' : ''}`) : ''
    const category = weapon && system?.items?.weaponCategories?.find(one => one.id === weapon.properties?.weapon)?.title
    const leveled = spell && spell.level > 0 ? spell : undefined
    const feat = leveled?.feature ? $feats.find(one => one.id === leveled.feature) : undefined
    const alternate = action.alternate
    return {
      id: action.name,
      action,
      kind: weapon ? `${action.description === 'Ranged attack' ? 'Ranged' : 'Melee'} Weapon` : spell ? 'Spell' : action.description ?? '',
      range: reach,
      notes: [...new Set((action.damage ?? []).map(damage => damage.type).filter(Boolean))].map(type => type.charAt(0).toUpperCase() + type.slice(1)).concat(action.properties ?? [], category ?? [], far && action.range ? `Range (${action.range.normal}/${action.range.max})` : '').filter(Boolean).join(', '),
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
  }))

  const attack = (row: TableRow) => row as Attack

  async function rollToHit(row: Attack) {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(row.action.name, true)
    if (row.entry) putStatistics(row.entry, {use: 1})
    if (row.ammoId) await rollAttackWithAmmo(row.action.name, row.toHit, row.ammoId, row.entry)
    else await rollAttack(row.action.name, row.toHit, row.entry)
  }

  async function rollHurt(row: Attack, hurt: Hurt) {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(row.action.name, true)
    const {dice, amount, bonus} = hurt.damage
    if (row.entry && row.save) putStatistics(row.entry, {use: 1})
    if (row.ammoId) await rollDamageWithAmmo(hurt.name, dice, amount, bonus, row.ammoId, row.entry)
    else await rollDamage(hurt.name, dice, amount, bonus, row.entry)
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

{#snippet cell(key: string, given: TableRow)}
    {@const row = attack(given)}
    {#if key === 'title'}
        <span class="title" class:dry={row.dry}>
            <span class="name" title={row.action.name}>{row.action.name}</span>
            {#if row.needs}
                <span class="sub need">Needs {row.needs}</span>
            {:else if row.kind}
                <span class="sub">{row.kind}</span>
            {/if}
            {#if row.action.atWill}<Chip still>At will</Chip>{/if}
        </span>
    {:else if key === 'range'}
        {#if row.range}<span class="range" class:dry={row.dry}>{row.range}</span>{/if}
    {:else if key === 'hit'}
        {#if row.save}
            <span class="save" class:dry={row.dry}><b>DC {row.save.dc}</b> {row.save.word}</span>
        {:else}
            <span class="stack">
                <Button variant="secondary" size="sm" fill disabled={row.dry} title={row.dryTitle || `Roll ${row.action.name} to hit`} onclick={() => rollToHit(row)}>
                    {sign(row.toHit)}
                </Button>
            </span>
        {/if}
    {:else if key === 'damage'}
        {#if row.hurts.length}
            <span class="stack">
                {#each row.hurts as hurt, at (at)}
                    <Button variant="secondary" size="sm" fill disabled={row.dry} title={row.dryTitle || `Roll ${hurt.name} damage, ${hurt.title}`} onclick={() => rollHurt(row, hurt)}>
                        {hurt.label}
                    </Button>
                {/each}
            </span>
        {/if}
    {:else if key === 'notes'}
        {#if row.notes || row.leveled}
            <span class="notes" class:dry={row.dry}>
                {#if row.leveled}
                    <Button variant="secondary" size="sm" disabled={row.dry || !row.leveled.slotLeft} title="Cast {row.leveled.title} with the lowest slot left" onclick={() => cast(row, false)}>
                        Cast with a slot
                    </Button>
                    {#if row.leveled.free}
                        <Button variant="ghost" size="sm" disabled={row.dry || row.leveled.free.left === 0} title="Cast {row.leveled.title} free from {row.leveled.free.title}" onclick={() => cast(row, true)}>
                            Free from {row.leveled.free.title}, {row.leveled.free.left} left
                        </Button>
                    {/if}
                {/if}
                {#if row.notes}<span class="note" title={row.notes}>{row.notes}</span>{/if}
            </span>
        {/if}
    {/if}
{/snippet}

{#snippet used(given: TableRow)}
    {@const row = attack(given)}
    <IconBtn title={row.used ? `Take back ${row.action.name}` : `Mark ${row.action.name} used`} tone="ink" active={row.used} onclick={() => putActionUsed(row.action.name, !row.used)}>
        <Glyph name="check" size="sm" />
    </IconBtn>
{/snippet}

{#if view === 'page'}
    <ul class="dnd-attacks">
        {#each rows as row (row.id)}
            <li class="dnd-attack" class:dnd-attack-dry={row.dry} class:dnd-attack-used={row.used} use:counted={row.entry}>
                <span class="dnd-attack-head">
                    {@render cell('title', row)}
                    {@render used(row)}
                </span>
                <span class="dnd-attack-figures">
                    {#if row.save}
                        <span class="dnd-attack-figure"><b>DC {row.save.dc}</b><small>{row.save.word} save</small></span>
                    {:else}
                        <span class="dnd-attack-figure"><b>{sign(row.toHit)}</b><small>to hit</small></span>
                    {/if}
                    {#each row.hurts as hurt, at (at)}
                        <span class="dnd-attack-figure"><b>{hurt.label}</b><small>{hurt.damage.type || 'damage'}</small></span>
                    {/each}
                </span>
                <span class="dnd-attack-acts">
                    {#if !row.save}
                        <Button variant="secondary" size="sm" disabled={row.dry} title={row.dryTitle || `Roll ${row.action.name} to hit`} onclick={() => rollToHit(row)}>Hit</Button>
                    {/if}
                    {#each row.hurts as hurt, at (at)}
                        <Button variant="secondary" size="sm" disabled={row.dry} title={row.dryTitle || `Roll ${hurt.name} damage, ${hurt.title}`} onclick={() => rollHurt(row, hurt)}>{row.hurts.length > 1 ? hurt.label : 'Damage'}</Button>
                    {/each}
                </span>
                {#if row.range}<span class="dnd-attack-range">{row.range}</span>{/if}
                {@render cell('notes', row)}
                {#if row.counts}<span class="dnd-attack-stamp">{getUseLine(row.counts)}</span>{/if}
            </li>
        {/each}
    </ul>
{:else}
    <Table {columns} {rows} {cell} actions={used} />
{/if}

<style>
    .title {
        display: grid;
        justify-items: start;
        gap: var(--space-0);
        min-width: 0;
    }

    .name {
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    .sub {
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 400;
        color: var(--ink-faint);
    }

    .need {
        color: var(--ember);
    }

    .range {
        white-space: nowrap;
        font-family: var(--font-figures);
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--ink-dim);
    }

    .stack {
        display: grid;
        gap: var(--space-1);
    }

    .save {
        white-space: nowrap;
        color: var(--ink-dim);
    }

    .save b {
        font-family: var(--font-figures);
        font-variant-numeric: lining-nums tabular-nums;
        font-weight: 600;
        color: var(--ink);
    }

    .notes {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
    }

    .note {
        display: block;
        min-width: 0;
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dry,
    .dry .name {
        color: var(--ink-faint);
    }

    .dnd-attacks {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(15rem, 100%), 1fr));
        gap: var(--space-3);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .dnd-attack {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        padding: var(--space-4) var(--space-5);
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
        align-items: flex-start;
        justify-content: space-between;
        gap: var(--space-2);
        min-width: 0;
    }

    .dnd-attack-figures {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: var(--space-2) var(--space-5);
        margin-block-start: auto;
        padding-block-start: var(--space-1);
    }

    .dnd-attack-figure {
        display: grid;
        gap: var(--space-0);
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
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-attack-acts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
    }

    .dnd-attack-range {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-attack-stamp {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-faint);
        text-align: end;
    }
</style>
