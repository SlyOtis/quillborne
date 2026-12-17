<script lang="ts" module>
  import type {Feat as Feature} from "$lib/character.types";
  import type {RuleSystem} from "$lib/rules/spec.types";
  import {ACTION_TYPES} from "./ActionAttack.svelte";

  /** The short-hand terms a limited use is told by at its card's foot: its action type, then when it recovers. */
  export function getLimitedTerms(feat: Feature, system: RuleSystem | null | undefined): string[] {
    return [feat.action ? ACTION_TYPES[feat.action] : '', system?.recharges?.find(one => one.id === feat.uses?.recharge)?.title ?? feat.uses?.recharge ?? ''].filter(Boolean)
  }
</script>

<script lang="ts">
  import { collapse } from "$lib/collapse";
  import { clock, getWhenTitle } from "$lib/dates";
  import type {Feat, FeatOption} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {counted, getFeatLeft, getStatisticLines, getUseLine, postFeatureUse, putFeatureSpent} from "$lib/engine";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Marked from "$components/Marked.svelte";
  import Term from "$components/ui/Term.svelte";
  import {getQueryTerms, putQueryTerm, query} from "$lib/navigation";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Pool from "$components/ui/Pool.svelte";

  let {feat, view = 'card'}: {
    /** The feature whose uses the card spends. */
    feat: Feat
    /** The design it is drawn in: a card with the uses, the text and the last use, or only the uses and their buttons, for a card that draws the rest itself. */
    view?: 'card' | 'uses'
  } = $props()

  const {feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const uses = $derived(feat.uses!)
  const terms = $derived(getLimitedTerms(feat, $rules.system))
  const chosen = $derived(getQueryTerms($query, 'actionTerm'))
  const shared = $derived((uses.options ?? []).filter(one => one.max === undefined))
  const own = $derived((uses.options ?? []).filter(one => one.max !== undefined))
  const left = $derived(getFeatLeft($feats, feat))
  let statted = $state(false)

  const putTerm = (term: string) => putQueryTerm('actionTerm', term)
</script>

{#snippet use(option?: FeatOption)}
    {@const free = option?.max !== undefined ? getFeatLeft($feats, feat, option) : left}
    <IconBtn disabled={free === 0} title={option ? `Use ${feat.title}: ${option.title}` : 'Use it and spend one'} onclick={() => postFeatureUse(feat.id, option?.id, $rules.system)}>
        <Glyph name="bolt" />
    </IconBtn>
{/snippet}

{#snippet spend()}
    {#if own.length}
        {#each own as option (option.id)}
            {@const optionLeft = getFeatLeft($feats, feat, option)}
            <div class="dnd-uses-row">
                <Pool title={option.title} max={option.max ?? 0} current={optionLeft} view="pips" onput={current => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
                {@render use(option)}
            </div>
        {/each}
    {:else}
        <div class="dnd-uses-row">
            <Pool title={view === 'card' ? 'Uses' : feat.title} max={uses.max} current={left} view="pips" onput={current => putFeatureSpent(feat.id, uses.max - current)} />
            {#if view === 'uses'}
                <span class="dnd-uses-acts">
                    {#each shared.length ? shared : [undefined] as option (option?.id ?? '')}
                        {@render use(option)}
                    {/each}
                </span>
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
    <span class="dnd-uses-head">
        <span class="dnd-uses-title" title={feat.title}>{feat.title}</span>
        {#if !own.length}
            <span class="dnd-uses-acts">
                {#each shared.length ? shared : [undefined] as option (option?.id ?? '')}
                    {@render use(option)}
                {/each}
            </span>
        {/if}
    </span>
    {@render spend()}
    {#if feat.description}
        <div class="dnd-uses-text"><Marked content={feat.description} /></div>
    {/if}
    {#if terms.length}
        <span class="dnd-uses-terms">
            {#each terms as term, at (term)}{#if at > 0}<span aria-hidden="true"> · </span>{/if}<Term label={term} tone={at === 0 && feat.action ? 'metal' : 'ink'} on={chosen.includes(term)} onclick={() => putTerm(term)} />{/each}
        </span>
    {/if}
    <button type="button" class="dnd-uses-stamp dnd-when" aria-expanded={statted} title={getWhenTitle(feat.last_used_at ?? '', $clock)} onclick={() => (statted = !statted)}>{getUseLine(feat, $clock)}</button>
    <div inert={!statted} use:collapse={{ open: statted }}>
        <dl class="dnd-facts">{#each getStatisticLines(feat, $clock) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}</dl>
    </div>
</li>
{/if}

<style>
    .dnd-uses {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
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
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 2.25rem;
    }

    .dnd-uses-title {
        flex: 1 1 auto;
        min-width: 0;
        overflow: hidden;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-md);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-overflow: ellipsis;
        text-transform: uppercase;
        white-space: nowrap;
        color: var(--ink);
    }

    .dnd-uses-terms {
        min-width: 0;
        font-size: var(--text-xs);
        line-height: 1.6;
        color: var(--ink-faint);
    }

    .dnd-uses-row {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        min-width: 0;
    }

    .dnd-uses-acts {
        display: flex;
        flex: none;
        align-items: center;
        block-size: 2.25rem;
    }

    .dnd-uses-stamp {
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

    .dnd-uses-stamp:hover {
        color: var(--ink);
    }

    .dnd-uses-text {
        min-width: 0;
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.6;
        color: var(--ink-dim);
        overflow-wrap: anywhere;
    }
</style>
