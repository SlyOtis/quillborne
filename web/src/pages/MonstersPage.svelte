<script lang="ts" module>
  type Kept = {
    key: string
    systems: import('$lib/rules/monster.types').MonsterSystem[]
    monsters: import('$lib/api/types').Monster[]
    tags: import('$lib/api/types').Tag[]
    sources: import('$lib/rules/monster.types').MonsterSource[]
    campaigns: import('$lib/api/types').Campaign[]
  }

  let kept: Kept = { key: '', systems: [], monsters: [], tags: [], sources: [], campaigns: [] }
</script>

<script lang="ts">
  import { getCampaigns, getMonsters, getObjectTags } from '$lib/api'
  import { OBJECT_TYPE_MONSTER, type Campaign, type Monster, type Tag } from '$lib/api/types'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { getEmptyFilter, getMonsterBlock, getMonsterOrigins, getMonsterSources, getMonsterStats, getMonsterSystems, HOMEBREW, isMonsterShown, MINE } from '$lib/rules/monster'
  import type { MonsterBlock as Block, MonsterEntry, MonsterFilter, MonsterSource, MonsterStats, MonsterSystem } from '$lib/rules/monster.types'
  import { user } from '$lib/stores/auth.store'
  import { onDestroy, onMount } from 'svelte'
  import { get } from 'svelte/store'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import { putQuery, query } from '$lib/navigation'
  import MonsterBlock from '$components/monster/MonsterBlock.svelte'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import Field from '$components/ui/Field.svelte'
  import Chip from '$components/ui/Chip.svelte'
  import Glyph, { ACTION_GLYPHS, type GlyphName } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Ornament from '$components/ui/Ornament.svelte'
  import PageHead from '$components/ui/PageHead.svelte'
  import Panel from '$components/ui/Panel.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'
  import Table, { type TableColumn, type TableRow } from '$components/ui/Table.svelte'
  import ToggleGroup from '$components/ui/ToggleGroup.svelte'

  type Column = 'challenge' | 'name' | 'type' | 'size' | 'alignment'

  type Facet =
    | 'size'
    | 'habitat'
    | 'alignment'
    | 'sense'
    | 'save'
    | 'skill'
    | 'resistance'
    | 'immunity'
    | 'conditionImmunity'
    | 'vulnerability'
    | 'language'
    | 'movement'
    | 'tag'
    | 'subtype'
    | 'source'

  const FACETS: Facet[] = [
    'size',
    'habitat',
    'alignment',
    'sense',
    'save',
    'skill',
    'resistance',
    'immunity',
    'conditionImmunity',
    'vulnerability',
    'language',
    'movement',
    'tag',
    'subtype',
    'source'
  ]

  type Line = {
    id: string
    monster: Pick<Monster, 'name' | 'size' | 'type' | 'alignment' | 'challenge' | 'stats' | 'image' | 'updated_at'>
    system: MonsterSystem
    stats: MonsterStats
    block: Block
    tags: Tag[]
    glyph: GlyphName
    origins: string[]
    under: string
    homebrew: boolean
  }

  const COLUMNS: { id: Column; label: string; width: string }[] = [
    { id: 'name', label: 'Name', width: 'minmax(10em, 3fr)' },
    { id: 'challenge', label: 'CR', width: 'minmax(3em, 0.6fr)' },
    { id: 'type', label: 'Type', width: 'minmax(6em, 1.4fr)' },
    { id: 'size', label: 'Size', width: 'minmax(5em, 0.8fr)' },
    { id: 'alignment', label: 'Alignment', width: 'minmax(6em, 1.1fr)' }
  ]

  const LIST_COLUMNS: TableColumn[] = [
    ...COLUMNS.map((one) => ({ key: one.id, label: one.label, width: one.width, sortable: true })),
    { key: 'actions', label: '' }
  ]
  const TREE_COLUMNS: TableColumn[] = LIST_COLUMNS.filter((one) => one.key !== 'type')

  const SHELVES: { title: string; keys: Facet[] }[] = [
    { title: 'Nature', keys: ['habitat', 'alignment', 'subtype', 'tag'] },
    { title: 'Defences', keys: ['resistance', 'immunity', 'conditionImmunity', 'vulnerability', 'save'] },
    { title: 'Abilities', keys: ['sense', 'language', 'movement', 'skill'] }
  ]

  const HOME = '/main/monsters'

  let systems = $state<MonsterSystem[]>(kept.systems)
  let monsters = $state<Monster[]>(kept.monsters)
  let tags = $state<Tag[]>(kept.tags)
  let sources = $state<MonsterSource[]>(kept.sources)
  let campaigns = $state<Campaign[]>(kept.campaigns)
  let loading = $state(kept.key === '')
  let error = $state<string | null>(null)
  const advanced = $derived($query.get('filters') === 'advanced')
  let strip = $state<HTMLElement>()

  onMount(() => setTheme(getTheme()))

  onDestroy(() => {
    if (get(resolvedRoute).path !== HOME) kept = { key: '', systems: [], monsters: [], tags: [], sources: [], campaigns: [] }
  })

  $effect(() => {
    if (!$user) return
    const key = $user.user_id
    if (kept.key === key) return
    let live = true
    loading = true
    Promise.all([getMonsterSystems(), getMonsters(), getObjectTags(OBJECT_TYPE_MONSTER), getMonsterSources(), getCampaigns()])
      .then(([loadedSystems, loadedMonsters, loadedTags, loadedSources, loadedCampaigns]) => {
        if (!live) return
        kept = { key, systems: loadedSystems, monsters: loadedMonsters, tags: loadedTags, sources: loadedSources, campaigns: loadedCampaigns }
        systems = loadedSystems
        monsters = loadedMonsters
        tags = loadedTags
        sources = loadedSources
        campaigns = loadedCampaigns
      })
      .catch((reason) => live && (error = reason instanceof Error ? reason.message : String(reason)))
      .finally(() => live && (loading = false))
    return () => {
      live = false
    }
  })

  const system = $derived(systems[0] ?? null)

  const hunt = $derived($query.get('q') ?? '')
  const inspected = $derived(new Set(($query.get('inspect') ?? '').split(',').filter(Boolean)))
  const tree = $derived($query.get('layout') === 'tree')
  const sort = $derived<{ by: Column; down: boolean }>({
    by: COLUMNS.find((one) => one.id === $query.get('sort'))?.id ?? 'name',
    down: $query.get('direction') === 'descending'
  })
  const hidden = $derived(($query.get('hide') ?? '').split(',').filter(Boolean))

  const filter = $derived<MonsterFilter>({
    ...getEmptyFilter(),
    ...Object.fromEntries(FACETS.map((key) => [key, $query.get(key) ?? ''])),
    name: hunt,
    type: $query.get('type') ?? '',
    challengeMin: getFigure('challengeMin'),
    challengeMax: getFigure('challengeMax'),
    acMin: getFigure('acMin'),
    acMax: getFigure('acMax'),
    hpMin: getFigure('hpMin'),
    hpMax: getFigure('hpMax'),
    flags: Object.fromEntries(
      (system?.flags ?? []).flatMap((flag) => {
        const choice = $query.get(`flag.${flag.id}`)
        return choice === 'yes' || choice === 'no' ? [[flag.id, choice]] : []
      })
    )
  })

  function getFigure(key: string): number | null {
    const held = $query.get(key)
    return held === null || held === '' || Number.isNaN(Number(held)) ? null : Number(held)
  }

  function seek(text: string) {
    putQuery({ q: text || null })
  }

  const campaignIds = $derived(campaigns.map((one) => one.id))

  const lines = $derived<Line[]>([
    ...sources.flatMap((source) => {
      const held = systems.find((one) => one.id === source.system)
      if (!held) return []
      return source.monsters.map((entry) => {
        const monster = { ...entry, stats: getMonsterStats(held, entry.stats), image: '', updated_at: '' }
        return {
          id: entry.slug,
          monster,
          system: held,
          stats: monster.stats,
          block: getMonsterBlock(held, monster),
          tags: [],
          glyph: (held.types.find((one) => one.id === entry.type)?.glyph ?? held.typeGlyph) as GlyphName,
          origins: [source.id],
          under: source.title,
          homebrew: false
        }
      })
    }),
    ...monsters.flatMap((monster) => {
      const held = systems.find((one) => one.id === monster.system)
      if (!held) return []
      const origins = getMonsterOrigins(monster, $user?.user_id ?? '', campaignIds)
      const homebrew = monster.user_id === $user?.user_id && !monster.is_public && origins.includes(HOMEBREW)
      return [
        {
          id: monster.id,
          monster,
          system: held,
          stats: getMonsterStats(held, monster.stats),
          block: getMonsterBlock(held, monster),
          tags: tags.filter((tag) => tag.object_ids?.includes(monster.id)),
          glyph: (held.types.find((one) => one.id === monster.type)?.glyph ?? held.typeGlyph) as GlyphName,
          origins,
          under: homebrew ? held.labels.homebrew : (campaigns.find((one) => one.id === monster.owner_id)?.name ?? held.title),
          homebrew
        }
      ]
    })
  ])

  const subtypes = $derived([...new Set(lines.flatMap((line) => line.stats.subtypes))].sort((a, b) => a.localeCompare(b)))
  const usedTags = $derived(tags.filter((tag) => lines.some((line) => line.tags.includes(tag))))

  function getKey(line: Line, by: Column): string | number {
    if (by === 'challenge') return line.monster.challenge
    if (by === 'type') return line.block.type
    if (by === 'size') return line.system.sizes.findIndex((one) => one.id === line.monster.size)
    if (by === 'alignment') return line.block.alignment
    return line.monster.name
  }

  const shown = $derived(
    lines
      .filter((line) => isMonsterShown(line.monster, line.stats, line.block, line.tags.map((tag) => tag.id), line.origins, filter))
      .sort((a, b) => {
        const left = getKey(a, sort.by)
        const right = getKey(b, sort.by)
        const order = typeof left === 'number' && typeof right === 'number' ? left - right : String(left).localeCompare(String(right))
        return (sort.down ? -order : order) || a.monster.name.localeCompare(b.monster.name)
      })
  )

  const narrowed = $derived(JSON.stringify(filter) !== JSON.stringify(getEmptyFilter()))

  const held = $derived(new Map(shown.map((line) => [line.id, line])))

  const columns = $derived((tree ? TREE_COLUMNS : LIST_COLUMNS).filter((one) => one.key === 'name' || !hidden.includes(one.key)))
  const columnOptions = $derived<DropdownOption[]>(
    (tree ? TREE_COLUMNS : LIST_COLUMNS)
      .filter((one) => one.key !== 'actions')
      .map((one) => ({ value: one.key, label: one.label, disabled: one.key === 'name' }))
  )
  const groups = $derived<TableRow[]>([
    ...systems.flatMap((one) =>
      one.types.flatMap((type) => {
        const kids = shown.filter((line) => line.system.id === one.id && line.monster.type === type.id)
        if (kids.length === 0) return []
        return [{ id: `${one.id}/${type.id}`, title: type.name, glyph: (type.glyph ?? one.typeGlyph) as GlyphName, kids: kids.map(getLeaf) }]
      })
    ),
    ...shown.filter((line) => !line.system.types.some((type) => type.id === line.monster.type)).map(getLeaf)
  ])

  function getLeaf(line: Line): TableRow {
    return { id: line.id, glyph: line.monster.image ? undefined : line.glyph }
  }

  const listed = $derived<TableRow[]>(shown.map((line) => ({ id: line.id })))

  const challenges = $derived<MonsterEntry[]>((system?.challenges ?? []).map((one) => ({ id: String(one.value), name: one.name })))

  const basics = $derived<{ key: Facet; label: string; entries: MonsterEntry[] }[]>(
    system
      ? [
          { key: 'size', label: 'Size', entries: system.sizes },
          {
            key: 'source',
            label: system.labels.source,
            entries: [
              ...sources.map((one) => ({ id: one.id, name: one.title })),
              { id: HOMEBREW, name: system.labels.homebrew },
              { id: MINE, name: system.labels.mine },
              ...campaigns.map((one) => ({ id: one.id, name: one.name }))
            ]
          }
        ]
      : []
  )

  const facets = $derived<{ key: Facet; label: string; entries: MonsterEntry[] }[]>(
    system
      ? [
          { key: 'habitat', label: 'Habitat', entries: system.habitats },
          { key: 'alignment', label: 'Alignment', entries: system.alignments },
          { key: 'sense', label: 'Senses', entries: system.senses },
          { key: 'save', label: 'Save proficiency', entries: system.abilities },
          { key: 'skill', label: 'Skill proficiency', entries: system.skills },
          { key: 'resistance', label: 'Resistance', entries: system.damageTypes },
          { key: 'immunity', label: 'Damage immunity', entries: system.damageTypes },
          { key: 'conditionImmunity', label: 'Condition immunity', entries: system.conditions },
          { key: 'vulnerability', label: 'Vulnerability', entries: system.damageTypes },
          { key: 'language', label: 'Languages', entries: system.languages },
          { key: 'movement', label: 'Movement type', entries: system.movements },
          { key: 'tag', label: 'Monster tags', entries: usedTags },
          { key: 'subtype', label: 'Monster sub-types', entries: subtypes.map((one) => ({ id: one, name: one })) }
        ]
      : []
  )

  const picked = $derived(
    [...facets.map((one) => filter[one.key]), ...Object.values(filter.flags), filter.acMin, filter.acMax, filter.hpMin, filter.hpMax].filter(
      (one) => one !== '' && one !== null
    ).length
  )

  function getOptions(label: string, entries: MonsterEntry[]): DropdownOption[] {
    return [{ value: '', label }, ...entries.map((one) => ({ value: one.id, label: one.name }))]
  }

  function sortBy(by: Column) {
    const down = sort.by === by ? !sort.down : by === 'challenge'
    putQuery({ sort: by === 'name' ? null : by, direction: down ? 'descending' : null })
  }

  function reset() {
    putQuery(
      Object.fromEntries(
        ['q', 'type', 'challengeMin', 'challengeMax', 'acMin', 'acMax', 'hpMin', 'hpMax', ...FACETS, ...(system?.flags ?? []).map((flag) => `flag.${flag.id}`)].map(
          (key) => [key, null]
        )
      )
    )
  }

  function inspect(id: string) {
    putQuery({ inspect: (inspected.has(id) ? [...inspected].filter((one) => one !== id) : [...inspected, id]).join(',') || null })
  }

  function slide(way: number) {
    strip?.scrollBy({ left: way * strip.clientWidth * 0.8, behavior: 'smooth' })
  }
</script>

{#snippet actions()}
  <IconBtn title="Add a monster" disabled={!system} onclick={() => navigate(`${HOME}/new`)}>
    <Glyph name={ACTION_GLYPHS.add} />
  </IconBtn>
{/snippet}

{#snippet kinds()}
  {#if system}
    <div class="lair-kinds">
      <IconBtn title="Earlier types" onclick={() => slide(-1)}>
        <Glyph name="chevronleft" />
      </IconBtn>
      <div class="lair-strip" bind:this={strip} role="group" aria-label="Monster types">
        <span class="lair-kind"><Chip glyph="blocks" on={!filter.type} onclick={() => putQuery({ type: null })}>All monsters</Chip></span>
        {#each system.types as type (type.id)}
          {@const on = filter.type === type.id}
          <span class="lair-kind"><Chip glyph={(type.glyph ?? system.typeGlyph) as GlyphName} {on} onclick={() => putQuery({ type: on ? null : type.id })}>{type.name}</Chip></span>
        {/each}
      </div>
      <IconBtn title="Later types" onclick={() => slide(1)}>
        <Glyph name="chevronright" />
      </IconBtn>
    </div>
  {/if}
{/snippet}

{#snippet tools()}
  {#if system}
    <span class="lair-hunt">
      <SearchInput value={hunt} label="Monster name" placeholder="Search the bestiary..." autofocus={Boolean(hunt)} onsearch={seek} />
    </span>
    <ToggleGroup label="View">
      {#snippet actions()}
        {@render order()}
        <Dropdown label="Type" glyph="blocks" value={filter.type} options={getOptions('All monsters', system?.types ?? [])} onchange={(next) => putQuery({ type: next || null })} />
        <Dropdown
          label="Challenge min"
          value={filter.challengeMin === null ? '' : String(filter.challengeMin)}
          options={getOptions('Challenge min', challenges)}
          onchange={(next) => putQuery({ challengeMin: next || null })}
        />
        <Dropdown
          label="Challenge max"
          value={filter.challengeMax === null ? '' : String(filter.challengeMax)}
          options={getOptions('Challenge max', challenges)}
          onchange={(next) => putQuery({ challengeMax: next || null })}
        />
        {#each basics as facet (facet.key)}
          <Dropdown label={facet.label} value={filter[facet.key]} options={getOptions(facet.label, facet.entries)} onchange={(next) => putQuery({ [facet.key]: next || null })} />
        {/each}
        <IconBtn title={advanced ? 'Hide advanced filters' : 'Show advanced filters'} active={advanced} expanded={advanced} count={picked > 0 ? picked : undefined} onclick={() => putQuery({ filters: advanced ? null : 'advanced' })}>
          <Glyph name="slidersh" />
        </IconBtn>
        <IconBtn title="Reset all filters" disabled={!narrowed} onclick={reset}>
          <Glyph name="revert" />
        </IconBtn>
      {/snippet}
      <IconBtn title="List" active={!tree} onclick={() => putQuery({ layout: null }, 'push')}>
        <Glyph name="list" />
      </IconBtn>
      <IconBtn title="Tree" active={tree} onclick={() => putQuery({ layout: 'tree' }, 'push')}>
        <Glyph name="tree" />
      </IconBtn>
    </ToggleGroup>
    <div class="lair-fold" class:lair-fold-open={advanced} inert={!advanced}>
      <div class="lair-more">
        <Panel title="Advanced filters" pad="sm">
          <div class="lair-shelves">
            {#each SHELVES as shelf (shelf.title)}
              <section class="lair-group" aria-label={shelf.title}>
                <header class="lair-head"><h3 class="dnd-heading lair-shelf-name">{shelf.title}</h3></header>
                <div class="lair-shelf-row">
                  {#each shelf.keys.flatMap((key) => facets.filter((one) => one.key === key)) as facet (facet.key)}
                    <Dropdown label={facet.label} value={filter[facet.key]} options={getOptions(facet.label, facet.entries)} onchange={(next) => putQuery({ [facet.key]: next || null })} />
                  {/each}
                </div>
              </section>
            {/each}
            <section class="lair-group" aria-label="Legend">
              <header class="lair-head"><h3 class="dnd-heading lair-shelf-name">Legend</h3></header>
              <div class="lair-shelf-row">
                {#each system.flags as flag (flag.id)}
                  <Dropdown
                    label={flag.name}
                    value={filter.flags[flag.id] ?? ''}
                    options={getOptions(flag.name, [
                      { id: 'yes', name: 'Yes' },
                      { id: 'no', name: 'No' }
                    ])}
                    onchange={(next) => putQuery({ [`flag.${flag.id}`]: next || null })}
                  />
                {/each}
              </div>
            </section>
            <section class="lair-group" aria-label="Figures">
              <header class="lair-head"><h3 class="dnd-heading lair-shelf-name">Figures</h3></header>
              <div class="lair-shelf">
                <Field id="lair-ac-min" label="Armor class" inline>
                  <input id="lair-ac-min" class="lair-range" type="number" min="0" placeholder="Min" value={filter.acMin} onchange={(event) => putQuery({ acMin: event.currentTarget.value || null })} />
                  <input class="lair-range" type="number" min="0" placeholder="Max" aria-label="Armor class, highest" value={filter.acMax} onchange={(event) => putQuery({ acMax: event.currentTarget.value || null })} />
                </Field>
                <Field id="lair-hp-min" label="Average hit points" inline>
                  <input id="lair-hp-min" class="lair-range" type="number" min="0" placeholder="Min" value={filter.hpMin} onchange={(event) => putQuery({ hpMin: event.currentTarget.value || null })} />
                  <input class="lair-range" type="number" min="0" placeholder="Max" aria-label="Average hit points, highest" value={filter.hpMax} onchange={(event) => putQuery({ hpMax: event.currentTarget.value || null })} />
                </Field>
              </div>
            </section>
          </div>
        </Panel>
      </div>
    </div>
  {/if}
{/snippet}

{#snippet order()}
  <Dropdown
    label="Columns"
    glyph="table"
    values={columns.map((column) => column.key)}
    options={columnOptions}
    onpick={(picked) => putQuery({ hide: columnOptions.map((option) => option.value).filter((key) => !picked.includes(key)).join(',') || null })}
  />
{/snippet}

{#snippet cell(key: string, row: TableRow)}
  {@const line = held.get(row.id)}
  {#if line}
    {#if key === 'name' && tree}
      <span class="lair-line">
        {#if line.monster.image}<span class="lair-thumb"><StoredImage src={line.monster.image} alt="" /></span>{/if}
        <a class="lair-title" href="{HOME}/{line.id}">{line.monster.name}</a>
        <span class="lair-under" class:lair-under-lit={line.homebrew}>{line.under}</span>
      </span>
    {:else if key === 'name'}
      <span class="lair-named">
        <span class="lair-face">
          {#if line.monster.image}
            <StoredImage src={line.monster.image} alt="" />
          {:else}
            <Glyph name={line.glyph} />
          {/if}
        </span>
        <span class="lair-stack">
          <a class="lair-title" href="{HOME}/{line.id}">{line.monster.name}</a>
          <span class="lair-under" class:lair-under-lit={line.homebrew}>{line.under}</span>
        </span>
      </span>
    {:else if key === 'challenge'}
      <span class="lair-cr">{line.block.challenge?.name ?? ''}</span>
    {:else if key === 'type'}
      <span class="lair-stack">
        <span class="lair-type">{line.block.type}</span>
        {#if line.stats.subtypes.length}<span class="lair-under">({line.stats.subtypes.join(', ')})</span>{/if}
      </span>
    {:else if key === 'size'}
      {line.block.size}
    {:else if key === 'alignment'}
      {line.block.alignment}
    {/if}
  {/if}
{/snippet}

{#snippet acts(row: TableRow)}
  {@const line = held.get(row.id)}
  {#if line}
    {@const open = inspected.has(row.id)}
    <IconBtn
      title={open ? `Close ${line.monster.name}` : `Inspect ${line.monster.name}`}
      active={open}
      expanded={open}
      onclick={(event) => {
        event.stopPropagation()
        inspect(row.id)
      }}
    >
      <Glyph name={open ? 'minus' : 'add'} />
    </IconBtn>
  {/if}
{/snippet}

{#snippet expanded(row: TableRow)}
  {@const line = held.get(row.id)}
  {#if line}
    <MonsterBlock system={line.system} monster={line.monster} />
  {/if}
{/snippet}

<Shell drawers title="Monsters" width="wide">
  {#snippet crown()}
    <PageHead title="Monsters" {actions} center={system ? kinds : undefined} tools={system ? tools : undefined} />
  {/snippet}

  {#if error}
    <p class="lair-alarm" role="alert">{error}</p>
  {/if}

  <section class="lair-roll" aria-label="Monsters">
    {#if loading}
      <div class="dnd-loading" role="status" aria-label="Rousing the bestiary"><span class="dnd-spinner"></span></div>
    {:else if lines.length === 0}
      <div class="dnd-empty">
        <span class="dnd-empty-mark"><Ornament name="skull" tone="metal" /></span>
        <p class="lair-note">No monster stirs here yet. Make one: it stays your own homebrew until you share it.</p>
      </div>
    {:else if shown.length === 0}
      <div class="dnd-empty">
        <p class="lair-note">Nothing in the bestiary answers to these filters.</p>
        <IconBtn title="Reset all filters" onclick={reset}><Glyph name={ACTION_GLYPHS.revert} /></IconBtn>
      </div>
    {:else if tree}
      {@render listing(groups)}
    {:else}
      {@render listing(listed)}
    {/if}
  </section>
</Shell>

{#snippet listing(rows: TableRow[])}
  <Table
        {columns}
        {rows}
        manualSort
        sortKey={sort.by}
        sortDir={sort.down ? 'desc' : 'asc'}
        onsort={(next) => sortBy(next.key as Column)}
        onrow={(row, event) => !(event.target as HTMLElement).closest('a') && inspect(row.id)}
        {cell}
        actions={acts}
        expandedRowKeys={inspected}
        rowExpanded={expanded}
      />
{/snippet}

<style>
  .lair-kinds {
    display: flex;
    flex: 1 1 100%;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .lair-strip {
    display: flex;
    flex: 1;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1) var(--space-2);
    overflow-x: auto;
    scroll-padding-inline: var(--space-2);
    scroll-snap-type: x proximity;
    scroll-behavior: smooth;
    scrollbar-width: none;
    mask-image: linear-gradient(90deg, transparent 0, var(--ground) var(--space-3), var(--ground) calc(100% - var(--space-3)), transparent 100%);
  }

  .lair-strip::-webkit-scrollbar {
    display: none;
  }

  .lair-kind {
    display: flex;
    flex: none;
    scroll-snap-align: start;
  }

  .lair-more {
    display: grid;
    min-width: 0;
    transition: padding 0.3s var(--ease);
  }

  .lair-fold-open > .lair-more {
    padding-block: var(--space-3) var(--space-1);
  }

  .lair-hunt {
    display: flex;
    flex: 1 1 calc(var(--space-8) * 2);
    min-width: 0;
  }

  .lair-hunt > :global(*) {
    flex: 1;
    min-width: 0;
  }

  .lair-range {
    inline-size: calc(var(--space-7) + var(--space-3));
  }

  .lair-range + .lair-range {
    margin-inline-start: var(--space-2);
  }

  .lair-shelves {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, calc(var(--space-8) * 4)), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .lair-group {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
  }

  .lair-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .lair-shelf-name {
    min-width: 0;
    font-size: var(--text-md);
  }

  .lair-shelf {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
    min-width: 0;
  }

  .lair-shelf-row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    min-width: 0;
  }

  .lair-note {
    margin: 0;
  }

  .lair-roll {
    --lair-face-size: calc(var(--space-6) + var(--space-2));
    display: grid;
    gap: var(--space-5);
    min-width: 0;
  }

  .lair-named {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    padding-block: var(--space-1);
  }

  .lair-stack {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    min-width: 0;
  }

  .lair-line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .lair-line .lair-title {
    flex: none;
    font-size: inherit;
  }

  .lair-line .lair-under {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .lair-thumb {
    display: flex;
    flex: none;
    block-size: 1lh;
    aspect-ratio: 1;
    overflow: hidden;
    border-radius: var(--radius-sm);
  }

  .lair-thumb :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .lair-fold {
    display: grid;
    flex: 1 1 100%;
    --fold-open: 0fr;
    grid-template-rows: var(--fold-open);
    min-width: 0;
    margin-block-start: calc(var(--space-3) * -1);
    opacity: 0;
    transition:
      grid-template-rows 0.3s var(--ease),
      margin 0.3s var(--ease),
      opacity 0.3s var(--ease);
  }

  .lair-fold-open {
    --fold-open: 1fr;
    margin-block-start: 0;
    opacity: 1;
  }

  .lair-fold > .lair-more {
    min-height: 0;
    overflow: hidden;
  }

  @media (prefers-reduced-motion: reduce) {
    .lair-fold {
      transition: none;
    }
  }

  .lair-title {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    text-decoration: underline transparent;
    text-decoration-thickness: var(--border-hair);
    text-underline-offset: 0.2em;
    overflow-wrap: anywhere;
    transition: color var(--speed) var(--ease), text-decoration-color var(--speed) var(--ease);
  }

  .lair-title:hover,
  .lair-title:focus-visible {
    color: var(--metal-bright);
    text-decoration-color: currentColor;
  }

  .lair-title:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .lair-type {
    color: var(--ink);
  }

  .lair-under {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .lair-under-lit {
    font-weight: 600;
    color: var(--ember);
  }

  .lair-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .lair-face {
    font-size: var(--text-lg);
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--lair-face-size);
    aspect-ratio: 1;
    overflow: hidden;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    color: var(--metal);
  }

  .lair-face :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .lair-cr {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-sm);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink);
  }

  @media (max-width: 40rem) {
    .lair-title {
      display: inline-flex;
      align-items: center;
      min-block-size: 2.75rem;
    }
  }
</style>
