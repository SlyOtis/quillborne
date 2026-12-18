<script lang="ts">
  import { getAssetTab, getCampaign } from '$lib/api'
  import type { Campaign, Owner } from '$lib/api/types'
  import { onMount, setContext, type Snippet } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import { getSlug, putQuery, query } from '$lib/navigation'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { user } from '$lib/stores/auth.store'
  import { anyDialogOpen, uiStore } from '$lib/stores/ui.store'
  import {
    deleteOne,
    getAll,
    isResourceKind,
    postOne,
    putOne,
    RESOURCES,
    type Resource,
    type ResourceKind
  } from '$lib/resources'
  import { SECTIONS, getSection } from '$components/campaign/CampaignBar.svelte'
  import { MarBlockReader } from '@nimling/marblocks/svelte'
  import { getGuardedBlock } from '$lib/blocks'
  import Chip from '$components/ui/Chip.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import PageHead from '$components/ui/PageHead.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Stops from '$components/ui/Stops.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'

  const {
    kind,
    row,
    tools,
    order,
    keep,
    load,
    open
  }: {
    /** Which resource the roll is for. */
    kind: ResourceKind
    /** How this type draws one of its own on the roll. Handed the resource, the address under it and the peek. */
    row?: Snippet<[Resource, string, (one: Resource) => void]>
    /** The type's own controls, drawn in the bar before the tags. */
    tools?: Snippet
    /** How this type orders its own. Falls back to the title. */
    order?: (a: Resource, b: Resource) => number
    /** What this type filters its own by, on top of the search and the tags. */
    keep?: (one: Resource) => boolean
    /** Where the roll reads its rows from in place of the owner's own, gathering no groups. */
    load?: () => Promise<Resource[]>
    /** Where a row opens in place of the address under the roll, or nothing when it has no page. */
    open?: (one: Resource) => string | null
  } = $props()

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  const steps = $derived($resolvedRoute.path.split('/').filter(Boolean).slice(1))
  const campaignId = $derived(steps[0] === 'campaign' ? steps[1] ?? '' : '')
  const shape = $derived(RESOURCES[kind])
  const owner = $derived<Owner>(
    campaignId ? { at: 'campaign', id: campaignId } : { at: 'user', id: $user?.user_id ?? '' }
  )
  const under = $derived(campaignId ? `/main/campaign/${campaignId}/${kind}` : `/main/${kind}`)

  let campaign = $state<Campaign | null>(null)
  let rows = $state<Resource[]>([])
  let groups = $state<Resource[]>([])
  let loading = $state(true)
  let error = $state<string | null>(null)
  const hunt = $derived($query.get('q') ?? '')
  const layout = $derived($query.get('layout') === 'list' ? 'list' : 'grid')

  const canArrange = $derived(Boolean(campaign && $user && campaign.dm_id === $user.user_id))

  const picked = $derived(($query.get('tags') ?? '').split(',').filter(Boolean))

  let arranging = $state(false)
  let naming = $state(false)
  let groupName = $state('')
  let renaming = $state<string | null>(null)
  let hauled = $state<string | null>(null)
  let over = $state<string | null>(null)
  let shut = $state<Record<string, boolean>>({})
  let busy = $state(false)

  let peeked = $state<Resource | null>(null)
  const opening = $derived(peeked ? (open ? open(peeked) : `${under}/${peeked.id}`) : null)

  function putTags(next: string[]) {
    putQuery({ tags: next.join(',') || null })
  }

  const allTags = $derived([...new Set(rows.flatMap((row) => row.tags))].sort())

  function sift(held: Resource[]): Resource[] {
    return held
      .filter((row) => row.title.toLowerCase().includes(hunt.trim().toLowerCase()))
      .filter((row) => picked.length === 0 || picked.every((tag) => row.tags.includes(tag)))
      .filter((row) => !keep || keep(row))
      .sort(order ?? ((a, b) => a.title.localeCompare(b.title)))
  }

  const shown = $derived(sift(rows))

  const limbs = $derived(
    groups
      .slice()
      .sort((a, b) => a.title.localeCompare(b.title))
      .map((group) => ({ group, kids: shown.filter((one) => one.group_id === group.id) }))
      .filter((limb) => arranging || limb.kids.length > 0)
  )
  const loose = $derived(shown.filter((one) => !groups.some((group) => group.id === one.group_id)))

  onMount(() => setTheme(getTheme()))

  let read = $state('')

  $effect(() => {
    if (!owner.id) return
    const now = `${owner.at}/${owner.id}/${kind}`
    if (now === read) return
    read = now
    void reload()
  })

  function openStop(stop: string) {
    if (stop === 'vehicles') {
      navigate(campaignId ? `/main/campaign/${campaignId}/vehicles` : '/main/vehicles')
      return
    }
    if (isResourceKind(stop)) {
      navigate(campaignId ? `/main/campaign/${campaignId}/${stop}` : `/main/${stop}`)
      return
    }
    navigate(stop === 'overview' ? `/main/campaign/${campaignId}` : `/main/campaign/${campaignId}?tab=${stop}`)
  }

  async function reload() {
    loading = true
    try {
      campaign = campaignId ? await getCampaign(campaignId) : null
      if (load) {
        rows = (await load()).filter((one) => !one.group)
        groups = []
      } else {
        ;[rows, groups] = await Promise.all([getAll(owner, kind), getAll(owner, kind, true)])
      }
      if (peeked) peeked = rows.find((one) => one.id === peeked?.id) ?? null
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      loading = false
    }
  }

  function peek(one: Resource) {
    peeked = peeked?.id === one.id ? null : one
  }

  async function write(task: () => Promise<void>) {
    busy = true
    error = null
    try {
      await task()
      await reload()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function addGroup() {
    const title = groupName.trim()
    if (!title) return
    naming = false
    groupName = ''
    void write(async () => {
      const held = {
        title,
        description: '',
        tags: [],
        images: [],
        image: '',
        frame: '',
        content: '',
        parent_id: '',
        group: true,
        group_id: '',
        user_id: $user?.user_id ?? '',
        share_campaigns: campaignId ? [campaignId] : [],
        share_users: []
      }
      await postOne(owner, kind, held)
    })
  }

  function rename(group: Resource, title: string) {
    renaming = null
    const next = title.trim()
    if (!next || next === group.title) return
    void write(() => putOne(owner, kind, group.id, { ...group, title: next }))
  }

  function dropGroup(group: Resource) {
    void write(async () => {
      const kids = rows.filter((one) => one.group_id === group.id)
      for (const kid of kids) await putOne(owner, kind, kid.id, { ...kid, group_id: '' })
      await deleteOne(owner, kind, group)
    })
  }

  function lift(event: DragEvent, one: Resource) {
    hauled = one.id
    event.dataTransfer?.setData('text/plain', one.id)
    if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
  }

  function hover(event: DragEvent, groupId: string) {
    if (!hauled) return
    event.preventDefault()
    over = groupId
  }

  function land(event: DragEvent, groupId: string) {
    event.preventDefault()
    const id = hauled
    hauled = null
    over = null
    const one = rows.find((entry) => entry.id === id)
    if (!one || one.group_id === groupId) return
    void write(() => putOne(owner, kind, one.id, { ...one, group_id: groupId }))
  }

  function settle() {
    hauled = null
    over = null
  }
</script>

{#snippet head()}
  <SearchInput value={hunt} tags={picked} onsearch={(next) => putQuery({ q: next || null })} ontags={putTags} options={allTags} placeholder="Search the {shape.words}..." label="Search {shape.many}" />
  {@render tools?.()}
{/snippet}

{#snippet leaf(one: Resource)}
  <div
    class="roll-leaf"
    class:roll-leaf-hauled={hauled === one.id}
    role="listitem"
    draggable={arranging}
    ondragstart={(event) => lift(event, one)}
    ondragend={settle}
  >
    {@render row?.(one, under, peek)}
  </div>
{/snippet}

<Shell drawers title={shape.many} width="full">
  {#snippet nav()}
    <Stops
      stops={SECTIONS.find((one) => one.id === getSection(kind))?.under ?? []}
      stop={kind}
      onopen={openStop}
    />
  {/snippet}

  {#snippet crown()}
    <PageHead
      title={shape.many}
      count="{shown.length} of {rows.length}{groups.length > 0 ? `, in ${groups.length} groups` : ''}"
      tools={head}
    >
      {#snippet actions()}
        {#if arranging}
          <IconBtn title="New group" disabled={busy} onclick={() => (naming = true)}>
            <Glyph name={ACTION_GLYPHS.add} />
          </IconBtn>
          <IconBtn title="Done arranging" tone="verdigris" active onclick={() => (arranging = false)}>
            <Glyph name={ACTION_GLYPHS.save} />
          </IconBtn>
        {:else}
          <IconBtn title="Add {shape.word}" onclick={() => navigate(`${under}/create`)}>
            <Glyph name={ACTION_GLYPHS.add} />
          </IconBtn>
          {#if canArrange}
            <IconBtn title="Arrange into groups" onclick={() => (arranging = true)}>
              <Glyph name={ACTION_GLYPHS.edit} />
            </IconBtn>
          {/if}
        {/if}
      {/snippet}
    </PageHead>
  {/snippet}

  <div class="roll-hold" class:roll-hold-peeking={Boolean(peeked)}>
    <div class="roll-tree" class:roll-tree-arranging={arranging}>
      {#if error}
        <p class="roll-alarm" role="alert">{error}</p>
      {/if}

      {#if allTags.length > 0}
        <div class="roll-chips" role="group" aria-label="Filter by tag">
          {#each allTags as tag (tag)}
            <Chip on={picked.includes(tag)} onclick={() => putTags(picked.includes(tag) ? picked.filter((one) => one !== tag) : [...picked, tag])}>#{tag}</Chip>
          {/each}
        </div>
      {/if}

      {#if naming}
        <form
          class="roll-group-name"
          onsubmit={(event) => {
            event.preventDefault()
            addGroup()
          }}
        >
          <input class="dnd-search" placeholder="Name the group" aria-label="Group name" bind:value={groupName} />
          <IconBtn title="Make the group" disabled={!groupName.trim()} onclick={addGroup}><Glyph name={ACTION_GLYPHS.confirm} /></IconBtn>
          <IconBtn title="Stop naming the group" onclick={() => (naming = false)}><Glyph name={ACTION_GLYPHS.close} /></IconBtn>
        </form>
      {/if}

      {#if loading}
        <div class="dnd-loading"><span class="dnd-spinner"></span></div>
      {:else if shown.length === 0 && limbs.length === 0}
        <p class="roll-note">Nothing here yet.</p>
      {:else}
        {@render tree()}
      {/if}
    </div>

    {#if peeked}
      <aside class="roll-peek" aria-label={peeked.title}>
        <header class="roll-peek-divide">
          <span class="dnd-label roll-peek-name">{shape.one}</span>
          <span class="roll-peek-note">{shape.mark(peeked)}</span>
          <span class="roll-peek-run"></span>
          {#if opening}
            <IconBtn title="Open" onclick={() => opening && navigate(opening)}>
              <Glyph name={ACTION_GLYPHS.open} />
            </IconBtn>
          {/if}
          <IconBtn title="Close" onclick={() => (peeked = null)}>
            <Glyph name={ACTION_GLYPHS.close} />
          </IconBtn>
        </header>

        {#if peeked.image}
          <span class="roll-peek-face"><StoredImage src={peeked.image} alt={peeked.title} /></span>
        {/if}

        <h3 class="dnd-heading roll-peek-title">{peeked.title}</h3>
        {#if peeked.description}
          <p class="roll-peek-lede">{peeked.description}</p>
        {/if}

        {#if peeked.tags.length > 0}
          <div class="roll-peek-tags">
            {#each peeked.tags as tag (tag)}<Chip still>#{tag}</Chip>{/each}
          </div>
        {/if}

        <div class="roll-peek-body">
          <MarBlockReader value={peeked.content} readonlyDisplay="block" openAsset={getAssetTab} resolveGuarded={(block) => getGuardedBlock(peeked?.id ?? '', block)} />
        </div>
      </aside>
    {/if}
  </div>
</Shell>

{#snippet tree()}
        {#each limbs as limb (limb.group.id)}
          {@const open = !shut[limb.group.id]}
          <section
            class="roll-group"
            class:roll-group-over={over === limb.group.id}
            role="group"
            ondragover={(event) => hover(event, limb.group.id)}
            ondragleave={() => (over = null)}
            ondrop={(event) => land(event, limb.group.id)}
          >
            <header class="roll-group-band">
              {#if renaming === limb.group.id}
                <input
                  class="dnd-search roll-group-host"
                  value={limb.group.title}
                  aria-label="Group name"
                  onblur={(event) => rename(limb.group, event.currentTarget.value)}
                  onkeydown={(event) => {
                    if (event.key === 'Enter') event.currentTarget.blur()
                    if (event.key === 'Escape') renaming = null
                  }}
                />
              {:else}
                <h2 class="roll-group-title" id={getSlug(limb.group.title)}>{limb.group.title}</h2>
              {/if}
              <span class="roll-group-count">{limb.kids.length}</span>
              <span class="roll-group-run"></span>

              {#if arranging}
                <IconBtn title="Rename the group" disabled={busy} onclick={() => (renaming = limb.group.id)}>
                  <Glyph name={ACTION_GLYPHS.edit} />
                </IconBtn>
                <IconBtn title="Dissolve the group" tone="ember" disabled={busy} onclick={() => dropGroup(limb.group)}>
                  <Glyph name={ACTION_GLYPHS.remove} />
                </IconBtn>
              {/if}
              <IconBtn title={open ? `Fold ${limb.group.title}` : `Unfold ${limb.group.title}`} expanded={open} onclick={() => (shut = { ...shut, [limb.group.id]: open })}>
                <Glyph name={open ? ACTION_GLYPHS.fold : ACTION_GLYPHS.unfold} />
              </IconBtn>
            </header>

            <div class="roll-group-body" class:roll-group-body-open={open} inert={!open}>
              <div class="roll-list" class:roll-list-rows={layout === 'list'}>
                {#each limb.kids as one (one.id)}
                  {@render leaf(one)}
                {/each}
                {#if arranging && limb.kids.length === 0}
                  <p class="roll-note">Drop {shape.words} here.</p>
                {/if}
              </div>
            </div>
          </section>
        {/each}

        <div
          class="roll-list roll-loose"
          class:roll-list-rows={layout === 'list'}
          class:roll-group-over={over === ''}
          role="presentation"
          ondragover={(event) => hover(event, '')}
          ondragleave={() => (over = null)}
          ondrop={(event) => land(event, '')}
        >
          {#if limbs.length > 0 && loose.length > 0}
            <header class="roll-group-band">
              <h2 class="roll-group-title" id="ungrouped">Ungrouped</h2>
              <span class="roll-group-count">{loose.length}</span>
              <span class="roll-group-run"></span>
            </header>
          {/if}
          {#each loose as one (one.id)}
            {@render leaf(one)}
          {/each}
          {#if arranging && limbs.length > 0 && loose.length === 0}
            <p class="roll-note">Drop here to take one out of its group.</p>
          {/if}
        </div>
{/snippet}

<style>
  .roll-hold {
    --roll-side: calc(var(--space-8) * 4);
    --roll-side-share: 34%;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-items: start;
    gap: var(--space-6);
    min-width: 0;
  }

  .roll-hold-peeking {
    grid-template-columns: minmax(0, 1fr) minmax(min(var(--roll-side), 100%), var(--roll-side-share));
  }

  .roll-tree {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
  }

  .roll-chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    min-width: 0;
  }

  .roll-list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(calc(var(--space-8) * 4), 100%), 1fr));
    align-items: stretch;
    gap: var(--space-3);
    min-width: 0;
  }

  .roll-list-rows {
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-1);
  }

  .roll-loose {
    padding: var(--space-2);
    margin: calc(-1 * var(--space-2));
    border-radius: var(--radius-lg);
    transition: background-color var(--speed) var(--ease);
  }

  .roll-loose > .roll-group-band,
  .roll-loose > .roll-note {
    grid-column: 1 / -1;
  }

  .roll-leaf {
    display: grid;
    min-width: 0;
  }

  .roll-tree-arranging .roll-leaf {
    cursor: grab;
  }

  .roll-leaf-hauled {
    opacity: 0.4;
  }

  .roll-group {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-2);
    margin: calc(-1 * var(--space-2));
    border-radius: var(--radius-lg);
    min-width: 0;
    transition: background-color var(--speed) var(--ease);
  }

  .roll-group-over {
    background: var(--metal-wash);
  }

  .roll-group-band,
  .roll-peek-divide {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .roll-group-band {
    min-height: calc(var(--space-6) + var(--space-1));
  }

  .roll-group-title {
    margin: 0;
    font-size: var(--text-lg);
  }

  .roll-peek-name {
    margin: 0;
  }

  .roll-group-host {
    flex: 0 1 calc(var(--space-8) * 3);
    width: auto;
  }

  .roll-group-count,
  .roll-peek-note {
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .roll-group-run,
  .roll-peek-run {
    flex: 1;
    min-width: 0;
  }

  .roll-group-body {
    display: grid;
    grid-template-rows: 0fr;
    transition: grid-template-rows var(--speed) var(--ease);
  }

  .roll-group-body-open {
    grid-template-rows: 1fr;
  }

  .roll-group-body > * {
    min-height: 0;
    overflow: hidden;
  }

  .roll-group-name {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .roll-group-name .dnd-search {
    flex: 0 1 calc(var(--space-8) * 3);
    width: auto;
  }

  .roll-peek {
    position: sticky;
    top: var(--space-4);
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
    padding: var(--space-5);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
  }

  .roll-peek-face {
    display: block;
    width: 100%;
    aspect-ratio: 3 / 2;
    overflow: hidden;
    border-radius: var(--radius-md);
  }

  .roll-peek-face :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .roll-peek-title {
    margin: 0;
  }

  .roll-peek-lede {
    margin: 0;
    font-family: var(--font-prose);
    color: var(--ink-dim);
  }

  .roll-peek-tags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .roll-peek-body {
    min-width: 0;
    font-family: var(--font-prose);
  }

  .roll-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .roll-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }

  @container (max-width: 50rem) {
    .roll-hold-peeking {
      grid-template-columns: minmax(0, 1fr);
    }

    .roll-peek {
      position: static;
      order: -1;
    }
  }
</style>
