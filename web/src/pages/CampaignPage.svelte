<script lang="ts">
  import { getCampaign, getCampaignCharacters, getCampaignEncounters, getCampaignPicture, getCampaignCharactersStream, getCampaignMaps, getCampaignMapsStream, getProfiles, isNpc, NPC_TAG, postCharacter } from '$lib/api'
  import type { Campaign, CampaignMap, Character, Encounter, MapMarkerKind } from '$lib/api/types'
  import { onDestroy, onMount, setContext } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { putQuery, query } from '$lib/navigation'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { getAll, getItemLine, isResourceKind, type Item, type Place, type Session } from '$lib/resources'
  import { getAbilities, getEmptyCharacter } from '$lib/engine'
  import { getSystemStack } from '$lib/rules/system'
  import { user } from '$lib/stores/auth.store'
  import { anyDialogOpen, postNotice, uiStore } from '$lib/stores/ui.store'
  import Button from '$components/ui/Button.svelte'
  import Card from '$components/ui/Card.svelte'
  import Fold from '$components/ui/Fold.svelte'
  import CampaignBar from '$components/campaign/CampaignBar.svelte'
  import CampaignEncounter from '$components/campaign/CampaignEncounter.svelte'
  import CampaignMaps from '$components/campaign/CampaignMaps.svelte'
  import CampaignMembers from '$components/campaign/CampaignMembers.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Panel from '$components/ui/Panel.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import Section from '$components/ui/Section.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Shell from '$components/ui/Shell.svelte'

  const { route }: { route?: { params?: Record<string, string> } } = $props()

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  const TABS = [
    { id: 'overview', label: 'Overview' },
    { id: 'party', label: 'Party' },
    { id: 'npcs', label: 'NPCs' },
    { id: 'maps', label: 'Maps' },
    { id: 'encounter', label: 'Encounter' },
    { id: 'members', label: 'Members' }
  ] as const

  let campaign = $state<Campaign | null>(null)
  let picture = $state('')
  let characters = $state<Character[]>([])
  let maps = $state<CampaignMap[]>([])
  let places = $state<Place[]>([])
  let sessions = $state<Session[]>([])
  let items = $state<Item[]>([])
  let encounters = $state<Encounter[]>([])
  let owners = $state<Record<string, string>>({})
  let loading = $state(true)
  let error = $state<string | null>(null)
  const tab = $derived(TABS.find((entry) => entry.id === $query.get('tab'))?.id ?? 'overview')
  const mapId = $derived($query.get('map'))

  function openTab(next: (typeof TABS)[number]['id'], map: string | null = mapId) {
    putQuery({ tab: next === 'overview' ? null : next, map }, 'push')
  }

  function openMap(next: string | null) {
    putQuery({ map: next }, 'push')
  }
  let placing = $state<MapMarkerKind | null>(null)
  let editing = $state<string | null>(null)

  const campaignId = $derived(route?.params?.id ?? '')
  const isDm = $derived(Boolean(campaign && $user && campaign.dm_id === $user.user_id))

  const seated = $derived(characters.filter((entry) => !isNpc(entry)))
  const npcs = $derived(characters.filter(isNpc))
  const pins = $derived(maps.reduce((sum, entry) => sum + entry.markers.length, 0))
  const revealed = $derived(maps.filter((entry) => entry.is_visible).length)
  const party = $derived(
    [...seated].sort((a, b) => Number(b.user_id === $user?.user_id) - Number(a.user_id === $user?.user_id))
  )
  const yours = $derived(seated.filter((entry) => entry.user_id === $user?.user_id).length)
  let tocOpen = $state(true)
  let chartsOpen = $state(false)

  const visibleMaps = $derived(isDm ? maps : maps.filter((entry) => entry.is_visible))

  const tocRoots = $derived(
    visibleMaps.filter((entry) => !entry.parent_map_id || !visibleMaps.some((one) => one.id === entry.parent_map_id))
  )

  function openRoll(where: string) {
    if (where === 'vehicles') {
      navigate(`/main/campaign/${campaignId}/${where}`)
      return
    }
    if (isResourceKind(where)) {
      navigate(`/main/campaign/${campaignId}/${where}`)
      return
    }
    if (TABS.some((entry) => entry.id === where)) {
      openTab(where as (typeof TABS)[number]['id'])
    }
  }

  async function addNpc() {
    try {
      const empty = getEmptyCharacter()
      const system = await getSystemStack(empty.systems)
      const sheet = {
        ...empty,
        info: { ...empty.info, name: 'New NPC' },
        abilities: getAbilities(Object.fromEntries(system.attributes.map((spec) => [spec.id, spec.default])))
      }
      const id = await postCharacter(sheet, { tags: [NPC_TAG] }, campaignId)
      navigate(`/main/character/${id}`)
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    }
  }

  function childrenOf(parentId: string) {
    return visibleMaps.filter((entry) => entry.parent_map_id === parentId)
  }

  let stopMaps: (() => void) | null = null
  let stopCharacters: (() => void) | null = null

  onMount(async () => {
    setTheme(getTheme())

    if (!campaignId) {
      error = 'No campaign was named in the address.'
      loading = false
      return
    }

    try {
      campaign = await getCampaign(campaignId)
      picture = await getCampaignPicture(campaignId)
      if (!campaign) {
        error = 'That campaign does not exist, or you are not part of it.'
        return
      }
      await reload()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      loading = false
    }

    stopMaps = getCampaignMapsStream(campaignId, (loaded) => {
      maps = loaded.sort((a, b) => a.title.localeCompare(b.title))
    })
    stopCharacters = getCampaignCharactersStream(campaignId, (loaded) => {
      characters = loaded
    })
  })

  onDestroy(() => {
    stopMaps?.()
    stopCharacters?.()
  })

  async function reload() {
    const kept = { at: 'campaign' as const, id: campaignId }
    const [held, board, world, played, carried, fought, seen] = await Promise.all([
      getCampaignCharacters(campaignId),
      getCampaignMaps(campaignId),
      getAll(kept, 'places') as Promise<Place[]>,
      getAll(kept, 'sessions') as Promise<Session[]>,
      getAll(kept, 'items') as Promise<Item[]>,
      getCampaignEncounters(campaignId).catch(() => [] as Encounter[]),
      getProfiles(campaign ? [campaign.dm_id, ...campaign.player_ids] : [])
    ])

    characters = held
    maps = board
    places = world
    sessions = played.sort((a, b) => b.number - a.number)
    items = carried
    encounters = fought
    owners = Object.fromEntries(seen.map((one) => [one.user_id, one.display_name || one.email]))
  }
</script>

{#snippet seat(entry: Character)}
  {@const mine = entry.user_id === $user?.user_id}
  <Card
    title={entry.metadata.name}
    sub="{mine ? 'Yours, ' : ''}{entry.metadata.race} {entry.metadata.class}"
    image={entry.character?.info?.imageUrl}
    badge="Lv {entry.metadata.level}"
    tone={mine ? 'ember' : 'metal'}
    onclick={() => navigate(`/main/character/${entry.id}`)}
  />
{/snippet}

{#snippet tile(entry: Character)}
  {@const mine = entry.user_id === $user?.user_id}
  <Card
    layout="tile"
    frame={mine ? 'heavy' : 'thin'}
    title={entry.metadata.name}
    sub="Level {entry.metadata.level} {entry.metadata.race} {entry.metadata.class}"
    image={entry.character?.info?.imageUrl}
    badge={String(entry.metadata.level)}
    tone={mine ? 'ember' : 'metal'}
    onclick={() => navigate(`/main/character/${entry.id}`)}
  >
    {#if !mine}<span class="camp-owner">{owners[entry.user_id] ?? 'Another player'}</span>{/if}
    <span>HP {entry.character?.info?.hp?.current ?? 0}/{entry.character?.info?.hp?.max ?? 0}</span>
    <span>AC {entry.character?.info?.ac ?? 10}</span>
  </Card>
{/snippet}

{#snippet create()}
  <div class="camp-acts">
    <Button variant="secondary" size="sm" onclick={() => navigate(`/main/create/character?campaign=${campaignId}`)}>New character</Button>
    <Button variant="secondary" size="sm" onclick={addNpc}>New NPC</Button>
  </div>
{/snippet}

{#snippet branch(entry: CampaignMap)}
  {@const kin = childrenOf(entry.id)}
  <button
    type="button"
    class="camp-toc-row"
    class:camp-toc-row-on={mapId === entry.id}
    onclick={() => openMap(entry.id)}
  >
    <span class="camp-toc-row-name">{entry.title}</span>
    <span class="camp-toc-row-meta">{entry.markers.length} pins</span>
  </button>

  {#if kin.length > 0}
    <div class="camp-toc-nest">
      {#each kin as child (child.id)}
        {@render branch(child)}
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet more(where: string, many: number, shown: number)}
  {#if many > shown}
    <Button variant="ghost" size="sm" onclick={() => openRoll(where)}>See all {many}</Button>
  {/if}
{/snippet}

{#snippet head()}
  <header class="camp-hero" class:camp-hero-covered={Boolean(picture)}>
    {#if picture}
      <span class="camp-hero-cover"><Portrait src={picture} alt="" frame="square" size="fill" /></span>
    {/if}
    <div class="camp-hero-words dnd-enter">
      <p class="dnd-label camp-hero-eyebrow">{isDm ? 'You run this table' : `Run by ${owners[campaign?.dm_id ?? ''] ?? 'the dungeon master'}`}</p>
      <h1 class="camp-hero-name">{campaign?.name}</h1>
      {#if campaign?.description}
        <p class="camp-hero-lede">{campaign.description}</p>
      {/if}
      <div class="camp-hero-acts">
        <Button variant="primary" onclick={() => navigate(`/main/create/character?campaign=${campaignId}`)}><Glyph name="character" size="sm" /> New character</Button>
        {#if isDm}
          <Button variant="secondary" onclick={() => openTab('encounter')}>Run an encounter</Button>
        {/if}
        <Button variant="ghost" onclick={() => openTab('maps')}><Glyph name="floorplan" size="sm" /> Open the maps</Button>
        <Button variant="ghost" onclick={() => openTab('members')}><Glyph name="character" size="sm" /> Players</Button>
      </div>
    </div>
  </header>
{/snippet}

<Shell
  drawers
  title={campaign?.name ?? 'Campaign'}
  width={tab === 'maps' ? 'full' : 'wide'}
  flush={tab === 'maps'}
>
  {#snippet band()}
    <CampaignBar stop={tab} onopen={openRoll}>
      {#snippet tail()}
        {#if tab === 'maps'}
          <Button variant="secondary" size="sm" onclick={() => (chartsOpen = true)}>Charts</Button>
        {/if}
      {/snippet}
    </CampaignBar>
  {/snippet}

  {#if loading}
    <div class="dnd-loading"><span class="dnd-spinner"></span></div>
  {:else if error}
    <div class="camp-alarm" role="alert">
      <p class="camp-alarm-text">{error}</p>
      <Button variant="secondary" size="sm" onclick={() => navigate('/main')}>Back to the table</Button>
    </div>
  {:else if campaign}
    {#if tab === 'overview'}
      {@render head()}
      <div class="camp-grid">
        <Section title="Party" note="{seated.length} at the table, {yours} yours" count={party.length}>
          {#snippet actions()}
            <IconBtn title="Forge a new character" onclick={() => navigate(`/main/create/character?campaign=${campaignId}`)}><Glyph name="add" size="sm" /></IconBtn>
          {/snippet}
          {#if party.length === 0}
            <p class="camp-note">No character sits at the table yet.</p>
          {:else}
            <div class="camp-tiles">
              {#each party as entry (entry.id)}
                {@render tile(entry)}
              {/each}
            </div>
          {/if}
        </Section>

        <Section title="NPCs" note="{npcs.length} met" count={npcs.length}>
          {#snippet actions()}
            <IconBtn title="Add an NPC" onclick={addNpc}><Glyph name="add" size="sm" /></IconBtn>
          {/snippet}
          {#if npcs.length === 0}
            <p class="camp-note">Nobody has been met yet.</p>
          {:else}
            <div class="camp-tiles">
              {#each npcs as npc (npc.id)}
                {@render tile(npc)}
              {/each}
            </div>
          {/if}
        </Section>

        <Section title="Places" note="{places.length} known" count={places.length}>
          {#snippet actions()}
            {@render more('places', places.length, 6)}
            <IconBtn title="Add a place" onclick={() => navigate(`/main/campaign/${campaignId}/places/create`)}><Glyph name="add" size="sm" /></IconBtn>
          {/snippet}
          {#if places.length === 0}
            <p class="camp-note">No place has been written down yet.</p>
          {:else}
            <div class="camp-cards">
              {#each places.slice(0, 6) as one (one.id)}
                <Card title={one.title} sub={one.description} image={one.image} badge={one.category || undefined} tone="verdigris" onclick={() => navigate(`/main/campaign/${campaignId}/places/${one.id}`)} />
              {/each}
            </div>
          {/if}
        </Section>

        <Section title="Sessions" note="{sessions.length} played" count={sessions.length}>
          {#snippet actions()}
            {@render more('sessions', sessions.length, 4)}
            <IconBtn title="Write a session" onclick={() => navigate(`/main/campaign/${campaignId}/sessions/create`)}><Glyph name="add" size="sm" /></IconBtn>
          {/snippet}
          {#if sessions.length === 0}
            <p class="camp-note">No session has been written up yet.</p>
          {:else}
            <div class="camp-cards">
              {#each sessions.slice(0, 4) as one (one.id)}
                <Card title={one.title} sub={one.description} image={one.image} onclick={() => navigate(`/main/campaign/${campaignId}/sessions/${one.id}`)}>
                  <span>Session {one.number}{one.played_at ? `, ${one.played_at}` : ''}</span>
                </Card>
              {/each}
            </div>
          {/if}
        </Section>

        <Section title="Maps" note="{visibleMaps.length} charted, {pins} pins" count={visibleMaps.length}>
          {#snippet actions()}
            <Button variant="ghost" size="sm" onclick={() => openTab('maps')}>Open the maps</Button>
          {/snippet}
          {#if visibleMaps.length === 0}
            <p class="camp-note">No map has been charted.</p>
          {:else}
            <div class="camp-cards">
              {#each visibleMaps.slice(0, 6) as one (one.id)}
                <Card
                  title={one.title}
                  sub="{one.markers.length} pins{isDm && !one.is_visible ? ', hidden from the players' : ''}"
                  image={one.image_url || undefined}
                  tone="verdigris"
                  onclick={() => {
                    openTab('maps', one.id)
                  }}
                />
              {/each}
            </div>
          {/if}
        </Section>

        {#if isDm}
          <Section title="Encounters" note="{encounters.length} prepared" count={encounters.length}>
            {#snippet actions()}
              <Button variant="ghost" size="sm" onclick={() => openTab('encounter')}>Run one</Button>
            {/snippet}
            {#if encounters.length === 0}
              <p class="camp-note">No encounter has been prepared.</p>
            {:else}
              <div class="camp-cards">
                {#each encounters.slice(0, 6) as one (one.id)}
                  <Card
                    title={one.title || 'Untitled encounter'}
                    sub="{one.combatants.length} in the fight{one.is_active ? `, round ${one.round}` : ''}"
                    badge={one.is_active ? 'Live' : undefined}
                    tone="ember"
                    on={one.is_active}
                    onclick={() => openTab('encounter')}
                  />
                {/each}
              </div>
            {/if}
          </Section>
        {/if}

        <Section title="Items" note="{items.length} kept" count={items.length}>
          {#snippet actions()}
            {@render more('items', items.length, 6)}
          {/snippet}
          {#if items.length === 0}
            <p class="camp-note">No item is kept by the campaign.</p>
          {:else}
            <div class="camp-cards">
              {#each items.slice(0, 6) as one (one.id)}
                <Card title={one.title} sub={getItemLine(one)} image={one.image} tone="metal" onclick={() => navigate(`/main/campaign/${campaignId}/items/${one.id}`)} />
              {/each}
            </div>
          {/if}
        </Section>
      </div>
    {:else if tab === 'party'}
      <Panel title="Party">
        {#if party.length === 0}
          <p class="camp-note">No character sits at the table yet. Bring one from Players.</p>
        {:else}
          <div class="camp-tiles">
            {#each party as entry (entry.id)}
              {@render tile(entry)}
            {/each}
          </div>
        {/if}
        {@render create()}
      </Panel>
    {:else if tab === 'npcs'}
      <Panel title="NPCs">
        {#snippet actions()}
          <Button variant="secondary" size="sm" onclick={addNpc}>Add an NPC</Button>
        {/snippet}
        {#if npcs.length === 0}
          <p class="camp-note">Nobody has been met yet.</p>
        {:else}
          <div class="camp-party">
            {#each npcs as entry (entry.id)}
              {@render seat(entry)}
            {/each}
          </div>
        {/if}
      </Panel>
    {:else if tab === 'encounter'}
      <CampaignEncounter {campaign} characters={seated} {npcs} />
    {:else if tab === 'members'}
      <CampaignMembers bind:campaign characters={seated} onchange={reload} />
    {:else}
      <div class="camp-canvas">
        <CampaignMaps
          mode="canvas"
          {campaignId}
          {isDm}
          locations={places}
          {npcs}
          {maps}
          bind:selectedId={() => mapId, openMap}
          bind:placing
          bind:editing
        />
      </div>
    {/if}

    {#if chartsOpen}
      <BaseDialog bind:isOpen={chartsOpen} title="Charts" width="420px">
        <div class="camp-charts">
          <Fold title="Maps" count={visibleMaps.length} open={tocOpen} ontoggle={() => (tocOpen = !tocOpen)}>
            {#if visibleMaps.length === 0}
              <p class="camp-note">No map has been charted.</p>
            {:else}
              {#each tocRoots as root (root.id)}
                {@render branch(root)}
              {/each}
            {/if}
          </Fold>

          <CampaignMaps
            mode="tools"
            {campaignId}
            {isDm}
            locations={places}
            {npcs}
            {maps}
            bind:selectedId={() => mapId, openMap}
            bind:placing
            bind:editing
          />
        </div>
      </BaseDialog>
    {/if}

  {/if}
</Shell>

<style>
  .camp-hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-items: center;
    gap: var(--space-5);
    min-width: 0;
    padding-block-end: var(--space-5);
    background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
  }

  .camp-hero-covered {
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  }

  .camp-hero-cover {
    display: block;
    aspect-ratio: 4 / 3;
    min-width: 0;
    overflow: hidden;
    border-radius: var(--radius-lg);
  }

  .camp-hero-cover :global(.dnd-portrait) {
    width: 100%;
    aspect-ratio: auto;
  }

  .camp-hero-words {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-3);
    min-width: 0;
  }

  .camp-hero-eyebrow {
    margin: 0;
  }

  .camp-hero-name {
    margin: 0;
    font-size: var(--text-3xl);
    line-height: 1.05;
    overflow-wrap: anywhere;
  }

  .camp-hero-lede {
    max-width: var(--size-read-max);
    margin: 0;
    font-family: var(--font-prose);
    font-size: var(--text-md);
    line-height: 1.65;
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .camp-hero-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }

  .camp-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    row-gap: var(--space-7);
    min-width: 0;
  }

  .camp-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .camp-tiles {
    --camp-tile: calc(var(--space-8) * 2);
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--camp-tile), 100%), 1fr));
    gap: var(--space-4);
    min-width: 0;
  }

  .camp-tiles :global(.dnd-card-tile) {
    width: auto;
  }

  .camp-cards,
  .camp-party {
    --camp-card: calc(var(--space-8) * 4);
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--camp-card), 100%), 1fr));
    gap: var(--space-3);
    min-width: 0;
  }

  .camp-owner {
    flex-basis: 100%;
    color: var(--ink-faint);
  }

  .camp-charts {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-5) var(--space-6) var(--space-6);
  }

  .camp-canvas {
    display: flex;
    flex: 1;
    min-width: 0;
    min-height: 0;
  }

  .camp-toc-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    min-height: calc(var(--space-6) + var(--space-1));
    padding: var(--space-2) var(--space-3);
    background: transparent;
    border: none;
    border-radius: var(--radius-md);
    color: var(--ink-dim);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .camp-toc-row:hover {
    background: var(--ground-veil);
    color: var(--ink);
  }

  .camp-toc-row:active {
    transform: scale(0.98);
  }

  .camp-toc-row-on,
  .camp-toc-row-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .camp-toc-row:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .camp-toc-nest {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding-inline-start: var(--space-3);
    margin-inline-start: var(--space-3);
    border-inline-start: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .camp-toc-row-name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .camp-toc-row-meta {
    font-family: var(--font-figures);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-faint);
  }

  .camp-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .camp-alarm {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-4);
    border-radius: var(--radius-lg);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
  }

  .camp-alarm-text {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  @container page (max-width: 44rem) {
    .camp-hero-covered {
      grid-template-columns: minmax(0, 1fr);
    }

    .camp-tiles {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: var(--space-3);
    }
  }
</style>
