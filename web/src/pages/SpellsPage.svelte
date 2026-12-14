<script lang="ts">
  import { getCampaigns } from '$lib/api'
  import type { Campaign, Spell } from '$lib/api/types'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { getEmptySpellFilter, getReachedSpells, getSpellLevel, getSpellWords, isSpellShown, type SpellFilter } from '$lib/resources'
  import { user } from '$lib/stores/auth.store'
  import { onDestroy, onMount } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import SpellBlock from '$components/spell/SpellBlock.svelte'
  import Button from '$components/ui/Button.svelte'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Ornament from '$components/ui/Ornament.svelte'
  import PageHead from '$components/ui/PageHead.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Chip from '$components/ui/Chip.svelte'
  import Table, { type TableColumn, type TableRow } from '$components/ui/Table.svelte'

  type Column = 'name' | 'level' | 'casting_time' | 'duration' | 'range_area' | 'school' | 'attack_save' | 'damage_effect'

  const COLUMNS: { id: Column; label: string; width: string }[] = [
    { id: 'name', label: 'Name', width: 'minmax(10em, 3fr)' },
    { id: 'level', label: 'Level', width: 'minmax(5em, 0.8fr)' },
    { id: 'casting_time', label: 'Time', width: 'minmax(6em, 1fr)' },
    { id: 'duration', label: 'Duration', width: 'minmax(6em, 1.1fr)' },
    { id: 'range_area', label: 'Range', width: 'minmax(6em, 1fr)' },
    { id: 'school', label: 'School', width: 'minmax(6em, 1fr)' },
    { id: 'attack_save', label: 'Attack/Save', width: 'minmax(6em, 1fr)' },
    { id: 'damage_effect', label: 'Damage/Effect', width: 'minmax(6em, 1.2fr)' }
  ]

  const LIST_COLUMNS: TableColumn[] = [
    ...COLUMNS.map((one) => ({ key: one.id, label: one.label, width: one.width, sortable: true })),
    { key: 'actions', label: '' }
  ]

  const HOME = '/main/spells'
  const SAVE_DELAY = 600

  let spells = $state<Spell[]>([])
  let campaigns = $state<Campaign[]>([])
  let loading = $state(true)
  let error = $state<string | null>(null)
  let hunt = $state(new URLSearchParams(location.search).get('q') ?? '')
  let huntTimer: ReturnType<typeof setTimeout> | undefined

  onMount(() => setTheme(getTheme()))

  onDestroy(() => clearTimeout(huntTimer))

  $effect(() => {
    if (!$user) return
    let live = true
    loading = true
    void (async () => {
      try {
        const held = await getCampaigns()
        const found = await getReachedSpells(held)
        if (!live) return
        campaigns = held
        spells = found
      } catch (reason) {
        if (live) error = reason instanceof Error ? reason.message : String(reason)
      } finally {
        if (live) loading = false
      }
    })()
    return () => {
      live = false
    }
  })

  let query = $state(new URLSearchParams(location.search))
  const sort = $derived<{ by: Column; down: boolean }>({
    by: COLUMNS.find((one) => one.id === query.get('order'))?.id ?? 'level',
    down: query.get('desc') === '1'
  })
  const inspected = $derived((query.get('inspect') ?? '').split(',').filter(Boolean))

  const filter = $derived<SpellFilter>({
    ...getEmptySpellFilter(),
    name: hunt,
    level: query.get('level') ?? '',
    school: query.get('school') ?? '',
    class: query.get('class') ?? ''
  })

  const levels = $derived<DropdownOption[]>([
    { value: '', label: 'Level' },
    ...[...new Set(spells.map((one) => one.level))].sort((a, b) => a - b).map((level) => ({ value: String(level), label: getSpellLevel(level) }))
  ])
  const schools = $derived<DropdownOption[]>([{ value: '', label: 'School' }, ...getSpellWords(spells, 'school').map((one) => ({ value: one, label: one }))])
  const classes = $derived<DropdownOption[]>([{ value: '', label: 'Class' }, ...getSpellWords(spells, 'classes').map((one) => ({ value: one, label: one }))])

  function put(changes: Record<string, string | null>) {
    const next = new URLSearchParams(location.search)
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value)
      else next.delete(key)
    }
    query = next
    const search = next.toString()
    history.replaceState(history.state, '', `${location.pathname}${search ? `?${search}` : ''}`)
  }

  function seek(text: string) {
    hunt = text
    clearTimeout(huntTimer)
    huntTimer = setTimeout(() => {
      if (text !== (query.get('q') ?? '')) put({ q: text || null })
    }, SAVE_DELAY)
  }

  function getWhere(spell: Spell): string {
    const table = campaigns.find((one) => one.id === spell.owner_id)
    if (table) return table.name
    if (spell.user_id === $user?.user_id) return spell.is_public ? 'Yours, shared with every player' : 'Yours'
    return 'Shared with every player'
  }

  function getKey(spell: Spell, by: Column): string | number {
    if (by === 'level') return spell.level
    return String(spell[by]).toLowerCase()
  }

  const shown = $derived(
    spells
      .filter((one) => isSpellShown(one, filter))
      .sort((a, b) => {
        const left = getKey(a, sort.by)
        const right = getKey(b, sort.by)
        const order = typeof left === 'number' && typeof right === 'number' ? left - right : String(left).localeCompare(String(right))
        return (sort.down ? -order : order) || a.name.localeCompare(b.name)
      })
  )

  const narrowed = $derived(JSON.stringify(filter) !== JSON.stringify(getEmptySpellFilter()))
  const held = $derived(new Map(shown.map((one) => [one.id, one])))
  const listed = $derived<TableRow[]>(shown.map((one) => ({ id: one.id })))

  function sortBy(by: Column) {
    const down = sort.by === by ? !sort.down : false
    put({ order: by === 'level' ? null : by, desc: down ? '1' : null })
  }

  function reset() {
    clearTimeout(huntTimer)
    hunt = ''
    put({ q: null, level: null, school: null, class: null })
  }

  function inspect(id: string) {
    put({ inspect: (inspected.includes(id) ? inspected.filter((one) => one !== id) : [...inspected, id]).join(',') || null })
  }

  function show(id: string) {
    if (held.has(id)) navigate(`${HOME}/${id}`)
  }
</script>

{#snippet actions()}
  <Button variant="primary" size="sm" onclick={() => navigate(`${HOME}/new`)}>
    <Glyph name="add" size="sm" /> New spell
  </Button>
{/snippet}

{#snippet center()}
  <SearchInput value={hunt} label="Spell name" placeholder="Search the spells..." autofocus={Boolean(hunt)} onsearch={seek} />
{/snippet}

{#snippet tools()}
  <div class="tome-levels" role="group" aria-label="Spell level">
    {#each levels as one (one.value)}
      {@const on = filter.level === one.value}
      <Chip {on} onclick={() => put({ level: on ? null : one.value || null })}>{one.value === '' ? 'All levels' : one.label}</Chip>
    {/each}
  </div>
  <Dropdown label="School" value={filter.school} options={schools} onchange={(next) => put({ school: next || null })} />
  <Dropdown label="Class" value={filter.class} options={classes} onchange={(next) => put({ class: next || null })} />
  <IconBtn title="Reset all filters" disabled={!narrowed} onclick={reset}>
    <Glyph name="revert" size="md" />
  </IconBtn>
{/snippet}

{#snippet cell(key: string, row: TableRow)}
  {@const spell = held.get(row.id)}
  {#if spell}
    {#if key === 'name'}
      <span class="tome-stack">
        <a class="tome-title" href="{HOME}/{spell.id}">{spell.name}</a>
        <span class="tome-under">{getWhere(spell)}</span>
      </span>
    {:else if key === 'level'}
      {getSpellLevel(spell.level)}
    {:else if key === 'casting_time'}
      {spell.casting_time}{spell.is_ritual ? ' (R)' : ''}
    {:else if key === 'duration'}
      {spell.is_concentration ? 'Conc., ' : ''}{spell.duration}
    {:else}
      {String(spell[key as Column] ?? '')}
    {/if}
  {/if}
{/snippet}

{#snippet acts(row: TableRow)}
  {@const spell = held.get(row.id)}
  {#if spell}
    {@const open = inspected.includes(row.id)}
    <IconBtn
      title={open ? `Close ${spell.name}` : `Inspect ${spell.name}`}
      active={open}
      expanded={open}
      onclick={(event) => {
        event.stopPropagation()
        inspect(row.id)
      }}
    >
      <Glyph name={open ? 'minus' : 'add'} size="md" />
    </IconBtn>
  {/if}
{/snippet}

{#snippet expanded(row: TableRow)}
  {@const spell = held.get(row.id)}
  {#if spell}
    <SpellBlock {spell} />
  {/if}
{/snippet}

<Shell drawers title="Spells" width="full">
  {#snippet crown()}
    <PageHead
      title="Spells"
      count={`${shown.length} of ${spells.length}`}
      description="Your spells and those of the tables you sit at"
      {actions}
      {center}
      {tools}
    />
  {/snippet}

  {#if error}
    <p class="tome-alarm" role="alert">{error}</p>
  {/if}

  <section class="tome-roll" aria-label="Spells">
    {#if loading}
      <div class="dnd-loading" role="status" aria-label="Opening the spellbook"><span class="dnd-spinner"></span></div>
    {:else if spells.length === 0}
      <div class="dnd-empty">
        <span class="dnd-empty-mark"><Ornament name="tome" size="sm" tone="metal" /></span>
        <p class="tome-note">No spell is written here yet. Write one: keep it to yourself, give it to a table you run, or share it with every player.</p>
        <Button variant="ghost" size="sm" onclick={() => navigate(`${HOME}/new`)}>New spell</Button>
      </div>
    {:else if shown.length === 0}
      <div class="dnd-empty">
        <p class="tome-note">No spell answers to these filters.</p>
        <Button variant="ghost" size="sm" onclick={reset}>Reset all filters</Button>
      </div>
    {:else}
      <Table
        columns={LIST_COLUMNS}
        rows={listed}
        manualSort
        sortKey={sort.by}
        sortDir={sort.down ? 'desc' : 'asc'}
        onsort={(next) => sortBy(next.key as Column)}
        onrow={(row, event) => !(event.target as HTMLElement).closest('a') && show(row.id)}
        {cell}
        actions={acts}
        expandedRowKeys={new Set(inspected)}
        rowExpanded={expanded}
      />
    {/if}
  </section>
</Shell>

<style>
  .tome-note {
    margin: 0;
  }

  .tome-roll {
    display: grid;
    gap: var(--space-5);
    min-width: 0;
  }

  .tome-stack {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    min-width: 0;
    padding-block: var(--space-1);
  }

  .tome-levels {
    display: flex;
    flex: 1 1 100%;
    flex-wrap: wrap;
    gap: var(--space-2);
    min-width: 0;
  }

  .tome-title {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    text-decoration: none;
    overflow-wrap: anywhere;
  }

  .tome-title:hover {
    color: var(--metal-bright);
  }

  .tome-title:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .tome-under {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .tome-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }
</style>
