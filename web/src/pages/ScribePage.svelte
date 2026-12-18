<script lang="ts" module>
  import { getContext, setContext } from 'svelte'
  import type { Campaign, Owner } from '$lib/api/types'
  import type { MarBlockMention } from '@nimling/marblocks/core'
  import type { Resource } from '$lib/resources'
  import type { TreeRow } from '$components/ui/Tree.svelte'
  import type { TableColumn } from '$components/ui/Table.svelte'
  import type { FileGroupBy } from '$components/ui/FileExplorer.svelte'

  export type View = 'grid' | 'tree' | 'list'
  export type Mode = 'edit' | 'read'

  export type Scribe = {
    table: { readonly pages: Resource[]; readonly loading: boolean; saving: boolean }
    readonly campaign: Campaign | null
    readonly owner: Owner | null
    readonly open: Resource | null
    readonly inside: Resource | null
    readonly mode: Mode
    readonly view: View
    readonly shown: Resource[]
    readonly roots: Resource[]
    readonly rows: TreeRow[]
    readonly columns: TableColumn[]
    readonly groupBy: FileGroupBy
    show: (id: string, mode?: Mode) => void
    enter: (id: string) => void
    postPage: (parentId?: string | null) => Promise<void>
    putPage: (held: Resource) => void
    share: (one: Resource) => void
    countKids: (one: Resource) => number
    parentOf: (one: Resource) => Resource | null
    written: (one: Resource) => string
    loreOf: (one: Resource) => string
    seek: (query: string) => Promise<MarBlockMention[]>
    follow: (mention: { id: string }) => void
  }

  const KEY = Symbol('scribe')

  export function getScribe(): Scribe {
    return getContext<Scribe>(KEY)
  }

  let held: { key: string; table: Resource[]; own: Resource[] } = { key: '', table: [], own: [] }
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import { navigate, resolvedRoute, Router, type Routes } from 'sly-svelte-location-router'
  import { getSlug, putQuery, query } from '$lib/navigation'
  import { getDateText } from '$lib/dates'
  import { assetBannerUrl, deleteObjectAsset, getAssets, getCampaignId, getCampaignMaps, getCampaigns, getObjectAssets, getResource, IMAGE_TYPE_BANNER, postFile, postObjectAsset, putAsset } from '$lib/api'
  import type { AccessClaim } from '$lib/api/generated_auth'
  import { getGuard, getRouteSteps } from '$lib/guard'
  import type { CampaignMap, ObjectAsset } from '$lib/api/types'
  import type { MarMediaAsset } from '@nimling/marblocks/core'
  import { getAll, getChildren, getRoots, getTrail, postOne, putOne } from '$lib/resources'
  import { currentCampaignId, userCampaigns } from '$lib/stores/campaign.store'
  import { user, userProfile } from '$lib/stores/auth.store'
  import { postNotice } from '$lib/stores/ui.store'
  import Shell, { type Crumb } from '$components/ui/Shell.svelte'
  import PageHead from '$components/ui/PageHead.svelte'
  import PageTab, { type PageTabItem } from '$components/ui/PageTab.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'
  import MediaDialog from '$components/MediaDialog.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import ToggleGroup from '$components/ui/ToggleGroup.svelte'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import ResourceAccess from '$components/campaign/ResourceAccess.svelte'

  const HOME = '/main/scribe'
  const CRUMB_SCRIBE = 'scribe'
  const GROUPS: FileGroupBy[] = ['kind', 'type', 'modified', 'name', 'tag']
  const ORDERS: DropdownOption[] = [
    { value: 'title', label: 'Name' },
    { value: 'written', label: 'Written' }
  ]
  const TREE_COLUMNS: TableColumn[] = [
    { key: 'title', label: 'Title', width: 'minmax(10em, 4fr)', sortable: true },
    { key: 'tags', label: 'Tags', width: 'minmax(6em, 2fr)', kind: 'tags' },
    { key: 'written', label: 'Written', width: 'minmax(6em, 1fr)', sortable: true }
  ]
  const LIST_COLUMNS: TableColumn[] = [
    { key: 'title', label: 'Title', width: 'minmax(10em, 4fr)', sortable: true },
    { key: 'tags', label: 'Tags', width: 'minmax(6em, 2fr)', kind: 'tags', sortable: true },
    { key: 'under', label: 'Under', width: 'minmax(6em, 2fr)', sortable: true },
    { key: 'written', label: 'Written', width: 'minmax(6em, 1fr)', sortable: true },
    { key: 'actions', label: '' }
  ]

  function guardPage(verb: 'read' | 'write'): Promise<string | null> {
    const id = getRouteSteps()[2] ?? ''
    return getGuard(`resource/${id}`, () => getResource<{ id: string; access?: AccessClaim }>(id, true), verb, `${HOME}/${id}`)
  }

  const routes: Routes = {
    '/': { name: 'scribe-pages', component: () => import('./scribe/ScribeListPage.svelte') },
    '/:page': { name: 'scribe-page', component: () => import('./scribe/ScribeEntryPage.svelte'), guard: () => guardPage('read') },
    '/:page/edit': { name: 'scribe-page-edit', component: () => import('./scribe/ScribeEntryPage.svelte'), guard: () => guardPage('write') }
  }

  let ready = $state(false)
  const campaign = $derived($userCampaigns.find((one) => one.id === $currentCampaignId) ?? $userCampaigns[0] ?? null)
  const player = $derived($query.get('player') ?? '')
  const reader = $derived<Owner | null>(ready && $user ? { at: 'user', id: player || $user.user_id } : null)

  const steps = $derived($resolvedRoute.path.startsWith(`${HOME}/`) ? $resolvedRoute.path.split('/').filter(Boolean).slice(2) : [])
  const openId = $derived(steps[0] ?? '')
  const mode = $derived<Mode>(steps[1] === 'edit' ? 'edit' : 'read')
  const view = $derived<View>($query.get('layout') === 'tree' || $query.get('layout') === 'list' ? ($query.get('layout') as View) : 'grid')
  const order = $derived($query.get('sort') === 'written' ? 'written' : 'title')
  const descending = $derived($query.get('direction') === 'descending')
  const groupBy = $derived<FileGroupBy>(GROUPS.find((one) => one === $query.get('group')) ?? 'none')
  const hidden = $derived(($query.get('hide') ?? '').split(',').filter(Boolean))
  const columns = $derived((view === 'tree' ? TREE_COLUMNS : LIST_COLUMNS).filter((column) => column.key === 'title' || !hidden.includes(column.key)))
  const columnOptions = $derived<DropdownOption[]>(
    (view === 'tree' ? TREE_COLUMNS : LIST_COLUMNS).filter((column) => column.key !== 'actions').map((column) => ({ value: column.key, label: column.label, disabled: column.key === 'title' }))
  )
  const picked = $derived(($query.get('tags') ?? '').split(',').filter(Boolean))
  const inId = $derived($query.get('folder') ?? '')

  const rolls = $state({ table: held.table, own: held.own })
  let loading = $state(held.key === '')
  let saving = $state(false)
  let sharingId = $state('')
  const own = $derived(openId ? rolls.own.some((one) => one.id === openId) : !campaign || Boolean(player) || $query.get('owner') === 'mine')
  const owner = $derived<Owner | null>(own ? reader : ready && campaign ? { at: 'campaign', id: campaign.id } : null)
  const table: Scribe['table'] = {
    get pages() {
      return own ? rolls.own : rolls.table
    },
    get loading() {
      return loading
    },
    get saving() {
      return saving
    },
    set saving(next) {
      saving = next
    }
  }
  const sharing = $derived(table.pages.find((one) => one.id === sharingId) ?? null)
  const hunt = $derived($query.get('q') ?? '')
  let loadedFor = ''

  function show(id: string, next: Mode = 'read', tab: string | null = null) {
    const path = id ? `${HOME}/${id}${next === 'edit' ? '/edit' : ''}` : HOME
    if (path === $resolvedRoute.path && tab === $query.get('tab')) return
    const search = new URLSearchParams($query)
    if (tab) search.set('tab', tab)
    else search.delete('tab')
    if (own && campaign) search.set('owner', 'mine')
    else search.delete('owner')
    navigate(`${path}${search.size > 0 ? `?${search.toString()}` : ''}`)
  }

  function openTab(id: string) {
    if (!strip) return
    const one = strip.kids.find((kid) => kid.id === id)
    const tab = one ? getSlug(one.title) : null
    if (page?.id === strip.main.id) putQuery({ tab }, 'push')
    else show(strip.main.id, mode, tab)
  }

  function addTab(choice?: string) {
    if (!strip) return
    void postPage(choice === 'linked' ? null : strip.main.id)
  }

  function seekPages(text: string) {
    putQuery({ q: text || null })
  }

  const page = $derived(table.pages.find((one) => one.id === openId) ?? null)
  const strip = $derived.by(() => {
    if (!page) return null
    const kids = sort(getChildren(table.pages, page.id))
    if (kids.length > 0) return { main: page, kids }
    const above = parentOf(page)
    return above ? { main: above, kids: sort(getChildren(table.pages, above.id)) } : null
  })
  const tabbed = $derived(strip?.kids.find((one) => getSlug(one.title) === $query.get('tab')) ?? null)
  const open = $derived(tabbed ?? page)
  const inside = $derived(table.pages.find((one) => one.id === inId) ?? null)
  const trail = $derived(open ? getTrail(table.pages, open.id).filter((step) => step.id !== open.id) : [])
  const wanted = $derived(hunt.trim().toLowerCase())
  const sifting = $derived(Boolean(wanted) || picked.length > 0)
  const allTags = $derived([...new Set(table.pages.flatMap((one) => one.tags))].sort())
  const groupings = $derived<DropdownOption[]>([
    { value: 'none', label: 'No grouping' },
    { value: 'kind', label: 'Kind' },
    { value: 'type', label: 'Type' },
    { value: 'modified', label: 'Modified' },
    { value: 'name', label: 'Name' },
    ...(allTags.length > 0 ? [{ value: 'tag', label: 'Tag' }] : [])
  ])
  const shown = $derived(sort(table.pages.filter(keep)))
  const roots = $derived(sifting ? shown : sort(inside ? getChildren(table.pages, inside.id) : getRoots(table.pages)))
  const rows = $derived(roots.map(limb))

  const crumbs = $derived<Crumb[]>([
    ...(open || inside ? [{ id: CRUMB_SCRIBE, title: 'Scribe' }, { id: '', title: campaign && !own ? campaign.name : 'Your own' }] : []),
    ...(open ? trail : inside ? getTrail(table.pages, inside.id) : []).map((step) => ({ id: step.id, title: step.title }))
  ])

  const tabs = $derived<PageTabItem[]>(
    strip ? [{ id: strip.main.id, label: 'Main' }, ...strip.kids.map((one) => ({ id: one.id, label: one.title }))] : []
  )

  function keep(one: Resource): boolean {
    return one.title.toLowerCase().includes(wanted) && picked.every((tag) => one.tags.includes(tag))
  }

  function sort(pages: Resource[]): Resource[] {
    return [...pages].sort((a, b) => {
      const value =
        order === 'title'
          ? a.title.localeCompare(b.title)
          : String(a.created_at ?? '').localeCompare(String(b.created_at ?? ''))
      return descending ? -value : value
    })
  }

  function limb(row: Resource): TreeRow {
    const kids = sifting ? [] : sort(getChildren(table.pages, row.id)).map(limb)
    return {
      id: row.id,
      title: row.title,
      mark: kids.length > 0 ? String(kids.length) : undefined,
      glyph: 'scroll',
      kids,
      tags: row.tags,
      under: parentOf(row)?.title ?? '',
      written: written(row)
    }
  }

  function countKids(one: Resource): number {
    return getChildren(table.pages, one.id).length
  }

  function parentOf(one: Resource): Resource | null {
    return table.pages.find((other) => other.id === one.parent_id) ?? null
  }

  function written(one: Resource): string {
    return one.created_at ? getDateText(one.created_at) : ''
  }

  function loreOf(one: Resource): string {
    return `${campaign && getCampaignId(one, $userProfile) ? `/main/campaign/${campaign.id}` : '/main'}/entries/${one.id}`
  }

  function putPage(next: Resource) {
    rolls.table = rolls.table.map((one) => (one.id === next.id ? next : one))
    rolls.own = rolls.own.map((one) => (one.id === next.id ? next : one))
    held = { ...held, table: rolls.table, own: rolls.own }
  }

  function share(one: Resource) {
    sharingId = one.id
  }

  function enter(id: string) {
    putQuery({ folder: id || null }, 'push')
  }

  function openCrumb(id: string) {
    if (id === '') {
      navigate(campaign && !own ? `/main/campaign/${campaign.id}` : '/main')
      return
    }
    if (!open) {
      enter(id === CRUMB_SCRIBE ? '' : id)
      return
    }
    show(id === CRUMB_SCRIBE ? '' : id)
  }

  async function getTable() {
    try {
      if ($userCampaigns.length === 0) userCampaigns.set(await getCampaigns())
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    } finally {
      ready = true
    }
  }

  async function getPages() {
    if (!reader) return
    const key = `${campaign?.id ?? ''}/${reader.id}`
    if (key === loadedFor) return
    loadedFor = key
    if (held.key === key) {
      rolls.table = held.table
      rolls.own = held.own
      loading = false
    } else {
      loading = true
    }
    try {
      const [pages, loose] = await Promise.all([campaign ? getAll({ at: 'campaign', id: campaign.id }, 'entries') : [], getAll(reader, 'entries')])
      held = { key, table: pages, own: loose }
      rolls.table = pages
      rolls.own = loose
      if (openId && ![...pages, ...loose].some((one) => one.id === openId)) show('')
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    } finally {
      loading = false
    }
  }

  $effect(() => {
    void getPages()
  })

  async function postPage(parentId: string | null = open?.id ?? inside?.id ?? null) {
    if (!owner) return
    try {
      const id = await postOne(owner, 'entries', { title: 'Untitled', content: '', parent_id: parentId })
      loadedFor = ''
      await getPages()
      show(id, 'edit')
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }

  function putTitle(event: Event) {
    const title = (event.currentTarget as HTMLInputElement).value.trim()
    if (!open || !owner || !title || open.title === title) return
    const next = { ...open, title }
    putPage(next)
    if (tabbed) putQuery({ tab: getSlug(title) })
    void putOne(owner, 'entries', open.id, next).catch((reason) => postNotice(reason instanceof Error ? reason.message : String(reason)))
  }

  const fail = (reason: unknown) => postNotice(reason instanceof Error ? reason.message : String(reason))

  let banner = $state<ObjectAsset | null>(null)
  let picking = $state(false)
  const bannerId = $derived(open?.id ?? '')
  const picture = $derived(assetBannerUrl(banner?.asset_id) ?? '')

  async function getBanners(id: string) {
    return ((await getObjectAssets('resource', id)) ?? []).filter((link) => link.asset?.type === IMAGE_TYPE_BANNER)
  }

  async function loadBanner(id: string) {
    const links = await getBanners(id)
    if (id === bannerId) banner = links[0] ?? null
  }

  $effect(() => {
    banner = null
    if (bannerId) void loadBanner(bannerId).catch(fail)
  })

  async function clearBanner() {
    const id = bannerId
    if (!id) return
    try {
      for (const link of await getBanners(id)) await deleteObjectAsset(link.asset_id, link.id)
      banner = null
    } catch (reason) {
      fail(reason)
    }
  }

  async function pickBanner(asset: MarMediaAsset | null) {
    picking = false
    const id = bannerId
    if (!asset || !id) return
    try {
      if (banner && banner.asset_id !== asset.id) await clearBanner()
      await putAsset(asset.id, { type: IMAGE_TYPE_BANNER })
      const links = (await getObjectAssets('resource', id)) ?? []
      if (!links.some((link) => link.asset_id === asset.id)) await postObjectAsset(asset.id, 'resource', id)
      await loadBanner(id)
    } catch (reason) {
      fail(reason)
    }
  }

  let charted = $state<CampaignMap[]>([])
  const maps = $derived(campaign && campaign.dm_id === $user?.user_id ? charted : charted.filter((one) => one.is_visible))

  $effect(() => {
    const id = campaign?.id
    charted = []
    if (!id) return
    getCampaignMaps(id).then((loaded) => {
      if (campaign?.id === id) charted = loaded
    }, fail)
  })

  function follow(mention: { id: string }) {
    const named = mention.id.replace(/\s+/g, '').toLowerCase()
    const here = table.pages.find((one) => one.id === mention.id) ?? table.pages.find((one) => one.title.replace(/\s+/g, '').toLowerCase() === named)
    if (here) return show(here.id)
    const map = maps.find((one) => one.id === mention.id) ?? maps.find((one) => one.title.replace(/\s+/g, '').toLowerCase() === named)
    if (map && campaign) navigate(`/main/campaign/${campaign.id}?tab=maps&map=${map.id}`)
  }

  async function seek(text: string): Promise<MarBlockMention[]> {
    const named = text.toLowerCase()
    return [
      ...table.pages.filter((one) => one.title.toLowerCase().includes(named)).map((one) => ({ id: one.id, label: one.title, href: one.id })),
      ...maps.filter((one) => one.title.toLowerCase().includes(named)).map((one) => ({ id: one.id, label: one.title, href: one.id, icon: 'map', type: 'map' }))
    ]
  }

  setContext<Scribe>(KEY, {
    table,
    get campaign() {
      return campaign
    },
    get owner() {
      return owner
    },
    get open() {
      return open
    },
    get inside() {
      return inside
    },
    get mode() {
      return mode
    },
    get view() {
      return view
    },
    get shown() {
      return shown
    },
    get roots() {
      return roots
    },
    get rows() {
      return rows
    },
    get columns() {
      return columns
    },
    get groupBy() {
      return groupBy
    },
    show,
    enter,
    postPage,
    putPage,
    share,
    countKids,
    parentOf,
    written,
    loreOf,
    seek,
    follow
  })

  onMount(() => {
    void getTable()
  })
</script>

{#snippet backdrop()}
  <span class="scribe-ground"></span>
{/snippet}

{#snippet heading()}
  {#if open}
    <input class="dnd-heading dnd-heading-hero scribe-title" type="text" value={open.title} placeholder="Name it" aria-label="Page title" onchange={putTitle} />
  {/if}
{/snippet}

{#snippet actions()}
  {#if table.saving}<span class="dnd-spinner scribe-saving"></span>{/if}
  {#if open}
    <IconBtn title={picture ? 'Change banner' : 'Set banner'} onclick={() => (picking = true)}>
      <Glyph name="image" />
    </IconBtn>
    {#if picture}
      <IconBtn title="Clear banner" onclick={clearBanner}>
        <Glyph name="cross" />
      </IconBtn>
    {/if}
    <ToggleGroup label="Mode">
      <IconBtn title="Edit" active={mode === 'edit'} onclick={() => show(openId, 'edit', $query.get('tab'))}>
        <Glyph name="edit" />
      </IconBtn>
      <IconBtn title="Read" active={mode === 'read'} onclick={() => show(openId, 'read', $query.get('tab'))}>
        <Glyph name="reveal" />
      </IconBtn>
    </ToggleGroup>
  {/if}
{/snippet}

{#snippet center()}
  <SearchInput
    value={hunt}
    tags={picked}
    options={allTags}
    placeholder="Search the pages..."
    autofocus={Boolean(hunt)}
    onsearch={seekPages}
    ontags={(next) => putQuery({ tags: next.join(',') || null })}
  />
{/snippet}

{#snippet views()}
  <ToggleGroup label="View">
    {#snippet actions()}
      {#if view === 'grid'}
        <Dropdown label="Sort" glyph="sort" value={order} options={ORDERS} onchange={(next) => putQuery({ sort: next === 'title' ? null : next })} />
        <IconBtn title={descending ? 'Descending' : 'Ascending'} onclick={() => putQuery({ direction: descending ? null : 'descending' })}>
          <Glyph name={descending ? 'sortnumericdown' : 'sortnumericup'} />
        </IconBtn>
        <Dropdown label="Group by" glyph="group" value={groupBy} options={groupings} onchange={(next) => putQuery({ group: next === 'none' ? null : next })} />
      {/if}
      {#if view !== 'grid'}
        <Dropdown
          label="Columns"
          glyph="table"
          values={columns.map((column) => column.key)}
          options={columnOptions}
          onpick={(picked) => putQuery({ hide: columnOptions.map((option) => option.value).filter((key) => !picked.includes(key)).join(',') || null })}
        />
      {/if}
    {/snippet}
    <IconBtn title="Files" active={view === 'grid'} onclick={() => putQuery({ layout: null }, 'push')}>
      <Glyph name="file" />
    </IconBtn>
    <IconBtn title="Tree" active={view === 'tree'} onclick={() => putQuery({ layout: 'tree' }, 'push')}>
      <Glyph name="tree" />
    </IconBtn>
    <IconBtn title="List" active={view === 'list'} onclick={() => putQuery({ layout: 'list' }, 'push')}>
      <Glyph name="list" />
    </IconBtn>
  </ToggleGroup>
{/snippet}

{#snippet bottom()}
  {#if strip}
    <PageTab
      {tabs}
      value={open?.id ?? null}
      addLabel="New page"
      choices={[
        { value: 'tab', label: `Tab page of ${strip.main.title}` },
        { value: 'linked', label: 'Linked page' }
      ]}
      onchange={openTab}
      onadd={addTab}
    />
  {/if}
{/snippet}

{#snippet cover()}
  <StoredImage src={picture} alt="" />
{/snippet}

<Shell loading={loading} drawers title={open?.title || 'Scribe'} width="full" {backdrop} {crumbs} oncrumb={openCrumb} onshare={open ? () => share(open) : undefined}>
  {#snippet crown()}
    <PageHead
      title="Scribe"
      count={open ? undefined : shown.length}
      heading={open ? heading : undefined}
      {actions}
      center={open ? undefined : center}
      view={open ? undefined : views}
      bottom={open && strip ? bottom : undefined}
      banner={open && picture ? cover : undefined}
    />
  {/snippet}

  <div class="scribe">
    <Router {routes} fallback={() => import('./NotFoundPage.svelte')}></Router>
  </div>
</Shell>

{#if sharing && owner}
  {@const one = sharing}
  <ResourceAccess
    bind:isOpen={() => true, (next) => { if (!next) sharingId = '' }}
    {owner}
    campaign={own ? null : campaign}
    kind="entries"
    bind:one={() => one, putPage}
  />
{/if}

{#if picking}
  <MediaDialog
    kind="image"
    current={picture}
    getAssets={(query, kind) => getAssets(query, kind, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={pickBanner}
  />
{/if}

<style>
  .scribe-ground {
    position: absolute;
    inset: 0;
    background: var(--ground);
  }

  .scribe {
    display: grid;
    gap: var(--space-5);
    min-width: 0;
  }

  .scribe-title {
    min-width: 0;
    inline-size: 100%;
    padding: 0;
    border: none;
    border-radius: 0;
    background: transparent;
    box-shadow: none;
  }

  .scribe-title:focus {
    outline: none;
    box-shadow: inset 0 calc(var(--border-hair) * -1) 0 var(--metal);
  }

  .scribe-saving {
    flex: none;
    width: var(--space-5);
    height: var(--space-5);
  }
</style>
