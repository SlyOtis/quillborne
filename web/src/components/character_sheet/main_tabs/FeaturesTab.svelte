<script lang="ts">
  import { clock, getWhenTitle } from "$lib/dates";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {Feat} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {getSkillId} from "$lib/rules/sheet";
  import {getQueryTerms, putQuery, putQueryTerm, query} from "$lib/navigation";
  import Marked from "$components/Marked.svelte";
  import Special from "../Special.svelte";
  import FeatureUses from "./FeatureUses.svelte";
  import {getFeatLeft, getStatisticLines, postFeatureUse, putFeatureBook} from "$lib/engine";
  import Chip from "$components/ui/Chip.svelte";
  import Term from "$components/ui/Term.svelte";
  import Dropdown, {type DropdownOption} from "$components/ui/Dropdown.svelte";
  import Field from "$components/ui/Field.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import Section from "$components/ui/Section.svelte";
  import Table, {type TableColumn, type TableRow} from "$components/ui/Table.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";

  const TYPES = {Action: 'Action', Bonus: 'Bonus action', Reaction: 'Reaction', Other: 'Other'} as const
  const PASSIVE = 'passive'
  const LIMITED = 'limited'
  const RECOVERS = [
    {id: 'short', title: 'Short rest'},
    {id: 'long', title: 'Long rest'},
    {id: 'none', title: 'No recharge'}
  ] as const
  const GROUPINGS: DropdownOption[] = [
    {value: '', label: 'Source'},
    {value: 'action', label: 'Action type'},
    {value: 'recovery', label: 'Recovery'}
  ]
  const ORDERS: DropdownOption[] = [
    {value: '', label: 'Default'},
    {value: 'name', label: 'A to Z'},
    {value: 'used', label: 'Recently used'}
  ]
  const COLUMNS: TableColumn[] = [
    {key: 'title', label: 'Name', width: 'minmax(10em, 3fr)', sortable: true},
    {key: 'kind', label: 'Kind', width: 'minmax(6em, 1.2fr)', sortable: true},
    {key: 'uses', label: 'Uses', width: 'minmax(5em, 1fr)', sortable: true},
    {key: 'level', label: 'Level', width: 'minmax(3em, 0.6fr)', sortable: true},
    {key: 'source', label: 'Source', width: 'minmax(6em, 1fr)', sortable: true},
    {key: 'actions', label: ''}
  ]

  const filter = $derived(($query.get('featureKind') ?? '').split(',').filter(Boolean))
  const asked = $derived($query.get('featureSearch') ?? '')
  const grouping = $derived($query.get('featureGroup') ?? '')
  const order = $derived($query.get('featureSort') ?? '')
  const recovers = $derived(($query.get('featureRecovers') ?? '').split(',').filter(Boolean))

  function putPicks(key: string, next: string[]) {
    putQuery({[key]: next.includes('') || next.length === 0 ? null : next.join(',')})
  }

  const isKind = (feat: Feat, id: string) => id === PASSIVE ? !feat.action : id === LIMITED ? Boolean(feat.uses) : feat.action === id
  const table = $derived($query.get('layout') === 'table')
  const chosen = $derived(getQueryTerms($query, 'featureTerm'))
  let shut = $state<Record<string, boolean>>({})
  let closed = $state<Record<string, boolean>>({})
  let booking = $state('')

  const {feats, special, senses} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const getTitled = (text: string) => text.charAt(0).toUpperCase() + text.slice(1)
  const getRecharge = (id: string) => $rules.system?.recharges?.find((one) => one.id === id)?.title ?? id
  const getRecovery = (feat: Feat) => {
    const rests = feat.uses ? $rules.system?.recharges?.find((one) => one.id === feat.uses?.recharge)?.rests ?? [] : []
    return rests.includes('short') ? 'short' : rests.includes('long') ? 'long' : 'none'
  }
  const getKind = (feat: Feat) => feat.action ? TYPES[feat.action] : 'Passive'
  const getUsed = (feat: Feat) => feat.last_used_at ? Date.parse(feat.last_used_at) : 0
  const getTerms = (feat: Feat) => [getKind(feat), feat.uses ? getRecharge(feat.uses.recharge) : '', feat.level ? `Level ${feat.level}` : ''].filter(Boolean)

  const putTerm = (term: string) => putQueryTerm('featureTerm', term)

  const orderFeats = $derived([...$feats].sort((a, b) => {
    if (order === 'name') return a.title.localeCompare(b.title)
    if (order === 'used') return getUsed(b) - getUsed(a) || a.level - b.level
    return a.level - b.level
  }))

  const ranged = $derived(($rules.resolved?.senses ?? [])
    .filter((sense) => sense.unit && sense.value > 0)
    .map((sense) => ({...sense, condition: $senses.find((one) => getSkillId(one.title) === sense.id)?.condition})))

  const kinds = $derived([
    ...Object.entries(TYPES).filter(([type]) => $feats.some((feat) => feat.action === type)).map(([id, title]) => ({id, title})),
    ...($feats.some((feat) => !feat.action) ? [{id: PASSIVE, title: 'Passive'}] : []),
    ...($feats.some((feat) => feat.uses) ? [{id: LIMITED, title: 'Limited use'}] : [])
  ])

  const shown = $derived(orderFeats.filter((feat) => {
    if (filter.length && !filter.some((id) => isKind(feat, id))) return false
    if (recovers.length && !recovers.includes(getRecovery(feat))) return false
    if (!chosen.every((term) => getTerms(feat).includes(term))) return false
    const wanted = asked.trim().toLowerCase()
    return !wanted || [feat.title, feat.description, feat.source, feat.book].some((text) => text?.toLowerCase().includes(wanted))
  }))

  const getGroup = (feat: Feat) => {
    if (grouping === 'action') return getKind(feat)
    if (grouping === 'recovery') return RECOVERS.find((one) => one.id === getRecovery(feat))?.title ?? 'No recharge'
    return getTitled(feat.source)
  }

  const groups = $derived([...new Set(shown.map(getGroup))].map((title) => ({
    title,
    feats: shown.filter((feat) => getGroup(feat) === title)
  })))

  const recovery = $derived(RECOVERS.map((one) => ({
    ...one,
    feats: $feats.filter((feat) => feat.uses && feat.uses.max > 0 && !feat.uses.pool && getRecovery(feat) === one.id),
    pools: ($rules.resolved?.pools ?? []).filter((pool) => pool.max > 0 && (pool.regainedAt === one.id || (one.id === 'none' && pool.regainedAt === 'never')))
  })).filter((one) => one.feats.length || one.pools.length))

  const held = $derived(new Map(shown.map((feat) => [feat.id, feat])))
  const rows = $derived<TableRow[]>(shown.map((feat) => ({
    id: feat.id,
    title: feat.title,
    kind: getKind(feat),
    uses: feat.uses && feat.uses.max > 0 ? `${getFeatLeft($feats, feat)}/${feat.uses.max}` : '',
    level: feat.level,
    source: getTitled(feat.source)
  })))
  const unfolded = $derived($feats.every((feat) => table ? shut[feat.id] === false : shut[feat.id] !== true))
  const opened = $derived(new Set(shown.filter((feat) => shut[feat.id] === false).map((feat) => feat.id)))

  function putShut(next: boolean) {
    shut = Object.fromEntries($feats.map((feat) => [feat.id, next]))
  }

  function putOpened(id: string) {
    shut = {...shut, [id]: shut[id] !== false ? false : true}
  }

  function putBook(feat: Feat, event: Event) {
    putFeatureBook(feat.id, (event.target as HTMLInputElement).value)
    booking = ''
  }

  function keyBook(event: KeyboardEvent) {
    if (event.key === 'Enter') (event.target as HTMLInputElement).blur()
    if (event.key === 'Escape') booking = ''
  }

  function focusBook(node: HTMLInputElement) {
    node.focus()
  }
</script>

{#snippet cell(key: string, row: TableRow)}
  {@const feat = held.get(row.id)}
  {#if feat}
    {#if key === 'title'}
      <span class="dnd-features-named">
        <span class="dnd-features-title">{feat.title}</span>
        {#if feat.uses}<span class="dnd-features-under">{getRecharge(feat.uses.recharge)}</span>{/if}
      </span>
    {:else}
      {row[key]}
    {/if}
  {/if}
{/snippet}

{#snippet acts(row: TableRow)}
  {@const feat = held.get(row.id)}
  {#if feat}
    {@const open = opened.has(row.id)}
    <IconBtn
      title={open ? `Close ${feat.title}` : `Open ${feat.title}`}
      active={open}
      expanded={open}
      onclick={(event) => {
        event.stopPropagation()
        putOpened(row.id)
      }}
    >
      <Glyph name={open ? 'minus' : 'add'} />
    </IconBtn>
  {/if}
{/snippet}

{#snippet body(feat: Feat)}
  <div class="dnd-features-text">
    <Marked content={feat.description} />
    <span class="dnd-features-book">
      {#if booking === feat.id}
        <Field label="Book" id="feature-book-{feat.id}">
          <input id="feature-book-{feat.id}" type="text" value={feat.book ?? ''} placeholder="The book it is printed in" onchange={(event) => putBook(feat, event)} onblur={() => (booking = '')} onkeydown={keyBook} use:focusBook />
        </Field>
      {:else}
        <span>Source: {getTitled(feat.source)}{feat.book ? ` · ${feat.book}` : ''}</span>
        <IconBtn title="Set the book {feat.title} is printed in" tone="ink" onclick={() => (booking = feat.id)}><Glyph name="edit" /></IconBtn>
      {/if}
    </span>
    {#if feat.uses && feat.uses.max > 0}
      <FeatureUses {feat} view="uses" />
    {/if}
    <span class="dnd-features-terms">
      {#each getTerms(feat) as term, at (term)}{#if at > 0}<span aria-hidden="true"> · </span>{/if}<Term label={term} tone={at === 0 && feat.action ? 'metal' : 'ink'} on={chosen.includes(term)} onclick={() => putTerm(term)} />{/each}
    </span>
    {#if getStatisticLines(feat).length}
      <dl class="dnd-facts dnd-features-counts">
        {#each getStatisticLines(feat, $clock) as line (line.label)}<dt>{line.label}</dt><dd class="dnd-when" title={getWhenTitle(line.at ?? '', $clock)}>{line.value}</dd>{/each}
      </dl>
    {/if}
  </div>
{/snippet}

{#snippet expanded(row: TableRow)}
  {@const feat = held.get(row.id)}
  {#if feat}
    {@render body(feat)}
  {/if}
{/snippet}

{#snippet fold(id: string)}
    <IconBtn title="{closed[id] ? 'Open' : 'Close'} {id}" expanded={!closed[id]} onclick={() => (closed = {...closed, [id]: !closed[id]})}><Glyph name={closed[id] ? 'unfold' : 'fold'} /></IconBtn>
{/snippet}

<div class="dnd-features">
    {#if recovery.length}
        <div class="dnd-features-recover dnd-frame">
            <h3 class="dnd-features-recover-head"><Glyph name="timer" />When things recover</h3>
                <div class="dnd-features-recover-parts">
                    {#each recovery as one (one.id)}
                        <div class="dnd-features-recover-part">
                            <span class="dnd-label">{one.title}</span>
                            <span class="dnd-features-recover-chips">
                                {#each one.feats as feat (feat.id)}
                                    {@const left = getFeatLeft($feats, feat)}
                                    {#if left > 0}
                                        <Chip onclick={() => postFeatureUse(feat.id, undefined, $rules.system)}>{feat.title} <b class="dnd-features-recover-count">{left}/{feat.uses?.max}</b></Chip>
                                    {:else}
                                        <Chip still>{feat.title} <b class="dnd-features-recover-count">0/{feat.uses?.max}</b></Chip>
                                    {/if}
                                {/each}
                                {#each one.pools as pool (pool.id)}
                                    <Chip still>{pool.title} <b class="dnd-features-recover-count">{pool.remaining}/{pool.max}</b></Chip>
                                {/each}
                            </span>
                        </div>
                    {/each}
                </div>
        </div>
    {/if}
    <div class="dnd-features-bar">
        <span class="dnd-features-search">
            <SearchInput value={asked} label="Feature name" placeholder="Search features" autofocus={Boolean(asked)} onsearch={(next) => putQuery({featureSearch: next || null})} />
        </span>
        <ToggleGroup label="View">
            {#snippet actions()}
                <Dropdown label="Type" glyph="blocks" values={filter} options={[{value: '', label: 'All types'}, ...kinds.map((one) => ({value: one.id, label: one.title}))]} onpick={(next) => putPicks('featureKind', next)} />
                <Dropdown label="Recovers" glyph="timer" values={recovers} options={[{value: '', label: 'Any recovery'}, ...RECOVERS.map((one) => ({value: one.id, label: one.title}))]} onpick={(next) => putPicks('featureRecovers', next)} />
                <Dropdown label="Group by" glyph="group" value={grouping} options={GROUPINGS} onchange={(next) => putQuery({featureGroup: next || null})} />
                <Dropdown label="Sort" glyph="sort" value={order} options={ORDERS} onchange={(next) => putQuery({featureSort: next || null})} />
                <IconBtn title={unfolded ? "Fold every feature" : "Open every feature"} onclick={() => putShut(unfolded)}><Glyph name={unfolded ? "fold" : "unfold"} /></IconBtn>
            {/snippet}
            <IconBtn title="List" active={!table} onclick={() => putQuery({layout: null}, 'push')}>
                <Glyph name="list" />
            </IconBtn>
            <IconBtn title="Table" active={table} onclick={() => putQuery({layout: 'table'}, 'push')}>
                <Glyph name="table" />
            </IconBtn>
        </ToggleGroup>
        {#if chosen.length}
            <span class="dnd-features-kinds" role="group" aria-label="Showing only">
                <span class="dnd-label dnd-features-word">Showing</span>
                {#each chosen as term (term)}
                    <Chip on>{term}{#snippet action()}<IconBtn title="Stop showing only {term}" onclick={() => putTerm(term)}><Glyph name="close" /></IconBtn>{/snippet}</Chip>
                {/each}
            </span>
        {/if}
    </div>
    {#if $special.max > 0}
        <Special/>
    {/if}
    {#if ranged.length}
        <Section title="Senses" note={String(ranged.length)}>
            <div class="dnd-features-grid">
                {#each ranged as sense (sense.id)}
                    <Fold title={sense.title} count="{sense.value} {sense.unit}" open={shut[sense.id] !== true} ontoggle={() => (shut = {...shut, [sense.id]: shut[sense.id] !== true})}>
                        {#if sense.condition}<div class="dnd-features-text"><Marked content={sense.condition} /></div>{/if}
                    </Fold>
                {/each}
            </div>
        </Section>
    {/if}
    {#if table}
        <Table
            columns={COLUMNS}
            {rows}
            emptyMessage={$feats.length ? 'No features match.' : 'No features yet.'}
            onrow={(row) => putOpened(row.id)}
            {cell}
            actions={acts}
            expandedRowKeys={opened}
            rowExpanded={expanded}
        />
    {:else}
    {#each groups as group (group.title)}
        <Section title={group.title} note={`${group.feats.length} ${group.feats.length === 1 ? 'feature' : 'features'}`}>
            {#snippet actions()}{@render fold(group.title)}{/snippet}
            <div class="dnd-unfold" class:dnd-unfold-open={!closed[group.title]} inert={closed[group.title]} style:--unfold-reach="calc(var(--space-8) * 60)">
            <div class="dnd-features-grid">
                {#each group.feats as feat (feat.id)}
                    <Fold
                        title={feat.title}
                        count={feat.uses && feat.uses.max > 0 ? `${getFeatLeft($feats, feat)} of ${feat.uses.max} left` : `Level ${feat.level}`}
                        open={shut[feat.id] !== true}
                        ontoggle={() => (shut = {...shut, [feat.id]: shut[feat.id] !== true})}
                    >
                        {@render body(feat)}
                    </Fold>
                {/each}
            </div>
            </div>
        </Section>
    {:else}
        <p class="dnd-features-none">{$feats.length ? 'No features match.' : 'No features yet.'}</p>
    {/each}
    {/if}
</div>

<style>
    .dnd-features {
        display: flex;
        flex-direction: column;
        gap: var(--space-5);
        min-width: 0;
        color: var(--ink);
    }

    .dnd-features-bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
    }

    .dnd-features-kinds {
        display: flex;
        flex: 1 1 100%;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .dnd-features-search {
        display: flex;
        flex: 1 1 calc(var(--space-8) * 2);
        min-width: 0;
    }

    .dnd-features-search > :global(*) {
        flex: 1;
        min-width: 0;
    }

    .dnd-features-named {
        display: flex;
        flex-direction: column;
        gap: var(--space-0);
        min-width: 0;
        padding-block: var(--space-1);
    }

    .dnd-features-title {
        font-weight: 600;
        color: var(--ink);
    }

    .dnd-features-under {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-features-grid {
        columns: 3 20rem;
        column-gap: var(--space-3);
    }

    .dnd-features-grid > :global(*) {
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        break-inside: avoid;
        margin-block-end: var(--space-3);
    }

    .dnd-features-text {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding: 0 var(--space-4) var(--space-3);
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.65;
        color: var(--ink-dim);
    }

    .dnd-features-terms {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        line-height: 1.6;
        color: var(--ink-faint);
    }

    .dnd-features-counts {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-features-word {
        align-self: center;
        margin-inline-end: var(--space-1);
    }

    .dnd-features-recover {
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .dnd-features-recover-head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin: 0 0 var(--space-3);
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-lg);
        font-weight: 600;
        color: var(--ink);
    }

    .dnd-features-recover-head > :global(svg) {
        color: var(--metal);
    }

    .dnd-features-recover-parts {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr));
        gap: var(--space-3);
        min-width: 0;
    }

    .dnd-features-recover-part {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
    }

    .dnd-features-recover-chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
        min-width: 0;
    }

    .dnd-features-recover-count {
        font-family: var(--font-figures);
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--metal-bright);
    }

    .dnd-features-book {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-features-none {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }
</style>
