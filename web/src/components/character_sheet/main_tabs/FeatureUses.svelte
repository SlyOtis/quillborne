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
  import {counted, getFeatLeft, getStatisticLines, getUseLine, getUseTitle, postFeatureUse, postOmens, putFeatureBook, putFeatureSpent} from "$lib/engine";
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
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Fold from "$components/ui/Fold.svelte";

  let {feat, view = 'card', termKey = 'actionTerm', open, ontoggle}: {
    /** The feature the card draws, and spends when it has uses. */
    feat: Feat
    /** The design it is drawn in: the whole card; one row whose chips, text and use stats open under it, for the one page layout's panel; or only the uses and their buttons, for a row that draws the rest itself. */
    view?: 'card' | 'row' | 'uses'
    /** The address key its chips add a filter to: `actionTerm` on the Actions tab, `featureTerm` on the Features tab. */
    termKey?: string
    /** Whether the card or row is open, when the tab holds it; a card given `ontoggle` folds under its head. */
    open?: boolean
    /** Runs when the head is pressed to open or fold it; given, the tab holds whether it is open. */
    ontoggle?: () => void
  } = $props()

  const {feats, info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const uses = $derived(feat.uses && feat.uses.max > 0 ? feat.uses : null)
  const terms = $derived(getLimitedTerms(feat, $rules.system))
  const chosen = $derived(getQueryTerms($query, termKey))
  const shared = $derived((uses?.options ?? []).filter(one => one.max === undefined))
  const own = $derived((uses?.options ?? []).filter(one => one.max !== undefined))
  const left = $derived(getFeatLeft($feats, feat))
  const omen = $derived($rules.system?.omens?.find(one => one.feat === feat.id))
  const spent = $derived(uses ? (feat.uses?.pool ? 0 : uses.spent) + own.reduce((all, one) => all + (one.spent ?? 0), 0) : 0)
  const source = $derived(`${feat.source.charAt(0).toUpperCase()}${feat.source.slice(1)}${feat.book ? ` · ${feat.book}` : ''}`)
  const sourceTitle = $derived(`From the ${feat.source === 'class' || feat.source === 'subclass' ? `${$info.class?.name || 'class'} ${feat.source}` : feat.source}${feat.level ? `, gained at level ${feat.level}` : ''}${feat.book ? `, printed in ${feat.book}` : ''}`)
  let statted = $state(false)
  let unfolded = $state(false)
  const shown = $derived(ontoggle ? Boolean(open) : unfolded)
  const toggle = () => (ontoggle ? ontoggle() : (unfolded = !unfolded))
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

{#snippet cardActs()}
    <Menu label="More" glyph="morevert" title="Act on {feat.title}" groups={[{title: feat.title, items: [{value: 'book', label: 'Set the book'}]}]} onpick={pick} />
    {#each shared.slice(1) as option (option.id)}
        <IconBtn disabled={left === 0} title="Use {feat.title}: {option.title}" onclick={() => postFeatureUse(feat.id, option.id, $rules.system)}><Glyph name="bolt" /></IconBtn>
    {/each}
    {#if omen}
        <IconBtn title="Roll {omen.title} now. It rolls by itself after a {omen.rest} rest" onclick={() => { if ($rules.system && omen) void postOmens($rules.system, omen.rest) }}><Glyph name="dice" /></IconBtn>
    {/if}
    {#if spent > 0}
        <IconBtn title="Regain every use of {feat.title}" onclick={() => { putFeatureSpent(feat.id, 0); for (const one of own) putFeatureSpent(feat.id, 0, one.id) }}><Glyph name="revert" /></IconBtn>
    {/if}
    {#if uses && !own.length}{@render use(shared[0])}{/if}
{/snippet}

{#snippet termChips()}
    {#each terms as term, at (term)}<Chip outline tone={at === 0 && feat.action ? 'metal' : undefined} on={chosen.includes(term)} onclick={() => putTerm(term)}>{term}</Chip>{/each}
{/snippet}

{#snippet ownDots()}
    {#if uses && !own.length}<Pool title={feat.title} max={uses.max} current={left} view="dots" bare onput={current => putFeatureSpent(feat.id, uses.max - current)} />{/if}
{/snippet}

{#snippet termLine()}
    <span class="dnd-uses-chips">{@render termChips()}</span>
{/snippet}

{#snippet chips()}
    {#if terms.length || (uses && !own.length)}
        <span class="dnd-uses-chips">
            {@render termChips()}
            {@render ownDots()}
        </span>
    {/if}
    {@render optionRows()}
{/snippet}

{#snippet optionRows()}
    {#each own as option (option.id)}
        <div class="dnd-uses-row">
            <Pool title={option.title} max={option.max ?? 0} current={getFeatLeft($feats, feat, option)} view="dots" onput={current => putFeatureSpent(feat.id, (option.max ?? 0) - current, option.id)} />
            {@render use(option)}
        </div>
    {/each}
{/snippet}

{#snippet tail(dotted = false)}
    {#if feat.description}
        <div class="dnd-uses-text"><Marked content={feat.description} /></div>
    {/if}
    <span class="dnd-uses-source" title={sourceTitle}>Source: {source}</span>
    {#if dotted && uses && !own.length}<span class="dnd-uses-chips">{@render ownDots()}</span>{/if}
    <button type="button" class="dnd-uses-stamp dnd-when" aria-expanded={statted} title={getUseTitle(feat)} onclick={() => (statted = !statted)}>{getUseLine(feat, $clock)}</button>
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
{:else if view === 'row'}
<li use:counted={{part: 'feats', id: feat.id}}>
    {@render folded('row')}
</li>
{:else if ontoggle}
<li class="dnd-uses dnd-frame" use:counted={{part: 'feats', id: feat.id}}>
    {@render folded('band')}
</li>
{:else}
<li class="dnd-uses dnd-frame" use:counted={{part: 'feats', id: feat.id}}>
    <span class="dnd-uses-head">
        <span class="dnd-uses-glyph"><Glyph name={ACTION_GLYPHS[feat.action ?? ''] ?? 'star'} /></span>
        <span class="dnd-uses-title" title={feat.title}>{feat.title}</span>
        <span class="dnd-uses-acts">
            {@render cardActs()}
        </span>
    </span>
    {@render chips()}
    {@render tail()}
</li>
{/if}

{#snippet folded(variant: 'row' | 'band')}
    <Fold
        {variant}
        glyph={ACTION_GLYPHS[feat.action ?? ''] ?? 'star'}
        title={feat.title}
        count={uses ? `${left} of ${uses.max} left` : variant === 'row' ? terms[0] ?? '' : undefined}
        open={shown}
        ontoggle={toggle}
        menu={[{title: feat.title, items: [...shared.slice(1).map(one => ({value: one.id, label: `Use: ${one.title}`})), {value: 'book', label: 'Set the book'}]}]}
        onact={pick}
        meta={variant === 'band' && terms.length ? termLine : undefined}
    >
        {#snippet acts()}
            {#if uses && !own.length}
                <IconBtn disabled={left === 0} title={shared[0] ? `Use ${feat.title}: ${shared[0].title}` : `Use ${feat.title} and spend one`} onclick={() => postFeatureUse(feat.id, shared[0]?.id, $rules.system)}><Glyph name="bolt" /></IconBtn>
            {/if}
        {/snippet}
        {#if variant === 'band'}
            {@render optionRows()}
        {:else}
            {@render chips()}
        {/if}
        {@render tail(variant === 'band')}
    </Fold>
{/snippet}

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
        justify-self: end;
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
