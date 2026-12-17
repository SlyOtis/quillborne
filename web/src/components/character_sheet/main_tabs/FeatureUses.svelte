<script lang="ts">
  import { clock, getWhenTitle } from "$lib/dates";
  import type {Feat} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {counted, getFeatLeft, getUseLine, postFeatureUse, putFeatureSpent} from "$lib/engine";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Marked from "$components/Marked.svelte";
  import Button from "$components/ui/Button.svelte";
  import Pool from "$components/ui/Pool.svelte";

  let {feat, view = 'card'}: {
    /** The feature whose uses the card spends. */
    feat: Feat
    /** The design it is drawn in: a card with the uses, the text and the last use, or only the uses and their buttons, for a card that draws the rest itself. */
    view?: 'card' | 'uses'
  } = $props()

  const {feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const TYPES = {Action: 'Action', Bonus: 'Bonus action', Reaction: 'Reaction', Other: 'Other'} as const

  const uses = $derived(feat.uses!)
  const recharge = $derived($rules.system?.recharges?.find(one => one.id === uses.recharge)?.title ?? uses.recharge)
  const note = $derived([feat.action ? TYPES[feat.action] : '', recharge].filter(Boolean).join(' · '))
  const shared = $derived((uses.options ?? []).filter(one => one.max === undefined))
  const own = $derived((uses.options ?? []).filter(one => one.max !== undefined))
  const left = $derived(getFeatLeft($feats, feat))
</script>

{#snippet spend()}
    {#if own.length}
        {#if view === 'card'}
            <span class="dnd-uses-head">
                <span class="dnd-label">{feat.title}</span>
                <span class="dnd-uses-note">{note}</span>
            </span>
        {/if}
        {#each own as option (option.id)}
            {@const optionLeft = getFeatLeft($feats, feat, option)}
            <div class="dnd-uses-row">
                <Pool title={option.title} max={option.max ?? 0} current={optionLeft} view="pips" onput={current => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
                <Button variant="secondary" size="sm" disabled={optionLeft === 0} title="Use {option.title}" onclick={() => postFeatureUse(feat.id, option.id, $rules.system)}>Use</Button>
            </div>
        {/each}
    {:else}
        <Pool title={view === 'card' ? feat.title : 'Uses'} note={view === 'card' ? note : undefined} max={uses.max} current={left} view="pips" onput={current => putFeatureSpent(feat.id, uses.max - current)} />
        <div class="dnd-uses-acts">
            {#if shared.length}
                {#each shared as option (option.id)}
                    <Button variant="secondary" size="sm" disabled={left === 0} title="Use {feat.title}: {option.title}" onclick={() => postFeatureUse(feat.id, option.id, $rules.system)}>{option.title}</Button>
                {/each}
            {:else}
                <Button variant="secondary" size="sm" disabled={left === 0} title="Use {feat.title}" onclick={() => postFeatureUse(feat.id, undefined, $rules.system)}>Use</Button>
            {/if}
        </div>
    {/if}
{/snippet}

{#if view === 'uses'}
    <div class="dnd-uses-only" use:counted={{part: 'feats', id: feat.id}}>
        {@render spend()}
    </div>
{:else}
<li class="dnd-uses dnd-frame dnd-frame-bracket" use:counted={{part: 'feats', id: feat.id}}>
    {@render spend()}
    {#if feat.description}
        <div class="dnd-uses-text"><Marked content={feat.description} /></div>
    {/if}
    <span class="dnd-uses-stamp dnd-when" title={getWhenTitle(feat.last_used_at ?? '', $clock)}>{getUseLine(feat, $clock)}</span>
</li>
{/if}

<style>
    .dnd-uses {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-4);
        list-style: none;
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .dnd-uses-only {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
    }

    .dnd-uses-head {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .dnd-uses-note {
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-uses-row {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .dnd-uses-acts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .dnd-uses-stamp {
        font-size: var(--text-xs);
        color: var(--ink-faint);
        text-align: end;
    }

    .dnd-uses-text {
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.6;
        color: var(--ink-dim);
    }
</style>
