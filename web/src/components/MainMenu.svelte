<script lang="ts">
  import Loader from '$components/ui/Loader.svelte'
  import { getCampaignId, getVehicles, isNpc, putProfilePreferences, getCampaignsQuery, getCharactersQuery } from '$lib/api'
  import type { Snippet } from 'svelte'
  import { navigate, currentRoute, resolvedRoute } from 'sly-svelte-location-router'
  import { getChildren, getEntryRoom, getRoots, isResourceKind, RESOURCES, type Resource, type ResourceKind } from '$lib/resources'
  import { user, userDetails, userProfile } from '$lib/stores/auth.store'
  import { currentCharacterId, getRecentCharacters } from '$lib/stores/character.store'
  import Fold from '$components/ui/Fold.svelte'
  import Menu, { type MenuGroup } from '$components/ui/Menu.svelte'
  import Tree, { type TreeRow } from '$components/ui/Tree.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Glyph, { ACTION_GLYPHS, type GlyphName } from '$components/ui/Glyph.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import PillTabs from '$components/ui/PillTabs.svelte'
  import { actionBlocks, getAction, shortcuts } from '$lib/actions'
  import { postNotice, sheetViews, uiStore } from '$lib/stores/ui.store'
  import { putQuery, query } from '$lib/navigation'

  const campaignList = getCampaignsQuery()
  const characterList = getCharactersQuery()

  let loading = $state(false)
  let error = $state<string | null>(null)
  let open = $state($query.get('folds')?.split(',').filter(Boolean) ?? ['characters', 'campaigns', 'pinned', 'recent', 'pages'])
  let reached = $state('')
  const hunt = $derived($query.get('menuSearch') ?? '')

  type Tab = 'table' | 'scribe'
  const TABS: { value: Tab; label: string; glyph: GlyphName }[] = [
    { value: 'table', label: 'Table', glyph: 'campaign' },
    { value: 'scribe', label: 'Scribe', glyph: 'quill' }
  ]
  const TAB_KEY = 'quillborne.menu.tab'
  const isTab = (held: string | null): held is Tab => TABS.some((one) => one.value === held)

  function readTab(): Tab {
    try {
      const held = sessionStorage.getItem(TAB_KEY)
      return isTab(held) ? held : 'table'
    } catch {
      return 'table'
    }
  }

  let held = $state<Tab>(readTab())
  const named = $derived($query.get('menu'))
  const tab = $derived(isTab(named) ? named : held)

  function pickTab(next: string, entry: 'push' | 'replace' = 'push') {
    if (!isTab(next)) return
    held = next
    try {
      sessionStorage.setItem(TAB_KEY, next)
    } catch {}
    putQuery({ menu: next }, entry)
  }

  const steps = $derived($resolvedRoute.path.split('/').filter(Boolean).slice(1))
  const asked = $derived(steps[0] === 'campaign' ? steps[2] ?? '' : steps[0] ?? '')

  const here = $derived(
    steps[0] === 'character' ? 'characters' : isResourceKind(asked) ? asked : 'campaigns'
  )

  const scribeOpen = $derived(steps[0] === 'scribe' ? steps[1] ?? '' : '')

  $effect(() => {
    if (here === reached) return
    reached = here
    if (!open.includes(here)) open = [...open, here]
  })

  const campaignId = $derived(
    $currentRoute.path.startsWith('/main/campaign/')
      ? $currentRoute.params.id ?? ''
      : campaignList.data.value[0]?.id ?? ''
  )

  let scribed = $state<Resource[]>([])
  let kept = $state<Resource[]>([])
  const PINNED_KEY = 'quillborne.menu.pinned'
  const RECENT_KEY = 'quillborne.menu.recent'
  const HIDDEN_KEY = 'quillborne.menu.hidden'
  const COUNTS_KEY = 'quillborne.menu.counts'
  const SORT_KEY = 'quillborne.menu.sort'
  const TUNED = ['campaigns', 'characters', 'pinned', 'recent', 'pages']
  const SIZED = ['campaigns', 'characters', 'pinned', 'recent']
  const ENTRIES: Record<string, { id: string; title: string }[]> = {
    table: [
      { id: 'campaigns', title: 'Campaigns' },
      { id: 'characters', title: 'Characters' },
      { id: 'roll', title: 'All characters' },
      { id: 'player', title: 'Player' },
      { id: 'monsters', title: 'Monsters' },
      { id: 'bestiary', title: 'Bestiary' },
      { id: 'spells', title: 'Spells' },
      { id: 'items', title: 'Items' },
      { id: 'vehicles', title: 'Vehicles' }
    ],
    scribe: [
      { id: 'pinned', title: 'Pinned' },
      { id: 'recent', title: 'Most recent' },
      { id: 'pages', title: '' },
      { id: 'changelog', title: 'What is new' }
    ]
  }
  const SORTS = [
    { value: 'az', label: 'Sort A to Z' },
    { value: 'za', label: 'Sort Z to A' },
    { value: 'new', label: 'Newest first' }
  ]

  function readIds(key: string): string[] {
    try {
      const held: unknown = JSON.parse(localStorage.getItem(key) ?? '[]')
      return Array.isArray(held) ? held.filter((one): one is string => typeof one === 'string') : []
    } catch {
      return []
    }
  }

  function putIds(key: string, ids: string[]) {
    try {
      localStorage.setItem(key, JSON.stringify(ids))
    } catch {}
  }

  let pinned = $state(readIds(PINNED_KEY))
  let recent = $state(readIds(RECENT_KEY))
  let hidden = $state(readIds(HIDDEN_KEY))
  let counts = $state<Record<string, number>>(readCounts())
  let sort = $state(readSort())

  function readSort() {
    try {
      return localStorage.getItem(SORT_KEY) ?? 'az'
    } catch {
      return 'az'
    }
  }

  function readCounts(): Record<string, number> {
    try {
      const held = JSON.parse(localStorage.getItem(COUNTS_KEY) ?? '{}')
      return held && typeof held === 'object' ? held : {}
    } catch {
      return {}
    }
  }

  function getTotal(id: string) {
    if (id === 'pinned') return pinned.length
    if (id === 'recent') return recent.length
    if (id === 'campaigns') return campaignList.data.value.length
    return mine.length
  }

  function getStep(id: string) {
    const max = Math.max(1, getTotal(id))
    return { at: Math.min(counts[id] ?? (id === 'recent' ? 5 : max), max), min: 1, max }
  }

  function getSectionActs(id: string): MenuGroup[] {
    const sized = SIZED.includes(id) ? [{ value: 'size', label: 'Items shown', step: getStep(id) }] : []
    return [{ title: '', items: [{ value: 'hide', label: hidden.includes(id) ? 'Show this section' : 'Hide this section' }, ...sized] }]
  }

  function pickSectionAct(id: string, value: string, step?: number) {
    if (value === 'hide') {
      hidden = hidden.includes(id) ? hidden.filter((held) => held !== id) : [...hidden, id]
      putIds(HIDDEN_KEY, hidden)
      return
    }
    if (step === undefined) return
    counts = { ...counts, [id]: step }
    try {
      localStorage.setItem(COUNTS_KEY, JSON.stringify(counts))
    } catch {}
  }

  function getTabActs(): MenuGroup[] {
    const entries = ENTRIES[tab] ?? []
    const shown = { title: '', items: entries.map((one) => ({ value: one.id, label: one.title || pagesTitle, on: !hidden.includes(one.id), step: SIZED.includes(one.id) ? getStep(one.id) : undefined })).concat([{ value: 'fold-others', label: 'Close other groups when one opens', on: foldOthers, step: undefined }]) }
    const ordered = tab === 'scribe' ? [{ title: 'Order', items: SORTS.map((one) => ({ value: `sort|${one.value}`, label: one.label })) }] : []
    return [shown, ...ordered]
  }

  async function putFoldOthers(next: boolean) {
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, fold_others: next } } : profile))
    try {
      await putProfilePreferences({ ...$userProfile?.preferences, fold_others: next })
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }

  function pickTabAct(value: string, step?: number) {
    if (value === 'fold-others') {
      void putFoldOthers(!foldOthers)
      return
    }
    if (!value.startsWith('sort|')) {
      pickSectionAct(value, step === undefined ? 'hide' : 'size', step)
      return
    }
    sort = value.slice('sort|'.length)
    try {
      localStorage.setItem(SORT_KEY, sort)
    } catch {}
  }

  function getSorted(rows: Resource[]) {
    if (sort === 'new') return [...rows].sort((a, b) => (b.created_at ?? '').localeCompare(a.created_at ?? ''))
    const named = [...rows].sort((a, b) => a.title.localeCompare(b.title))
    return sort === 'za' ? named.reverse() : named
  }

  const mine = $derived(characterList.data.value.filter((entry) => entry.user_id === $user?.user_id && !isNpc(entry) && entry.owner_id === campaignId))
  const activeId = $derived($userProfile?.preferences?.active_characters?.[campaignId])
  const foldOthers = $derived($userProfile?.preferences?.fold_others === true)
  const current = $derived(
    characterList.data.value.find((one) => one.id === ($currentCharacterId ?? activeId ?? $userProfile?.preferences?.recent_characters?.[0])) ?? null
  )
  const name = $derived($userDetails?.display_name || $userProfile?.display_name || 'Adventurer')
  const initial = $derived(name.charAt(0).toUpperCase())

  $effect(() => {
    const reader = $user
    const room = campaignId
    let live = true

    if (!reader) {
      error = null
      loading = false
      return
    }

    loading = true
    error = null

    void (async () => {
      try {
        const [all, held] = await Promise.all([getEntryRoom(), room ? getEntryRoom(room) : null])
        if (!live) return
        scribed = all.filter((one) => !one.group)
        kept = (held ?? all).filter((one) => !one.group)
      } catch (reason) {
        if (!live) return
        error = reason instanceof Error ? reason.message : String(reason)
      } finally {
        if (live) loading = false
      }
    })()

    return () => {
      live = false
    }
  })

  function toggle(id: string) {
    open = open.includes(id) ? open.filter((held) => held !== id) : [...(foldOthers ? [] : open), id]
    putQuery({ folds: open.join(',') || null })
  }

  function twigs(rows: Resource[], kind: ResourceKind, glyph?: GlyphName): TreeRow[] {
    const limb = (row: Resource): TreeRow => ({
      id: row.id,
      title: row.title,
      mark: RESOURCES[kind].mark(row),
      glyph,
      kids: getChildren(rows, row.id).map(limb)
    })
    return getRoots(rows).map(limb)
  }

  const pages = $derived<TreeRow[]>(twigs(getSorted(kept), 'entries', 'scroll'))
  const shownCampaigns = $derived(campaignList.data.value.slice(0, counts.campaigns ?? campaignList.data.value.length))
  const shownMine = $derived(mine.slice(0, counts.characters ?? mine.length))
  const pagesTitle = $derived(campaignList.data.value.find((one) => one.id === campaignId)?.name ?? 'All you reach')

  $effect(() => {
    const id = scribeOpen
    if (!id || recent[0] === id) return
    recent = getRecentCharacters(recent, id)
    putIds(RECENT_KEY, recent)
  })

  function putPinned(id: string) {
    pinned = pinned.includes(id) ? pinned.filter((held) => held !== id) : [id, ...pinned]
    putIds(PINNED_KEY, pinned)
  }

  function leaves(ids: string[]): TreeRow[] {
    return ids.flatMap((id) => {
      const row = scribed.find((one) => one.id === id)
      return row ? [{ id: row.id, title: row.title, mark: RESOURCES.entries.mark(row), glyph: 'scroll' as const, kids: [] }] : []
    })
  }

  const pinnedRows = $derived(leaves(pinned).slice(0, counts.pinned ?? pinned.length))
  const recentRows = $derived(leaves(recent).slice(0, counts.recent ?? 5))

  function openPage(id: string) {
    navigate(`/main/scribe/${id}`)
  }

  function getPageActs(row: TreeRow) {
    return [{ title: '', items: [{ value: 'open', label: 'Open' }, { value: 'pin', label: pinned.includes(row.id) ? 'Unpin' : 'Pin' }] }]
  }

  function pickPageAct(value: string, row: TreeRow) {
    if (value === 'pin') putPinned(row.id)
    else openPage(row.id)
  }

  function openCharacter(characterId: string) {
    navigate(`/main/character/${characterId}`)
  }

  const views = $derived(current && $sheetViews?.characterId === current.id ? $sheetViews.views : [])
  let docked = $state(false)

  $effect(() => {
    const room = current && $userProfile ? getCampaignId(current, $userProfile) : null
    if (!room) {
      docked = false
      return
    }
    let live = true
    getVehicles(room)
      .then((vessels) => {
        if (live) docked = (vessels ?? []).length > 0
      })
      .catch(() => {
        if (live) docked = false
      })
    return () => (live = false)
  })

  const sheetRows = $derived<TreeRow[]>(
    current
      ? [
          sheetOf(current),
          ...(views.length > 0
            ? views.filter((one) => one.id !== 'sheet').map((one) => ({ id: one.id, title: one.label, glyph: one.glyph }))
            : docked
              ? [{ id: 'dock', title: 'Dock', glyph: 'anchor' as const }]
              : [])
        ]
      : []
  )
  const viewOn = $derived(steps[0] === 'character' && steps[1] === current?.id ? steps[2] ?? current.id : '')

  function openView(id: string) {
    if (!current) return
    const view = views.find((one) => one.id === id)
    if (!view) return id === 'dock' ? navigate(`/main/character/${current.id}/dock`) : openCharacter(id)
    navigate(view.id === 'sheet' ? `/main/character/${current.id}` : `/main/character/${current.id}/${view.id}`)
  }

  function sheetOf(entry: (typeof characterList.data.value)[number]): TreeRow {
    return {
      id: entry.id,
      title: entry.metadata.name,
      mark: `Lv ${entry.metadata.level} ${entry.metadata.race} ${entry.metadata.class}`,
      glyph: 'character',
      kids: []
    }
  }

  async function pickCharacter(characterId: string) {
    const held = $userProfile?.preferences
    if (held && campaignId) {
      const active_characters = { ...(held.active_characters ?? {}), [campaignId]: characterId }
      userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, active_characters } } : profile))
      try {
        await putProfilePreferences({ ...held, active_characters })
      } catch (reason) {
        postNotice(reason instanceof Error ? reason.message : String(reason))
      }
    }
    openCharacter(characterId)
  }
</script>

<nav class="dnd-menu" aria-label="Campaign navigator">
  <div class="dnd-menu-rail">
    <PillTabs value={tab} options={TABS} name="menu" onchange={pickTab} />
    <span class="dnd-menu-rail-acts">
      <Menu label="Settings for {tab === 'table' ? 'the table' : 'the scribe'}" glyph="gear" groups={getTabActs()} onpick={pickTabAct} />
      <span class="dnd-menu-close"><IconBtn title="Close the menu" onclick={uiStore.toggleMenu}><Glyph name="close" /></IconBtn></span>
    </span>
  </div>

  <div class="dnd-scroll dnd-menu-body" role="tabpanel" id="menu-panel-{tab}" aria-labelledby="menu-tab-{tab}">
    {#if error}
      <p class="dnd-menu-note" role="alert">{error}</p>
    {/if}

    {#if tab === 'table'}
      {#if current}
        <div class="dnd-menu-tree">
          <Tree rows={sheetRows} single={foldOthers} on={viewOn} onopen={openView} />
        </div>
      {/if}
      {@render section('campaigns', 'Campaigns', shownCampaigns.length, tables)}
      {#if mine.length > 1}
        {@render section('characters', 'Characters', shownMine.length, roster)}
      {/if}
      <p class="dnd-label dnd-menu-divide">Content</p>
      {#if !hidden.includes('roll')}
        <Fold title="Characters" glyph="character" variant="row" ontoggle={() => navigate('/main#characters')} />
      {/if}
      {#if !hidden.includes('player') && $user}
        <Fold title="Player" glyph="user" variant="row" on={steps[0] === 'player' && steps[1] === $user.user_id} ontoggle={() => navigate(`/main/player/${$user?.user_id}`)} />
      {/if}
      {#if !hidden.includes('monsters')}
        <Fold title="Monsters" glyph="claw" variant="row" on={steps[0] === 'monsters'} ontoggle={() => navigate('/main/monsters')} />
      {/if}
      {#if !hidden.includes('bestiary')}
        <Fold title="Bestiary" glyph="bestiary" variant="row" on={steps[0] === 'bestiary'} ontoggle={() => navigate('/main/bestiary')} />
      {/if}
      {#if !hidden.includes('spells')}
        <Fold title="Spells" glyph="sparkles" variant="row" on={steps[0] === 'spells'} ontoggle={() => navigate('/main/spells')} />
      {/if}
      {#if !hidden.includes('items')}
        <Fold title="Items" glyph="chest" variant="row" on={steps[0] === 'items'} ontoggle={() => navigate('/main/items')} />
      {/if}
      {#if !hidden.includes('vehicles')}
        <Fold title="Vehicles" glyph="anchor" variant="row" on={steps[0] === 'vehicles'} ontoggle={() => navigate('/main/vehicles')} />
      {/if}
    {:else}
      <SearchInput value={hunt} placeholder="Search the pages..." variant="band" onsearch={(next) => putQuery({ menuSearch: next || null })} />
      {#if loading}
        <Loader />
      {:else}
        {@render section('pinned', 'Pinned', pinnedRows.length, pinnedTree)}
        {@render section('recent', 'Most recent', recentRows.length, recentTree)}
        {@render section('pages', pagesTitle, kept.length, pagesTree)}
      {/if}
      {#if !hidden.includes('changelog')}
        <div class="dnd-menu-tree dnd-menu-last">
          <Tree rows={[{ id: 'changelog', title: 'What is new', glyph: 'newspaper' }]} on={steps[0] === 'changelog' ? 'changelog' : ''} onopen={() => navigate('/main/changelog')} />
        </div>
      {/if}
    {/if}
  </div>

  <footer class="dnd-menu-foot" aria-label="Actions">
    {#each $shortcuts as pin (pin.action)}
      {@const action = getAction(pin.action)}
      {#if action}
        <IconBtn
          title={$actionBlocks[action.id] ? `${action.title}: ${$actionBlocks[action.id]}` : pin.key ? `${action.title} (${pin.key})` : action.title}
          disabled={Boolean($actionBlocks[action.id])}
          onclick={action.run}
        >
          <Glyph name={action.glyph} />
        </IconBtn>
      {/if}
    {/each}
    <IconBtn title="Pin an action" onclick={() => uiStore.openSearchDialog()}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
  </footer>

  <div class="dnd-menu-user">
    <a class="dnd-menu-user-link" href="/main/user" title="Your profile">
      <span class="dnd-menu-user-initial">{initial}</span>
      <span class="dnd-menu-user-lines">
        <span class="dnd-menu-user-name">{name}</span>
        <span class="dnd-menu-user-mail">{$user?.email ?? ''}</span>
      </span>
    </a>
    <span class="dnd-menu-user-bell"><Glyph name="bell" /></span>
  </div>
</nav>

{#snippet section(id: string, title: string, count: number, body: Snippet)}
  <Fold
    {title}
    {count}
    variant="row"
    empty={count === 0 || hidden.includes(id)}
    open={open.includes(id)}
    ontoggle={() => toggle(id)}
    menu={TUNED.includes(id) ? getSectionActs(id) : undefined}
    onact={(value, step) => pickSectionAct(id, value, step)}
  >
    {@render body()}
  </Fold>
{/snippet}

{#snippet pinnedTree()}
  <Tree rows={pinnedRows} single={foldOthers} on={scribeOpen} search={hunt} acts={getPageActs} onact={pickPageAct} onopen={openPage} />
{/snippet}

{#snippet recentTree()}
  <Tree rows={recentRows} single={foldOthers} on={scribeOpen} search={hunt} acts={getPageActs} onact={pickPageAct} onopen={openPage} />
{/snippet}

{#snippet pagesTree()}
  <Tree rows={pages} single={foldOthers} on={scribeOpen} search={hunt} acts={getPageActs} onact={pickPageAct} onopen={openPage} />
{/snippet}

{#snippet roster()}
  <div class="dnd-scroll dnd-menu-tree">
    <Tree rows={shownMine.map(sheetOf)} single={foldOthers} on={current?.id ?? ''} onopen={pickCharacter} />
  </div>
{/snippet}

{#snippet tables()}
  {#if campaignList.data.value.length > 0}
    <div class="dnd-scroll dnd-menu-tree">
      <Tree
        rows={shownCampaigns.map((entry) => ({ id: entry.id, title: entry.name, mark: entry.dm_id === $user?.user_id ? 'DM' : '', kids: entry.id === campaignId ? [{ id: `vehicles|${entry.id}`, title: 'Vehicles', glyph: 'anchor' as const }] : [] }))}
        on={steps[0] === 'campaign' ? (steps[2] === 'vehicles' ? `vehicles|${steps[1]}` : steps[1] ?? '') : ''}
        onopen={(id) => navigate(id.startsWith('vehicles|') ? `/main/campaign/${id.slice('vehicles|'.length)}/vehicles` : `/main/campaign/${id}`)}
      />
    </div>
  {/if}
{/snippet}

<style>
  .dnd-menu {
    --menu-row: 2.6rem;
    --menu-rows: 5;
    --menu-pad: var(--space-4);
    --menu-hair: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);

    display: grid;
    grid-template-rows: auto minmax(0, 1fr) auto auto;
    height: 100%;
    min-width: 0;
    overflow: hidden;
    color: var(--ink);
  }

  .dnd-menu-rail {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: stretch;
    min-width: 0;
  }

  .dnd-menu-rail-acts {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-inline-end: var(--space-3);
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--metal) 45%, transparent);
  }

  .dnd-menu-body {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
    min-height: 0;
    padding: var(--space-2) var(--space-2) 0;
  }

  .dnd-menu-close {
    display: none;
  }

  @media (max-width: 860px) {
    .dnd-menu-close {
      display: flex;
    }
  }

  .dnd-menu-divide {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-3) 0 var(--space-1);
    padding-inline-start: var(--space-2);
  }

  .dnd-menu-divide::after {
    content: '';
    flex: 1;
    block-size: var(--border-hair);
    background: color-mix(in srgb, var(--metal) 35%, transparent);
  }

  .dnd-menu-tree {
    max-height: calc(var(--menu-row) * var(--menu-rows));
    overflow-y: auto;
  }

  .dnd-menu-last {
    flex: none;
    margin-block-start: auto;
  }

  .dnd-menu-note {
    margin: var(--space-2) var(--menu-pad);
    padding: var(--space-3);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    color: var(--ink-dim);
    font-size: var(--text-sm);
    line-height: 1.45;
  }

  .dnd-menu-foot {
    display: flex;
    flex-wrap: nowrap;
    justify-content: flex-start;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-2);
    border-top: var(--menu-hair);
  }

  .dnd-menu-user {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-3) var(--space-3) var(--space-3) var(--menu-pad);
    border-top: var(--menu-hair);
    color: var(--ink);
  }

  .dnd-menu-user-link {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    border-radius: var(--radius-pill);
    color: inherit;
    text-decoration: none;
  }

  .dnd-menu-user-link:hover .dnd-menu-user-name {
    color: var(--metal-bright);
  }

  .dnd-menu-user-link:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-menu-user-initial {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: var(--size-face);
    block-size: var(--size-face);
    border-radius: var(--radius-pill);
    background: var(--ground-lift);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-weight: 600;
    color: var(--metal-bright);
  }

  .dnd-menu-user-bell {
    display: flex;
    flex: none;
    padding: var(--space-1);
    color: var(--ink-faint);
  }

  .dnd-menu-user-lines {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    line-height: 1.25;
  }

  .dnd-menu-user-name,
  .dnd-menu-user-mail {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-menu-user-name {
    font-size: var(--text-sm);
    font-weight: 600;
    transition: color var(--speed) var(--ease);
  }

  .dnd-menu-user-mail {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }
</style>
