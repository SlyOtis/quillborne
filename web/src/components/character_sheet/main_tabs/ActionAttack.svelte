<script lang="ts">
  import type {CharacterAction, Damage} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {
    getCastingLines,
    getFeatLeft,
    getHeld,
    getSpellCasting,
    isActionReady,
    postCast,
    putActionUsed,
    rollAttack,
    rollAttackWithAmmo,
    rollDamage,
    rollDamageWithAmmo
  } from "$lib/engine";
  import {getAmmunition, getAmmunitionType} from "$lib/rules/sheet";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";

  let {action, now}: {
    /** The action the card offers. */
    action: CharacterAction
    /** The time held spells and forms are read against. */
    now: number
  } = $props()

  const {inventory, info, spells, feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const TYPES = {Action: 'Action', Bonus: 'Bonus action', Reaction: 'Reaction', Other: 'Other'} as const

  const spell = $derived(action.spellId ? $spells.find(one => one.id === action.spellId) : undefined)
  const held = $derived(getHeld($info, now))
  const ready = $derived(isActionReady(action, held))
  const used = $derived(($info.used ?? []).includes(action.name))
  const casting = $derived(spell && $rules.resolved ? getSpellCasting(spell, getCastingLines($info.spells, $rules.resolved), $rules.resolved.scope) : undefined)
  const toHit = $derived(casting && spell?.attack ? casting.attack : action.toHit ?? 0)
  const save = $derived(action.save ?? (spell?.save ? {dc: casting?.saveDc ?? 0, type: spell.save, onSuccess: ''} : undefined))
  const saveWord = $derived(save ? $rules.system?.attributes.find(one => one.id === save.type)?.short ?? save.type.toUpperCase() : '')
  const needs = $derived(action.requires ? ($rules.system?.forms?.find(one => one.id === action.requires)?.title ?? $spells.find(one => one.id === action.requires)?.title ?? action.requires) : '')
  const leveled = $derived(spell && spell.level > 0 ? spell : undefined)
  const slotLeft = $derived(leveled ? Object.entries($info.spells?.slots ?? {}).some(([level, max]) => Number(level) >= leveled.level && max > ($info.spells?.expended?.[Number(level)] ?? 0)) : false)
  const free = $derived.by(() => {
    const feat = leveled?.feature ? $feats.find(one => one.id === leveled.feature) : undefined
    return feat ? {title: feat.title, left: getFeatLeft($feats, feat)} : undefined
  })

  let weapon = $derived(action.itemId ? $inventory.find(item => item.id === action.itemId) : undefined)
  let spends = $derived(weapon && $rules.system ? getAmmunitionType(weapon, $rules.system) : '')
  let equippedAmmo = $derived(weapon && $rules.system ? getAmmunition($inventory, weapon, $rules.system) : null)
  let spent = $derived(($rules.system?.items?.categories?.find(one => one.id === spends)?.title ?? spends).toLowerCase())

  const dry = $derived(!ready || (Boolean(spends) && !equippedAmmo))
  const sign = (value: number) => `${value >= 0 ? '+' : ''}${value}`
  const renderDamage = (damage: Damage) =>
    `${damage.amount}d${damage.dice}${damage.bonus ? `${damage.bonus > 0 ? '+' : ''}${damage.bonus}` : ''}${damage.type ? ` ${damage.type}` : ''}`
  const line = $derived([action.description, action.range ? `${action.range.normal} ft` : ''].filter(Boolean).join(' · '))

  async function rollToHit() {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(action.name, true)
    if (equippedAmmo) await rollAttackWithAmmo(action.name, toHit, equippedAmmo.id)
    else await rollAttack(action.name, toHit)
  }

  async function rollHurt(damage: Damage, name = action.name) {
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    putActionUsed(action.name, true)
    if (equippedAmmo) await rollDamageWithAmmo(name, damage.dice, damage.amount, damage.bonus, equippedAmmo.id)
    else await rollDamage(name, damage.dice, damage.amount, damage.bonus)
  }

  async function cast(withFree: boolean) {
    if (!leveled) return
    const slot = withFree ? 0 : Object.keys($info.spells?.slots ?? {}).map(Number).sort((a, b) => a - b)
      .find(level => level >= leveled.level && ($info.spells?.slots?.[level] ?? 0) > ($info.spells?.expended?.[level] ?? 0))
    if (slot === undefined) return
    if (await postCast(leveled, slot, $rules.resolved, withFree)) putActionUsed(action.name, true)
  }
</script>

<li class="dnd-action" class:dnd-action-dry={dry} class:dnd-action-used={used}>
    <header class="dnd-action-head">
        <h4 class="dnd-action-name">{action.name}</h4>
        <span class="dnd-action-tags">
            <span class="dnd-action-type">{TYPES[action.type] ?? action.type}</span>
            {#if action.atWill}<Chip still>At will</Chip>{/if}
        </span>
    </header>

    {#if needs && !ready}
        <span class="dnd-action-line dnd-action-need">Needs {needs}{line ? ` · ${line}` : ''}</span>
    {:else if line}
        <span class="dnd-action-line">{line}</span>
    {/if}

    {#if action.layout === 'Attack'}
        <div class="dnd-action-figures">
            {#if save}
                <span class="dnd-action-save"><b>DC {save.dc}</b> {saveWord} save</span>
            {:else}
                <Button variant="secondary" size="sm" disabled={dry} title={spends && !equippedAmmo ? `No ${spent} left` : `Roll ${action.name} to hit`} onclick={rollToHit}>
                    {sign(toHit)} to hit
                </Button>
            {/if}
            {#each action.damage ?? [] as damage, at (at)}
                <Button variant="ghost" size="sm" disabled={dry} title="Roll {action.name} damage" onclick={() => rollHurt(damage)}>
                    {renderDamage(damage)}
                </Button>
            {/each}
            {#if action.alternate}
                {#each action.alternate.damage as damage, at (at)}
                    <Button variant="ghost" size="sm" disabled={dry} title="Roll {action.name} damage {action.alternate.note}" onclick={() => rollHurt(damage, `${action.name} (${action.alternate?.note})`)}>
                        {renderDamage(damage)} {action.alternate.note}
                    </Button>
                {/each}
            {/if}
        </div>
    {/if}

    {#if leveled}
        <div class="dnd-action-figures">
            <Button variant="secondary" size="sm" disabled={dry || !slotLeft} title="Cast {leveled.title} with the lowest slot left" onclick={() => cast(false)}>
                Cast with a slot
            </Button>
            {#if free}
                <Button variant="ghost" size="sm" disabled={dry || free.left === 0} title="Cast {leveled.title} free from {free.title}" onclick={() => cast(true)}>
                    Free from {free.title}, {free.left} left
                </Button>
            {/if}
        </div>
    {/if}

    <footer class="dnd-action-foot">
        <span>{used ? 'Used this turn' : 'Not used yet'}</span>
        <IconBtn title={used ? `Take back ${action.name}` : `Mark ${action.name} used`} tone="ink" active={used} onclick={() => putActionUsed(action.name, !used)}>
            <Glyph name="check" size="sm" />
        </IconBtn>
    </footer>
</li>

<style>
    .dnd-action {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-3);
        list-style: none;
        border-radius: var(--radius-md);
        background: var(--texture-noise), linear-gradient(180deg, var(--ground-raised) 0%, var(--ground) 100%);
        box-shadow: var(--rim-thin), var(--shadow-sm);
        transition: opacity 0.18s ease, filter 0.18s ease, box-shadow 0.18s ease;
    }

    .dnd-action:hover:not(.dnd-action-dry) {
        box-shadow: var(--rim-thin), inset 0 0 1.2rem -0.4rem var(--ember-glow), var(--shadow-sm);
    }

    .dnd-action-dry {
        opacity: 0.55;
        filter: grayscale(0.6);
    }

    .dnd-action-head {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        gap: var(--space-1) var(--space-2);
        min-width: 0;
    }

    .dnd-action-name {
        margin: 0;
        min-width: 0;
        font-family: var(--font-display);
        font-size: var(--text-md);
        font-weight: 700;
        color: var(--metal-bright);
        text-shadow: 0 1px 0 var(--shadow-ink);
        overflow-wrap: anywhere;
    }

    .dnd-action-tags {
        display: inline-flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .dnd-action-type {
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ember);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .dnd-action-line {
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .dnd-action-need {
        font-style: italic;
    }

    .dnd-action-figures {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .dnd-action-save {
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .dnd-action-save b {
        font-family: var(--font-figures);
        font-size: var(--text-xl);
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--metal-bright);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .dnd-action-foot {
        display: flex;
        align-items: center;
        justify-content: flex-end;
        gap: var(--space-1);
        margin-top: auto;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-action-used .dnd-action-foot {
        color: var(--metal);
    }
</style>
