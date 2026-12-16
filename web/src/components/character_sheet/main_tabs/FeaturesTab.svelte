<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getSkillId} from "$lib/rules/sheet";
  import {putQuery, query} from "$lib/navigation";
  import Marked from "$components/Marked.svelte";
  import Special from "../Special.svelte";
  import {getFeatLeft, getStatisticLines} from "$lib/engine";
  import Chip from "$components/ui/Chip.svelte";
  import Dropdown, {type DropdownOption} from "$components/ui/Dropdown.svelte";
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
  const COLUMNS: TableColumn[] = [
    {key: 'title', label: 'Name', width: 'minmax(10em, 3fr)', sortable: true},
    {key: 'kind', label: 'Kind', width: 'minmax(6em, 1.2fr)', sortable: true},
    {key: 'uses', label: 'Uses', width: 'minmax(5em, 1fr)', sortable: true},
    {key: 'level', label: 'Level', width: 'minmax(3em, 0.6fr)', sortable: true},
    {key: 'source', label: 'Source', width: 'minmax(6em, 1fr)', sortable: true},
    {key: 'actions', label: ''}
  ]

  const filter = $derived($query.get('featureKind') ?? '')
  const asked = $derived($query.get('featureSearch') ?? '')
  const table = $derived($query.get('layout') === 'table')
  let shut = $state<Record<string, boolean>>({})

  const {feats, special, senses} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let orderFeats = $derived([...$feats].sort((a, b) => a.level - b.level));

  const ranged = $derived(($rules.resolved?.senses ?? [])
    .filter((sense) => sense.unit && sense.value > 0)
    .map((sense) => ({...sense, condition: $senses.find((one) => getSkillId(one.title) === sense.id)?.condition})))

  const kinds = $derived([
    ...Object.entries(TYPES).filter(([type]) => $feats.some((feat) => feat.action === type)).map(([id, title]) => ({id, title})),
    ...($feats.some((feat) => !feat.action) ? [{id: PASSIVE, title: 'Passive'}] : []),
    ...($feats.some((feat) => feat.uses) ? [{id: LIMITED, title: 'Limited use'}] : [])
  ])

  const shown = $derived(orderFeats.filter((feat) => {
    if (filter === PASSIVE && feat.action) return false
    if (filter === LIMITED && !feat.uses) return false
    if (filter && filter !== PASSIVE && filter !== LIMITED && feat.action !== filter) return false
    const wanted = asked.trim().toLowerCase()
    return !wanted || [feat.title, feat.description, feat.source].some((text) => text?.toLowerCase().includes(wanted))
  }))

  const groups = $derived([...new Set(shown.map((feat) => feat.source))].map((source) => ({
    source,
    title: source.charAt(0).toUpperCase() + source.slice(1),
    feats: shown.filter((feat) => feat.source === source)
  })))

  const getRecharge = (id: string) => $rules.system?.recharges?.find((one) => one.id === id)?.title ?? id

  const kindOptions = $derived<DropdownOption[]>([{value: '', label: 'All'}, ...kinds.map((one) => ({value: one.id, label: one.title}))])
  const held = $derived(new Map(shown.map((feat) => [feat.id, feat])))
  const rows = $derived<TableRow[]>(shown.map((feat) => ({
    id: feat.id,
    title: feat.title,
    kind: feat.action ? TYPES[feat.action] : 'Passive',
    uses: feat.uses && feat.uses.max > 0 ? `${getFeatLeft($feats, feat)}/${feat.uses.max}` : '',
    level: feat.level,
    source: feat.source.charAt(0).toUpperCase() + feat.source.slice(1)
  })))
  const opened = $derived(new Set(shown.filter((feat) => shut[feat.id] === false).map((feat) => feat.id)))

  function putShut(next: boolean) {
    shut = Object.fromEntries($feats.map((feat) => [feat.id, next]))
  }

  function putOpened(id: string) {
    shut = {...shut, [id]: shut[id] !== false ? false : true}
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
      <Glyph name={open ? 'minus' : 'add'} size="md" />
    </IconBtn>
  {/if}
{/snippet}

{#snippet expanded(row: TableRow)}
  {@const feat = held.get(row.id)}
  {#if feat}
    <div class="dnd-features-text">
      <Marked content={feat.description} />
      {#if getStatisticLines(feat).length}
        <dl class="dnd-facts dnd-features-counts">
          {#each getStatisticLines(feat) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}
        </dl>
      {/if}
    </div>
  {/if}
{/snippet}

<div class="dnd-features">
    <div class="dnd-features-bar">
        <span class="dnd-features-search">
            <SearchInput value={asked} label="Feature name" placeholder="Search features" autofocus={Boolean(asked)} onsearch={(next) => putQuery({featureSearch: next || null})} />
        </span>
        <ToggleGroup label="View">
            {#snippet actions()}
                <Dropdown label="Kind" glyph="blocks" value={filter} options={kindOptions} onchange={(next) => putQuery({featureKind: next || null})} />
                <IconBtn title="Open every feature" onclick={() => putShut(false)}><Glyph name="unfold" size="md" /></IconBtn>
                <IconBtn title="Fold every feature" onclick={() => putShut(true)}><Glyph name="fold" size="md" /></IconBtn>
            {/snippet}
            <IconBtn title="List" active={!table} onclick={() => putQuery({layout: null}, 'push')}>
                <Glyph name="list" size="md" />
            </IconBtn>
            <IconBtn title="Table" active={table} onclick={() => putQuery({layout: 'table'}, 'push')}>
                <Glyph name="table" size="md" />
            </IconBtn>
        </ToggleGroup>
        <span class="dnd-features-kinds" role="group" aria-label="Show only">
            <Chip on={!filter} onclick={() => putQuery({featureKind: null})}>All</Chip>
            {#each kinds as one (one.id)}
                <Chip on={filter === one.id} onclick={() => putQuery({featureKind: filter === one.id ? null : one.id})}>{one.title}</Chip>
            {/each}
        </span>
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
    {#each groups as group (group.source)}
        <Section title={group.title} note={String(group.feats.length)}>
            <div class="dnd-features-grid">
                {#each group.feats as feat (feat.id)}
                    <Fold
                        title={feat.title}
                        count={feat.uses && feat.uses.max > 0 ? `${getFeatLeft($feats, feat)}/${feat.uses.max}` : `Level ${feat.level}`}
                        open={shut[feat.id] !== true}
                        ontoggle={() => (shut = {...shut, [feat.id]: shut[feat.id] !== true})}
                    >
                        <div class="dnd-features-text">
                            <span class="dnd-features-tags">
                                <Chip still>{feat.action ? TYPES[feat.action] : 'Passive'}</Chip>
                                {#if feat.uses}<Chip still>{getRecharge(feat.uses.recharge)}</Chip>{/if}
                                <Chip still>Level {feat.level}</Chip>
                            </span>
                            <Marked content={feat.description} />
                            {#if getStatisticLines(feat).length}
                                <dl class="dnd-facts dnd-features-counts">
                                    {#each getStatisticLines(feat) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}
                                </dl>
                            {/if}
                        </div>
                    </Fold>
                {/each}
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
        gap: var(--space-6);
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
        column-gap: var(--space-4);
    }

    .dnd-features-grid > :global(*) {
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        break-inside: avoid;
        margin-block-end: var(--space-4);
    }

    .dnd-features-text {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-1) var(--space-5) var(--space-5);
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.65;
        color: var(--ink-dim);
    }

    .dnd-features-tags {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
    }

    .dnd-features-counts {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-features-none {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }
</style>
