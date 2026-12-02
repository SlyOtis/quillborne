<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getCastingLines, getFeatLeft, getHeld, postFeatureUse, postTurn} from "$lib/engine";
  import {getAttackActions, isActionShown} from "$lib/rules/sheet";
  import type {ActionType} from "$lib/character.types";
  import {navigate, resolvedRoute} from "sly-svelte-location-router";
  import ActionAttack from "./ActionAttack.svelte";
  import ActionSpecial from "./ActionSpecial.svelte";
  import FeatureUses from "./FeatureUses.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Row from "$components/ui/Row.svelte";
  import Section from "$components/ui/Section.svelte";

  const {actions, info, feats, inventory, proficients} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const TYPES: {type: ActionType, title: string, filter: string}[] = [
    {type: 'Action', title: 'Actions', filter: 'action'},
    {type: 'Bonus', title: 'Bonus actions', filter: 'bonus'},
    {type: 'Reaction', title: 'Reactions', filter: 'reaction'},
    {type: 'Other', title: 'Other', filter: 'other'}
  ]
  const FILTERS = [
    {id: 'attack', title: 'Attack'},
    {id: 'action', title: 'Action'},
    {id: 'bonus', title: 'Bonus action'},
    {id: 'reaction', title: 'Reaction'},
    {id: 'other', title: 'Other'},
    {id: 'limited', title: 'Limited use'}
  ]

  const filter = $derived(new URLSearchParams($resolvedRoute.search ?? '').get('actions') ?? '')

  function putFilter(id: string) {
    const next = new URLSearchParams($resolvedRoute.search ?? '')
    if (id) next.set('actions', id)
    else next.delete('actions')
    const search = next.toString()
    navigate(`${$resolvedRoute.path}${search ? `?${search}` : ''}`)
  }

  let now = $state(Date.now())

  $effect(() => {
    const tick = setInterval(() => (now = Date.now()), 15000)
    return () => clearInterval(tick)
  })

  const held = $derived(getHeld($info, now))
  const attacks = $derived(getAttackActions($actions, $inventory, $proficients, $rules.resolved).filter(a => a.layout === 'Attack' && isActionShown(filter, 'attack', a.type)))
  const groups = $derived(TYPES.map(one => ({...one, attacks: attacks.filter(a => a.type === one.type)})).filter(one => one.attacks.length))
  const specials = $derived($actions.filter(a => a.layout !== 'Attack' && isActionShown(filter, 'special', a.type)))
  const shaping = $derived($feats.filter(feat => feat.uses?.options?.length && feat.uses.options.every(one => one.form)))
  const limited = $derived($feats.filter(feat => feat.uses && !shaping.includes(feat) && isActionShown(filter, 'limited', feat.action)))
  const casting = $derived.by(() => {
    if (!$rules.resolved) return ''
    const lines = getCastingLines($info.spells, $rules.resolved)
    if (lines.length) return lines.map(line => `${line.title} ${line.attack >= 0 ? '+' : ''}${line.attack}, DC ${line.saveDc}`).join(' · ')
    if (!$info.spells?.modifier) return ''
    const attack = $rules.resolved.scope['derived.spellAttack'] ?? 0
    return `Spell attack ${attack >= 0 ? '+' : ''}${attack}, spell save DC ${$rules.resolved.scope['derived.spellSaveDc'] ?? 0}`
  })
  const formOf = (id?: string) => id ? $rules.system?.forms?.find(one => id === one.id) : undefined
</script>

<div class="root">
    <header class="head">
        <span class="casting">{casting}</span>
        <Button variant="ghost" size="sm" title="Start a new turn: no action taken yet" onclick={postTurn}>New turn</Button>
    </header>

    <div class="quick" role="group" aria-label="Show only">
        <Chip on={!filter} onclick={() => putFilter('')}>All</Chip>
        {#each FILTERS as one (one.id)}
            <Chip on={filter === one.id} onclick={() => putFilter(one.id)}>{one.title}</Chip>
        {/each}
    </div>

    <div class="main">
        <div class="groups">
            {#each groups as group (group.type)}
                <Section title={group.title}>
                    <ActionAttack actions={group.attacks} {now} />
                </Section>
            {:else}
                {#if !specials.length && !limited.length}<p class="note">{filter ? 'Nothing of this kind.' : 'No actions yet.'}</p>{/if}
            {/each}
        </div>

        {#if shaping.length}
            <aside class="forms">
                {#each shaping as feat (feat.id)}
                    {@const left = getFeatLeft($feats, feat)}
                    {@const pool = $feats.find(one => one.id === feat.uses?.pool)}
                    <section class="form-group" aria-label={feat.title}>
                        <h3 class="dnd-heading form-title">{feat.title}</h3>
                        <p class="form-note">Costs one {pool?.title ?? feat.title} use, {left} left. Pick one.</p>
                        {#each feat.uses?.options ?? [] as option (option.id)}
                            {@const form = formOf(option.form)}
                            {@const on = held.some(one => one.kind === 'form' && one.id === option.form)}
                            <Row
                                title={option.title}
                                sub={option.description ?? form?.description}
                                mark={on ? 'Held' : undefined}
                                tone="ember"
                                {on}
                                onclick={() => { if (!on && left > 0) postFeatureUse(feat.id, option.id, $rules.system) }}
                            />
                        {/each}
                    </section>
                {/each}
            </aside>
        {/if}
    </div>

    {#if limited.length}
        <div class="divider"><span>Limited use features</span></div>
        <ul class="uses">
            {#each limited as feat (feat.id)}
                <FeatureUses {feat} />
            {/each}
        </ul>
    {/if}

    {#if specials.length}
        <div class="divider"><span>Other actions</span></div>
        <ul class="special">
            {#each specials as action (action.name)}
                <ActionSpecial {action}/>
            {/each}
        </ul>
    {/if}
</div>

<style>
    .root {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        width: 100%;
        min-width: 0;
        padding: 0 var(--space-3);
    }

    .head {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .casting {
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .main {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(min(16rem, 100%), 30%);
        align-items: start;
        gap: var(--space-4);
    }

    .main:not(:has(.forms)) {
        grid-template-columns: minmax(0, 1fr);
    }

    .quick {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .groups {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .uses, .special {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(15rem, 100%), 1fr));
        gap: var(--space-3);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .uses {
        grid-template-columns: repeat(auto-fill, minmax(min(18rem, 100%), 1fr));
    }

    .forms {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .form-group {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .form-title {
        margin: 0;
        font-size: var(--text-lg);
    }

    .form-note {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .note {
        font-size: var(--text-sm);
        font-style: italic;
        color: var(--ink-dim);
    }

    .divider {
        padding: var(--space-1) var(--space-3);
        background:
            linear-gradient(180deg, color-mix(in srgb, var(--stone-light) 20%, transparent) 0%, color-mix(in srgb, var(--shadow-ink) 45%, transparent) 60%, color-mix(in srgb, var(--shadow-ink) 65%, transparent) 100%),
            var(--texture-noise),
            var(--stone);
        border-radius: var(--radius-sm);
        box-shadow: var(--bevel-up), inset 0 0 0 1px var(--metal-dim), inset 0 -1px 0 1px var(--keyline), 0 2px 4px var(--shade);
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--metal-bright);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    @container page (max-width: 760px) {
        .main {
            grid-template-columns: minmax(0, 1fr);
        }
    }
</style>
