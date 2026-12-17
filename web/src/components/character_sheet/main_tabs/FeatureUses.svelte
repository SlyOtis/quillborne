<script lang="ts" module>
  import type {Feat as Feature} from "$lib/character.types";
  import type {RuleSystem} from "$lib/rules/spec.types";
  import type {GlyphName} from "$components/ui/Glyph.svelte";
  import {ACTION_TYPES} from "./ActionAttack.svelte";

  /** The short-hand terms a feature is told by on its card: its action type, then when it recovers. */
  export function getLimitedTerms(feat: Feature, system: RuleSystem | null | undefined): string[] {
    return [feat.action ? ACTION_TYPES[feat.action] : '', feat.uses ? system?.recharges?.find(one => one.id === feat.uses?.recharge)?.title ?? feat.uses.recharge : ''].filter(Boolean)
  }

  const ACTION_GLYPHS: Record<string, GlyphName> = {Action: 'bolt', Bonus: 'sparkles', Reaction: 'eye', Other: 'star'}
</script>

<script lang="ts">
  import { collapse } from "$lib/collapse";
  import { clock, getWhenTitle } from "$lib/dates";
  import type {Feat, FeatOption} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {counted, getFeatLeft, getStatisticLines, getUseLine, postFeatureUse, putFeatureBook, putFeatureSpent} from "$lib/engine";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import Marked from "$components/Marked.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Field from "$components/ui/Field.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import {getQueryTerms, putQueryTerm, query} from "$lib/navigation";
  import Glyph from "$components/ui/Glyph.svelte";
  import Pool from "$components/ui/Pool.svelte";

  let {feat, view = 'card', termKey = 'actionTerm', compact = false}: {
    /** The feature the card draws, and spends when it has uses. */
    feat: Feat
    /** The design it is drawn in: the whole card, or only the uses and their buttons, for a row that draws the rest itself. */
    view?: 'card' | 'uses'
    /** The address key its chips add a filter to: `actionTerm` on the Actions tab, `featureTerm` on the Features tab. */
    termKey?: string
    /** Draws the card as one dense row whose chips, text and use stats open under it, for the one page layout's panel. */
    compact?: boolean
  } = $props()

  const {feats} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const uses = $derived(feat.uses && feat.uses.max > 0 ? feat.uses : null)
  const terms = $derived(getLimitedTerms(feat, $rules.system))
  const chosen = $derived(getQueryTerms($query, termKey))
  const shared = $derived((uses?.options ?? []).filter(one => one.max === undefined))
  const own = $derived((uses?.options ?? []).filter(one => one.max !== undefined))
  const left = $derived(getFeatLeft($feats, feat))
  const source = $derived(`${feat.source.charAt(0).toUpperCase()}${feat.source.slice(1)}${feat.book ? ` · ${feat.book}` : ''}`)
  let statted = $state(false)
  let unfolded = $state(false)
  let booking = $state(false)
  let draftBook = $state('')

  const putTerm = (term: string) => putQueryTerm(termKey, term)

  function openBook() {
    draftBook = feat.book ?? ''
    booking = true
  }

  function putBook() {
    putFeatureBook(feat.id, draftBook.trim())
    booking = false
  }

  function pick(value: string) {
    if (value === 'book') openBook()
    else postFeatureUse(feat.id, value || undefined, $rules.system)
  }
</script>

{#snippet use(option?: FeatOption)}
    {@const free = option?.max !== undefined ? getFeatLeft($feats, feat, option) : left}
    <FrameBtn filled disabled={free === 0} title={option ? `Use ${feat.title}: ${option.title}` : `Use ${feat.title} and spend one`} onclick={() => postFeatureUse(feat.id, option?.id, $rules.system)}>
        <Glyph name="bolt" />
    </FrameBtn>
{/snippet}

{#snippet menu()}
    <Menu label="More" glyph="morevert" title="Act on {feat.title}" groups={[{title: feat.title, items: [...shared.slice(1).map(one => ({value: one.id, label: `Use: ${one.title}`})), {value: 'book', label: 'Set the book'}]}]} onpick={pick} />
{/snippet}

{#snippet chips()}
    {#if terms.length || (uses && !own.length)}
        <span class="dnd-uses-chips">
            {#each terms as term, at (term)}<Chip outline tone={at === 0 && feat.action ? 'metal' : undefined} on={chosen.includes(term)} onclick={() => putTerm(term)}>{term}</Chip>{/each}
            {#if uses && !own.length}<Pool title={feat.title} max={uses.max} current={left} view="dots" onput={current => putFeatureSpent(feat.id, uses.max - current)} />{/if}
        </span>
    {/if}
    {#each own as option (option.id)}
        <div class="dnd-uses-row">
            <Pool title={option.title} max={option.max ?? 0} current={getFeatLeft($feats, feat, option)} view="dots" onput={current => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
            {@render use(option)}
        </div>
    {/each}
{/snippet}

{#snippet tail()}
    {#if feat.description}
        <div class="dnd-uses-text"><Marked content={feat.description} /></div>
    {/if}
    <span class="dnd-uses-source">Source: {source}</span>
    <button type="button" class="dnd-uses-stamp dnd-when" aria-expanded={statted} title={feat.last_used_at ? getWhenTitle(feat.last_used_at, $clock) : undefined} onclick={() => (statted = !statted)}>{getUseLine(feat, $clock)}</button>
    <div inert={!statted} use:collapse={{ open: statted }}>
        <dl class="dnd-facts">{#each getStatisticLines(feat, $clock) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}</dl>
    </div>
{/snippet}

{#if view === 'uses'}
    <div class="dnd-uses-only" use:counted={{part: 'feats', id: feat.id}}>
        {#if uses}
            {#each own.length ? own : [undefined] as option (option?.id ?? '')}
                <div class="dnd-uses-row">
                    {#if option}
                        <Pool title={option.title} max={option.max ?? 0} current={getFeatLeft($feats, feat, option)} view="pips" onput={current => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
                    {:else}
                        <Pool title={feat.title} max={uses.max} current={left} view="pips" onput={current => putFeatureSpent(feat.id, uses.max - current)} />
                    {/if}
                    {@render use(option ?? shared[0])}
                </div>
            {/each}
        {/if}
    </div>
{:else if compact}
<li class="dnd-uses-item" class:dnd-uses-item-open={unfolded} use:counted={{part: 'feats', id: feat.id}}>
    <span class="dnd-uses-line">
        <span class="dnd-uses-glyph"><Glyph name={ACTION_GLYPHS[feat.action ?? ''] ?? 'star'} /></span>
        <button type="button" class="dnd-uses-fold" aria-expanded={unfolded} title={feat.title} onclick={() => (unfolded = !unfolded)}>
            <span class="dnd-uses-name">{feat.title}</span>
            <span class="dnd-uses-key">{uses ? `${left} of ${uses.max} left` : terms[0] ?? ''}</span>
        </button>
        <span class="dnd-uses-acts">
            {@render menu()}
            {#if uses && !own.length}{@render use(shared[0])}{/if}
        </span>
    </span>
    <div class="dnd-uses-more" inert={!unfolded} use:collapse={{ open: unfolded }}>
        {@render chips()}
        {@render tail()}
    </div>
</li>
{:else}
<li class="dnd-uses dnd-frame" use:counted={{part: 'feats', id: feat.id}}>
    <span class="dnd-uses-head">
        <span class="dnd-uses-glyph"><Glyph name={ACTION_GLYPHS[feat.action ?? ''] ?? 'star'} /></span>
        <span class="dnd-uses-title" title={feat.title}>{feat.title}</span>
        <span class="dnd-uses-acts">
            {@render menu()}
            {#if uses && !own.length}{@render use(shared[0])}{/if}
        </span>
    </span>
    {@render chips()}
    {@render tail()}
</li>
{/if}

{#if view !== 'uses'}
<BaseDialog isOpen={booking} onClose={() => (booking = false)} title="Book of {feat.title}" description="The book the feature is printed in, written after its source." width="min(26rem, 94vw)">
    <Field label="Book" id="feature-book-{feat.id}">
        <input id="feature-book-{feat.id}" type="text" bind:value={draftBook} placeholder="The book it is printed in" />
    </Field>
    {#snippet actions()}
        <Button variant="plain" size="sm" onclick={() => (booking = false)}>Cancel</Button>
        <Button variant="primary" size="sm" onclick={putBook}>Save</Button>
    {/snippet}
</BaseDialog>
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

    .dnd-uses-chips {
        align-items: center;
    }

    .dnd-uses-glyph {
        display: flex;
        flex: none;
        color: var(--metal);
    }

    .dnd-uses-source {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-uses-chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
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

    .dnd-uses-item {
        display: flex;
        flex-direction: column;
        min-width: 0;
        list-style: none;
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .dnd-uses-item:last-child {
        background-image: none;
    }

    .dnd-uses-line {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-block-size: 1.75em;
        padding: var(--space-1);
    }

    .dnd-uses-line .dnd-uses-acts {
        block-size: var(--size-icon);
    }

    .dnd-uses-fold {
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

    .dnd-uses-name {
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-sm);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink);
    }

    .dnd-uses-fold:hover .dnd-uses-name,
    .dnd-uses-item-open .dnd-uses-name {
        color: var(--metal-bright);
    }

    .dnd-uses-fold:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
    }

    .dnd-uses-key {
        flex: none;
        font-size: var(--text-xs);
        white-space: nowrap;
        color: var(--ink-dim);
    }

    .dnd-uses-more {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
        padding-inline: var(--space-1);
    }

    .dnd-uses-item-open .dnd-uses-more {
        padding-block-end: var(--space-2);
    }
</style>
