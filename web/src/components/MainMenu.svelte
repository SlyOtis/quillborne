<script lang="ts">
  import { isNpc, putProfilePreferences } from '$lib/api'
  import type { Owner } from '$lib/api/types'
  import type { Snippet } from 'svelte'
  import { navigate, currentRoute, resolvedRoute } from 'sly-svelte-location-router'
  import { getAll, getChildren, getRoots, isResourceKind, RESOURCES, type Resource, type ResourceKind } from '$lib/resources'
  import { user, userDetails, userProfile } from '$lib/stores/auth.store'
  import { currentCampaignId, userCampaigns } from '$lib/stores/campaign.store'
  import { currentCharacterId, userCharacters } from '$lib/stores/character.store'
  import Fold from '$components/ui/Fold.svelte'
  import Tree, { type TreeRow } from '$components/ui/Tree.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Button from '$components/ui/Button.svelte'
  import Glyph, { type GlyphName } from '$components/ui/Glyph.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import { actionBlocks, getAction, shortcuts } from '$lib/actions'
  import { postNotice, sheetViews, uiStore } from '$lib/stores/ui.store'

  let loading = $state(false)
  let error = $state<string | null>(null)
  const arrived = new URLSearchParams(location.search)
  let open = $state(arrived.get('folds')?.split(',').filter(Boolean) ?? ['characters', 'campaigns'])
  let reached = $state('')
  let hunt = $state('')

  type Tab = 'table' | 'scribe'
  const TABS: { value: Tab; label: string }[] = [
    { value: 'table', label: 'Table' },
    { value: 'scribe', label: 'Scribe' }
  ]
  const TAB_KEY = 'quillborne.menu.tab'
  const isTab = (held: string | null): held is Tab => TABS.some((one) => one.value === held)

  function readTab(): Tab {
    const named = arrived.get('menu')
    if (isTab(named)) return named
    try {
      const held = sessionStorage.getItem(TAB_KEY)
      return isTab(held) ? held : 'table'
    } catch {
      return 'table'
    }
  }

  let tab = $state<Tab>(readTab())

  function putQuery(changes: Record<string, string | null>) {
    const next = new URLSearchParams(location.search)
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value)
      else next.delete(key)
    }
    const search = next.toString()
    history.replaceState(history.state, '', `${location.pathname}${search ? `?${search}` : ''}`)
  }

  function pickTab(next: string) {
    if (!isTab(next)) return
    tab = next
    try {
      sessionStorage.setItem(TAB_KEY, next)
    } catch {}
    putQuery({ menu: next })
  }

  function stepTab(event: KeyboardEvent) {
    const by = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
    if (!by) return
    event.preventDefault()
    const at = TABS.findIndex((one) => one.value === tab)
    const next = TABS[(at + by + TABS.length) % TABS.length].value
    pickTab(next)
    document.getElementById(`menu-tab-${next}`)?.focus()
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
      : $userCampaigns[0]?.id ?? ''
  )

  const table = $derived($userCampaigns.find((one) => one.id === $currentCampaignId) ?? $userCampaigns[0] ?? null)
  const owner = $derived<Owner | null>(table ? { at: 'campaign', id: table.id } : null)
  const reader = $derived<Owner | null>($user ? { at: 'user', id: $user.user_id } : null)

  let more = $state<Record<string, Resource[]>>({})

  const mine = $derived($userCharacters.filter((entry) => entry.user_id === $user?.user_id && !isNpc(entry) && entry.owner_id === campaignId))
  const activeId = $derived($userProfile?.preferences?.active_characters?.[campaignId])
  const current = $derived(
    $userCharacters.find((one) => one.id === ($currentCharacterId ?? activeId ?? $userProfile?.preferences?.recent_characters?.[0])) ?? null
  )
  const searchKey = navigator.userAgent.includes('Mac') ? 'Cmd K' : 'Ctrl K'
  const name = $derived($userDetails?.display_name || $userProfile?.display_name || 'Adventurer')
  const initial = $derived(name.charAt(0).toUpperCase())

  $effect(() => {
    const at = owner
    const own = reader
    let live = true

    if (!own) {
      error = null
      loading = false
      return
    }

    loading = true
    error = null

    void (async () => {
      try {
        const [entries, loose] = await Promise.all([at ? getAll(at, 'entries') : [], getAll(own, 'entries')])
        if (!live) return
        more = { entries, loose }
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
    open = open.includes(id) ? open.filter((held) => held !== id) : [...open, id]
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

  const pages = $derived<TreeRow[]>(twigs(more.entries ?? [], 'entries', 'scroll'))
  const loose = $derived<TreeRow[]>(twigs(more.loose ?? [], 'entries', 'scroll'))

  function openPage(id: string) {
    navigate(`/main/scribe/${id}`)
  }

  function openCharacter(characterId: string) {
    navigate(`/main/character/${characterId}`)
  }

  const views = $derived(current && $sheetViews?.characterId === current.id ? $sheetViews.views : [])
  const viewOn = $derived(steps[0] === 'character' && steps[1] === current?.id ? (views.length > 0 ? steps[2] ?? 'sheet' : steps[1]) : '')

  function openView(id: string) {
    if (!current) return
    const view = views.find((one) => one.id === id)
    if (!view) return openCharacter(id)
    navigate(view.id === 'sheet' ? `/main/character/${current.id}` : `/main/character/${current.id}/${view.id}`)
  }

  function sheetOf(entry: (typeof $userCharacters)[number]): TreeRow {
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
    <div class="dnd-menu-tabs" role="tablist" aria-label="Navigator">
      {#each TABS as one (one.value)}
        <button
          type="button"
          role="tab"
          class="dnd-menu-tab"
          class:dnd-menu-tab-on={tab === one.value}
          id="menu-tab-{one.value}"
          aria-selected={tab === one.value}
          aria-controls="menu-panel-{one.value}"
          tabindex={tab === one.value ? 0 : -1}
          onclick={() => pickTab(one.value)}
          onkeydown={stepTab}
        >
          {one.label}
        </button>
      {/each}
    </div>
    <span class="dnd-menu-rail-acts">
      <IconBtn title="Open scribe" onclick={() => { navigate('/main/scribe'); pickTab('scribe') }}>
        <Glyph name="quill" size="sm" />
      </IconBtn>
    </span>
  </div>

  <div class="dnd-scroll dnd-menu-body" role="tabpanel" id="menu-panel-{tab}" aria-labelledby="menu-tab-{tab}">
    {#if error}
      <p class="dnd-menu-note" role="alert">{error}</p>
    {/if}

    {#if tab === 'table'}
      {#if current}
        <div class="dnd-menu-tree dnd-menu-entry">
          <Tree rows={[{ ...sheetOf(current), kids: views.map((one) => ({ id: one.id, title: one.label, glyph: one.glyph })) }]} on={viewOn} onopen={openView} />
        </div>
      {/if}
      {@render section('campaigns', 'Campaigns', $userCampaigns.length, tables)}
      <div class="dnd-menu-tree dnd-menu-entry">
        <Tree
          rows={[{ id: 'monsters', title: 'Monsters', glyph: 'claw' }]}
          on={steps[0] === 'monsters' ? 'monsters' : ''}
          onopen={() => navigate('/main/monsters')}
        />
      </div>
      <div class="dnd-menu-tree dnd-menu-entry">
        <Tree rows={[{ id: 'spells', title: 'Spells', glyph: 'sparkles' }]} on={steps[0] === 'spells' ? 'spells' : ''} onopen={() => navigate('/main/spells')} />
      </div>
      {#if mine.length > 1}
        {@render section('characters', 'Characters', mine.length, roster)}
      {/if}
      <div class="dnd-menu-tree dnd-menu-entry">
        <Tree rows={[{ id: 'items', title: 'Items', glyph: 'chest' }]} on={steps[0] === 'items' ? 'items' : ''} onopen={() => navigate('/main/items')} />
      </div>
    {:else}
      <SearchInput bind:value={hunt} placeholder="Search the pages..." variant="band" />
      <div class="dnd-menu-pages">
        {#if loading}
          <div class="dnd-loading"><span class="dnd-spinner"></span></div>
        {:else}
          {#if table}
            <div class="dnd-scroll dnd-menu-pages-tree">
              <Tree rows={pages} on={scribeOpen} search={hunt} onopen={openPage} />
            </div>
          {/if}
          <h3 class="dnd-label dnd-menu-pages-head">Your own</h3>
          <div class="dnd-scroll dnd-menu-pages-tree">
            <Tree rows={loose} on={scribeOpen} search={hunt} onopen={openPage} />
          </div>
        {/if}
      </div>
    {/if}
  </div>

  <footer class="dnd-menu-foot" aria-label="Actions">
    {#each $shortcuts as pin (pin.action)}
      {@const action = getAction(pin.action)}
      {#if action}
        <Button
          variant="plain"
          size="sm"
          title={$actionBlocks[action.id] ? `${action.title}: ${$actionBlocks[action.id]}` : pin.key ? `${action.title} (${pin.key})` : action.title}
          disabled={Boolean($actionBlocks[action.id])}
          onclick={action.run}
        >
          <Glyph name={action.glyph} size="sm" />
          <span class="dnd-menu-foot-word">{action.title}</span>
        </Button>
      {/if}
    {/each}
    <Button variant="plain" size="sm" title="Pin an action" onclick={() => uiStore.openSearchDialog()}>
      <Glyph name="add" size="sm" />
      <span class="dnd-menu-foot-word">Pin</span>
    </Button>
  </footer>

  <div class="dnd-menu-user">
    <a class="dnd-menu-user-link" href="/main/user" title="Your profile">
      <span class="dnd-menu-user-initial">{initial}</span>
      <span class="dnd-menu-user-lines">
        <span class="dnd-menu-user-name">{name}</span>
        <span class="dnd-menu-user-mail">{$user?.email ?? ''}</span>
      </span>
    </a>
    <button type="button" class="dnd-menu-search" title="Search {searchKey}" onclick={uiStore.toggleSearchDialog}>
      <Glyph name="search" size="sm" />
      <kbd class="dnd-menu-search-key">{searchKey}</kbd>
    </button>
    <span class="dnd-menu-user-bell"><Glyph name="bell" size="sm" /></span>
  </div>
</nav>

{#snippet section(id: string, title: string, count: number, body: Snippet)}
  <Fold {title} {count} variant="row" open={open.includes(id)} ontoggle={() => toggle(id)}>
    {@render body()}
  </Fold>
{/snippet}

{#snippet roster()}
  <div class="dnd-scroll dnd-menu-tree">
    <Tree rows={mine.map(sheetOf)} on={current?.id ?? ''} onopen={pickCharacter} />
  </div>
{/snippet}

{#snippet tables()}
  {#if $userCampaigns.length > 0}
    <div class="dnd-scroll dnd-menu-tree">
      <Tree
        rows={$userCampaigns.map((entry) => ({ id: entry.id, title: entry.name, mark: entry.dm_id === $user?.user_id ? 'DM' : '', kids: [] }))}
        on={steps[0] === 'campaign' ? (steps[1] ?? '') : ''}
        onopen={(id) => navigate(`/main/campaign/${id}`)}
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
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-3) var(--space-3) var(--space-2) var(--menu-pad);
  }

  .dnd-menu-tabs {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
  }

  .dnd-menu-tab {
    min-width: 0;
    min-height: 2rem;
    padding: var(--space-1) var(--space-3);
    border: none;
    border-radius: var(--radius-pill);
    background: transparent;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-menu-tab:hover {
    color: var(--ink);
  }

  .dnd-menu-tab-on,
  .dnd-menu-tab-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-menu-tab:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-menu-rail-acts {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .dnd-menu-body {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
    min-height: 0;
    padding-block: var(--space-2);
  }

  .dnd-menu-tree {
    max-height: calc(var(--menu-row) * var(--menu-rows));
    overflow-y: auto;
  }

  .dnd-menu-entry {
    padding: 0 var(--space-2);
  }

  .dnd-menu-pages {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--space-3);
    min-height: 0;
    padding: var(--space-3) var(--menu-pad);
  }

  .dnd-menu-pages-tree {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .dnd-menu-pages-head {
    margin: 0;
    padding-top: var(--space-3);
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

  .dnd-menu-search {
    position: relative;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: 2.25rem;
    block-size: 2.25rem;
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--ink-dim);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-menu-search:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
    color: var(--ink);
  }

  .dnd-menu-search:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-menu-search-key {
    position: absolute;
    inset-block-start: 88%;
    inset-inline-start: 50%;
    transform: translateX(-50%);
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    background: var(--ground-veil);
    font-family: var(--font-body);
    font-size: calc(var(--text-xs) * 0.8);
    font-weight: 500;
    line-height: 1.4;
    white-space: nowrap;
    pointer-events: none;
    color: var(--ink-faint);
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

  .dnd-menu-foot > :global(.dnd-button) {
    flex: 0 1 auto;
    min-width: 0;
  }

  .dnd-menu-foot-word {
    max-inline-size: calc(var(--menu-row) * 3);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
