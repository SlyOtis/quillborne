<script lang="ts">
  import {getContext} from "svelte";
  import { collapse } from "$lib/collapse";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getFeatLeft, getHeld, getRestOmens, postFeatureUse, postItemUse, postOmens} from "$lib/engine";
  import {getAttackActions, isConsumable} from "$lib/rules/sheet";
  import type {ActionType, CharacterInventoryItem} from "$lib/character.types";
  import ActionAttack, {getAttackTerms} from "./ActionAttack.svelte";
  import ActionSpecial from "./ActionSpecial.svelte";
  import FeatureUses, {getLimitedTerms} from "./FeatureUses.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import {getQueryTerms, putQueryTerm, query} from "$lib/navigation";
  import Row from "$components/ui/Row.svelte";
  import Section from "$components/ui/Section.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";

  let {compact = false}: {
    /** Draws every attack, use and item as one dense row that opens under itself, for the one page layout's panel. */
    compact?: boolean
  } = $props()

  const {actions, info, feats, inventory, proficients, spells} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const TYPES: {type: ActionType, title: string, filter: string}[] = [
    {type: 'Action', title: 'Actions', filter: 'action'},
    {type: 'Bonus', title: 'Bonus actions', filter: 'bonus'},
    {type: 'Reaction', title: 'Reactions', filter: 'reaction'},
    {type: 'Other', title: 'Other', filter: 'other'}
  ]
  let now = $state(Date.now())

  $effect(() => {
    const tick = setInterval(() => (now = Date.now()), 15000)
    return () => clearInterval(tick)
  })

  const held = $derived(getHeld($info, now))
  const chosen = $derived(getQueryTerms($query, 'actionTerm'))
  const carries = (terms: string[]) => chosen.every(term => terms.includes(term))
  const getItemTerms = (item: CharacterInventoryItem) => [item.rarity ?? '', item.properties?.use?.roll ?? ''].filter(Boolean)

  const putTerm = (term: string) => putQueryTerm('actionTerm', term)
  const attacks = $derived(getAttackActions($actions, $inventory, $proficients, $rules.resolved).filter(a => a.layout === 'Attack' && carries(getAttackTerms(a, $spells, $rules.system))))
  const groups = $derived(TYPES.map(one => ({...one, attacks: attacks.filter(a => a.type === one.type)})).filter(one => one.attacks.length))
  const specials = $derived($actions.filter(a => a.layout !== 'Attack'))
  const shaping = $derived($feats.filter(feat => feat.uses?.options?.length && feat.uses.options.every(one => one.form)))
  const limited = $derived($feats.filter(feat => feat.uses && !shaping.includes(feat) && carries(getLimitedTerms(feat, $rules.system))).sort((a, b) => (b.last_used_at ?? '').localeCompare(a.last_used_at ?? '')))
  const omens = $derived($rules.system ? getRestOmens($rules.system, 'long', $feats).concat(getRestOmens($rules.system, 'short', $feats)) : [])
  const usable = $derived($rules.system ? $inventory.filter(item => item.quantity > 0 && (item.properties?.use || isConsumable(item, $rules.system!)) && carries(getItemTerms(item))) : [])
  const combat = $derived($rules.system?.combat ?? [])
  let reading = $state<Record<string, boolean>>({})
  let unfolded = $state<Record<string, boolean>>({})
  const formOf = (id?: string) => id ? $rules.system?.forms?.find(one => id === one.id) : undefined
</script>

{#snippet uses()}
    <ul class={compact ? 'rows' : 'uses dnd-cards dnd-cards-wide'}>
        {#each limited as feat (feat.id)}
            <FeatureUses {feat} {compact} />
        {/each}
    </ul>
{/snippet}

{#snippet others()}
    <ul class="special dnd-cards dnd-cards-wide">
        {#each specials as action (action.name)}
            <ActionSpecial {action}/>
        {/each}
    </ul>
{/snippet}

{#snippet forms()}
    {#each shaping as feat (feat.id)}
        {@const left = getFeatLeft($feats, feat)}
        {@const pool = $feats.find(one => one.id === feat.uses?.pool)}
        <div class="form">
            <h3 class="form-head"><Glyph name="star" />{feat.title}</h3>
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
        </div>
    {/each}
{/snippet}

{#snippet itemUse(item: CharacterInventoryItem)}
    <IconBtn title={item.properties?.use?.roll ? `Use ${item.title} and roll ${item.properties.use.roll}` : `Use ${item.title}`} onclick={() => { if ($rules.system) void postItemUse(item, $rules.system) }}>
        <Glyph name={item.properties?.use?.roll ? 'dice' : 'bolt'} />
    </IconBtn>
{/snippet}

{#snippet items()}
    {#if compact}
    <ul class="rows">
        {#each usable as item (item.id)}
            {@const open = unfolded[item.id] === true}
            <li class="row" class:row-open={open}>
                <span class="row-line">
                    <button type="button" class="row-fold" aria-expanded={open} title={item.title} onclick={() => (unfolded = {...unfolded, [item.id]: !open})}>
                        <span class="row-name">{item.title}</span>
                        <span class="row-key">x{item.quantity}{item.properties?.use?.roll ? ` · ${item.properties.use.roll}` : ''}</span>
                    </button>
                    {@render itemUse(item)}
                </span>
                <div class="row-more" inert={!open} use:collapse={{ open }}>
                    {#if item.description}<p class="usable-text">{item.description}</p>{/if}
                    {#if getItemTerms(item).length}
                        <span class="terms">
                            {#each getItemTerms(item) as term (term)}<Chip outline on={chosen.includes(term)} onclick={() => putTerm(term)}>{term}</Chip>{/each}
                        </span>
                    {/if}
                </div>
            </li>
        {/each}
    </ul>
    {:else}
    <ul class="usable dnd-cards dnd-cards-wide">
        {#each usable as item (item.id)}
            <li class="usable-card dnd-frame dnd-frame-bracket">
                <span class="usable-head">
                    <span class="usable-name" title={item.title}>{item.title}</span>
                    <span class="usable-count">x{item.quantity}</span>
                    {@render itemUse(item)}
                </span>
                {#if item.description}<p class="usable-text">{item.description}</p>{/if}
                {#if getItemTerms(item).length}
                    <span class="terms">
                        {#each getItemTerms(item) as term (term)}<Chip outline on={chosen.includes(term)} onclick={() => putTerm(term)}>{term}</Chip>{/each}
                    </span>
                {/if}
            </li>
        {/each}
    </ul>
    {/if}
{/snippet}

{#snippet omen()}
    {#each omens as one (one.id)}
        {@const reading = held.find(entry => entry.kind === 'omen' && entry.id === one.id)}
        <div class="omen">
            <span class="omen-word" class:omen-good={reading?.tone === 'good'} class:omen-bad={reading?.tone === 'bad'}>{reading?.title ?? `${one.title}: not rolled`}</span>
            <IconBtn title="{one.title} rolls by itself after a {one.rest} rest. Roll it now if you forgot." onclick={() => { if ($rules.system) void postOmens($rules.system, one.rest) }}><Glyph name="dice" /></IconBtn>
        </div>
    {/each}
{/snippet}

{#snippet moves()}
    <div class="moves">
        {#each combat as move (move.id)}
            <Fold title={move.title} variant="row" open={reading[move.id] === true} ontoggle={() => (reading = {...reading, [move.id]: reading[move.id] !== true})}>
                <p class="move-text">{move.description}</p>
            </Fold>
        {/each}
    </div>
{/snippet}

<div class="root">
    {#if chosen.length}
        <div class="chosen" role="group" aria-label="Showing only">
            <span class="dnd-label">Showing</span>
            {#each chosen as term (term)}
                <Chip on>{term}{#snippet action()}<IconBtn title="Stop showing only {term}" onclick={() => putTerm(term)}><Glyph name="close" /></IconBtn>{/snippet}</Chip>
            {/each}
        </div>
    {/if}
    <div class="main">
        <div class="groups">
            {#each groups as group (group.type)}
                <Section title={group.title} fold>
                    <ActionAttack actions={group.attacks} {now} {compact} />
                </Section>
            {:else}
                {#if !specials.length && !limited.length}<p class="note">{chosen.length ? `Nothing here is ${chosen.join(' and ')}.` : 'No actions yet.'}</p>{/if}
            {/each}
        </div>

        {#if shaping.length}
            <aside class="forms dnd-frame">
                {@render forms()}
            </aside>
        {/if}
    </div>

    {#if limited.length}
        <Section title="Limited use features" fold>
            {@render omen()}
            {@render uses()}
        </Section>
    {/if}
    {#if specials.length}
        <Section title="Other actions" fold>
            {@render others()}
        </Section>
    {/if}
    {#if usable.length}
        <Section title="Usable items" fold>
            {@render items()}
        </Section>
    {/if}
    {#if combat.length}
        <Section title="Actions in combat" fold>
            {@render moves()}
        </Section>
    {/if}
</div>

<style>
    .root {
        container-type: inline-size;
        display: flex;
        flex-direction: column;
        gap: var(--space-5);
        width: 100%;
        min-width: 0;
    }

    .main {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 30%);
        align-items: start;
        gap: var(--space-5);
        min-width: 0;
    }

    .main:not(:has(.forms)) {
        grid-template-columns: minmax(0, 1fr);
    }

    .groups,
    .forms {
        display: flex;
        flex-direction: column;
        gap: var(--space-5);
        min-width: 0;
    }

    .forms {
        gap: var(--space-3);
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .uses, .special, .usable {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .form {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
    }

    .form-head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin: 0;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-lg);
        font-weight: 600;
        color: var(--ink);
    }

    .form-head > :global(svg) {
        color: var(--metal);
    }

    .form-note {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .note {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .usable-card {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .usable-head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 2.25rem;
    }

    .usable-name {
        flex: 1 1 auto;
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-md);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink);
    }

    .usable-count {
        flex: none;
        font-family: var(--font-figures);
        font-size: var(--text-sm);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--metal);
    }

    .terms {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
    }

    .chosen {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
    }

    .usable-text {
        margin: 0;
        font-size: var(--text-sm);
        line-height: 1.6;
        color: var(--ink-dim);
        overflow-wrap: anywhere;
    }

    .omen {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        min-width: 0;
    }

    .omen-word {
        min-width: 0;
        font-size: var(--text-sm);
        font-weight: 600;
        color: var(--ink-dim);
    }

    .omen-good {
        color: var(--state-good);
    }

    .omen-bad {
        color: var(--state-bad);
    }

    .moves {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(16rem, 100%), 1fr));
        gap: 0 var(--space-4);
        min-width: 0;
    }

    .move-text {
        margin: 0;
        padding-block: var(--space-1) var(--space-2);
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.6;
        color: var(--ink-dim);
    }

    @container (max-width: 48rem) {
        .main {
            grid-template-columns: minmax(0, 1fr);
        }
    }

    .rows {
        display: flex;
        flex-direction: column;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .row {
        display: flex;
        flex-direction: column;
        min-width: 0;
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .row:last-child {
        background-image: none;
    }

    .row-line {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 1.75em;
        padding: var(--space-1);
    }

    .row-fold {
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

    .row-name {
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-sm);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink);
    }

    .row-fold:hover .row-name,
    .row-open .row-name {
        color: var(--metal-bright);
    }

    .row-fold:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
    }

    .row-key {
        flex: none;
        font-size: var(--text-xs);
        white-space: nowrap;
        color: var(--ink-dim);
    }

    .row-more {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
        padding-inline: var(--space-1);
    }

    .row-open .row-more {
        padding-block-end: var(--space-2);
    }
</style>
