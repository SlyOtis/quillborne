<script lang="ts">
  import { deleteCampaignMap, postCampaignMap, postFile, putCampaignMap } from '$lib/api'
  import type { Campaign, CampaignMap, CampaignRecordKind, Character, MapLayer, MapMarker, MapMarkerKind } from '$lib/api/types'
  import { onDestroy, untrack } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { putQuery, query } from '$lib/navigation'
  import { marDocumentFromJson, marDocumentToMarkdown } from '@nimling/marblocks/core'
  import { RESOURCES, type Entry, type Item, type Place, type Resource, type Session } from '$lib/resources'
  import { ACCESS_READ } from '$lib/api/generated_auth'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import AccessDialog, { type AccessGrant } from '$components/AccessDialog.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Field from '$components/ui/Field.svelte'
  import Fold from '$components/ui/Fold.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import Tree from '$components/ui/Tree.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import MapCanvas from './MapCanvas.svelte'
  import MapIcon from './MapIcon.svelte'
  import Glyph, { type GlyphName } from '$components/ui/Glyph.svelte'
  import DocumentEditor from '$components/nimap/DocumentEditor.svelte'
  import MapView from '$components/nimap/MapView.svelte'
  import { createDocument, createLevel, type MapDocument } from '$lib/nimap'
  import { orderedLevels } from '$lib/nimap-editor/levels'
  import { getLook } from '$lib/nimap-editor/look'
  import { holds } from '$lib/access'
  import { MAP_TOOL_DELETE, MAP_TOOL_LAYERS, MAP_TOOL_PINS, MAP_TOOL_PLAN, MAP_TOOL_REVEAL } from '$lib/api/generated'

  let {
    campaignId,
    canAdd = false,
    locations = [],
    npcs = [],
    maps = [],
    sessions = [],
    items = [],
    entries = [],
    selectedId = $bindable(null),
    editing = $bindable(null)
  }: {
    /** Campaign the maps belong to. */
    campaignId: string
    /** Lets the reader add a map, for they hold write on the campaign; every other tool goes by the access they hold on the map. */
    canAdd?: boolean
    /** Places a pin can stand for. */
    locations?: Place[]
    /** The NPC characters a pin can stand for. */
    npcs?: Character[]
    /** Every map the campaign holds, newest listener state. */
    maps?: CampaignMap[]
    /** The campaign's written sessions a pin can stand for. */
    sessions?: Session[]
    /** The campaign's items a pin can stand for. */
    items?: Item[]
    /** The campaign's Scribe pages a pin can stand for. */
    entries?: Entry[]
    /** The map on the canvas, bound to the address. */
    selectedId?: string | null
    /** The marker the editor is open on, bound to the address. */
    editing?: string | null
  } = $props()

  const FAMILIES: { name: string; kinds: MapMarkerKind[] }[] = [
    { name: 'Settlements', kinds: ['region', 'city', 'town', 'village', 'camp', 'market'] },
    { name: 'Strongholds', kinds: ['keep', 'tower', 'temple', 'shrine', 'inn', 'forge'] },
    { name: 'Depths', kinds: ['dungeon', 'cave', 'ruin', 'grave', 'portal', 'bridge'] },
    { name: 'Wilds', kinds: ['forest', 'mountain', 'swamp', 'lake', 'harbour', 'road'] },
    { name: 'Marks', kinds: ['npc', 'battle', 'danger', 'treasure', 'note'] }
  ]

  const KINDS: MapMarkerKind[] = FAMILIES.flatMap((family) => family.kinds)

  let error = $state<string | null>(null)
  let busy = $state(false)
  let sharing = $state(false)
  const table = $derived($userCampaigns.find((one) => one.id === campaignId) ?? null)
  let title = $state('')
  let adding = $state(false)
  let shown = $state<Record<string, boolean>>({ pins: true, sources: false, layers: false, chart: false })

  type Source = { key: string; title: string; word: string; glyph: GlyphName; kind: MapMarkerKind; record_kind?: CampaignRecordKind; record_id?: string; link_map_id?: string }

  let placing = $state<MapMarkerKind | null>(null)
  let seed = $state<Source | null>(null)
  const hunt = $derived($query.get('pinSearch') ?? '')
  const tooling = $derived($query.get('tools') === 'open')

  function putTools(open: boolean) {
    putQuery({ tools: open ? 'open' : null })
  }

  function pickKind(kind: MapMarkerKind) {
    seed = null
    placing = placing === kind ? null : kind
  }

  function pickSource(source: Source) {
    seed = source
    placing = source.kind
  }

  function toggle(id: string) {
    shown = { ...shown, [id]: !shown[id] }
  }

  const visible = $derived(maps.filter((map) => map.is_visible || holds(map.access, MAP_TOOL_REVEAL)))
  const selected = $derived(visible.find((map) => map.id === selectedId) ?? visible[0] ?? null)
  const may = $derived({
    pins: holds(selected?.access, MAP_TOOL_PINS),
    layers: holds(selected?.access, MAP_TOOL_LAYERS),
    reveal: holds(selected?.access, MAP_TOOL_REVEAL),
    plan: holds(selected?.access, MAP_TOOL_PLAN),
    drop: holds(selected?.access, MAP_TOOL_DELETE)
  })
  const tooled = $derived(canAdd || Object.values(may).some(Boolean))
  const levels = $derived(selected?.plan ? orderedLevels(selected.plan) : [])
  const level = $derived(levels.find((one) => one.id === levelId) ?? levels[0] ?? null)

  const view = $derived($query.get('display') === 'plan' ? 'plan' : 'picture')
  let drawing = $state(false)
  const levelId = $derived($query.get('level'))
  let saving: ReturnType<typeof setTimeout> | undefined

  function putPlan(plan: MapDocument) {
    const mapId = selected?.id
    if (!mapId) return
    clearTimeout(saving)
    saving = setTimeout(() => {
      putCampaignMap(campaignId, mapId, { plan }).catch(report)
    }, 600)
  }

  function chooseImage(): Promise<string | null> {
    return new Promise((resolve) => {
      const input = document.createElement('input')
      input.type = 'file'
      input.accept = 'image/*'
      input.onchange = async () => {
        const file = input.files?.[0]
        if (!file) return resolve(null)
        try {
          resolve((await postFile(file, { kind: 'campaignMap', campaignId })).url)
        } catch (reason) {
          report(reason)
          resolve(null)
        }
      }
      input.oncancel = () => resolve(null)
      input.click()
    })
  }

  onDestroy(() => clearTimeout(saving))
  const marker = $derived(selected?.markers.find((entry) => entry.id === editing) ?? null)

  async function putVisible(grant: AccessGrant) {
    if (!selected) return
    busy = true
    try {
      await putCampaignMap(campaignId, selected.id, { is_visible: grant.claims.includes(campaignId) })
      sharing = false
    } catch (reason) {
      report(reason)
    } finally {
      busy = false
    }
  }

  function report(reason: unknown) {
    error = reason instanceof Error ? reason.message : String(reason)
  }

  async function addMap(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    if (!file) return

    busy = true
    error = null
    try {
      const { url } = await postFile(file, { kind: 'campaignMap', campaignId })
      selectedId = await postCampaignMap(campaignId, {
        title: title.trim() || file.name.replace(/\.[^.]+$/, ''),
        image_url: url
      })
      title = ''
      adding = false
    } catch (reason) {
      report(reason)
    } finally {
      busy = false
      input.value = ''
    }
  }

  async function addLayer(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    if (!file || !selected) return

    busy = true
    error = null
    try {
      const { url } = await postFile(file, { kind: 'campaignMap', campaignId })
      const previous = selected.layers[selected.layers.length - 1]
      const layer: MapLayer = {
        id: `${Date.now()}`,
        title: file.name.replace(/\.[^.]+$/, ''),
        image_url: url,
        min_zoom: previous ? Math.min(previous.max_zoom, selected.max_zoom) : Math.round(selected.max_zoom / 2),
        max_zoom: selected.max_zoom
      }
      await putCampaignMap(campaignId, selected.id, { layers: [...selected.layers, layer] })
    } catch (reason) {
      report(reason)
    } finally {
      busy = false
      input.value = ''
    }
  }

  async function putLayer(layerId: string, updates: Partial<MapLayer>) {
    if (!selected) return
    const next = selected.layers.map((entry) => (entry.id === layerId ? { ...entry, ...updates } : entry))
    await putCampaignMap(campaignId, selected.id, { layers: next }).catch(report)
  }

  async function deleteLayer(layerId: string) {
    if (!selected) return
    const next = selected.layers.filter((entry) => entry.id !== layerId)
    await putCampaignMap(campaignId, selected.id, { layers: next }).catch(report)
  }

  async function place(x: number, y: number) {
    if (!selected || !placing) return

    const pin: MapMarker = {
      id: `${Date.now()}`,
      title: seed?.title ?? `New ${placing}`,
      kind: placing,
      x,
      y,
      is_visible: false,
      min_zoom: selected.min_zoom,
      max_zoom: selected.max_zoom,
      ...(seed?.record_kind && seed.record_id ? { record_kind: seed.record_kind, record_id: seed.record_id } : {}),
      ...(seed?.link_map_id ? { link_map_id: seed.link_map_id } : {})
    }

    const child = seed?.link_map_id
    placing = null
    seed = null
    editing = pin.id
    await putCampaignMap(campaignId, selected.id, { markers: [...selected.markers, pin] }).catch(report)
    if (child) await putCampaignMap(campaignId, child, { parent_map_id: selected.id }).catch(report)
  }

  const sources = $derived<Source[]>([
    ...entries.map((one) => ({ key: `entry:${one.id}`, title: one.title, word: 'Page', glyph: 'scroll' as const, kind: 'note' as const, record_kind: 'entry' as const, record_id: one.id })),
    ...locations.map((one) => ({ key: `place:${one.id}`, title: one.title, word: 'Place', glyph: 'mappin' as const, kind: KINDS.find((kind) => kind === one.category) ?? 'town', record_kind: 'place' as const, record_id: one.id })),
    ...npcs.map((npc) => ({ key: `character:${npc.id}`, title: npc.metadata.name, word: 'NPC', glyph: 'character' as const, kind: 'npc' as const, record_kind: 'character' as const, record_id: npc.id })),
    ...items.map((one) => ({ key: `item:${one.id}`, title: one.title, word: 'Item', glyph: 'chest' as const, kind: 'treasure' as const, record_kind: 'item' as const, record_id: one.id })),
    ...sessions.map((one) => ({ key: `session:${one.id}`, title: one.title, word: 'Session', glyph: 'calendar' as const, kind: 'note' as const, record_kind: 'session' as const, record_id: one.id })),
    ...visible.filter((one) => one.id !== selected?.id).map((one) => ({ key: `map:${one.id}`, title: one.title, word: 'Map', glyph: 'map' as const, kind: 'portal' as const, link_map_id: one.id }))
  ])

  function pickFound(key: string) {
    const source = sources.find((one) => one.key === key)
    if (source) pickSource(source)
  }

  const found = $derived.by(() => {
    const wanted = hunt.trim().toLowerCase()
    return (wanted ? sources.filter((one) => one.title.toLowerCase().includes(wanted)) : sources).slice(0, 12)
  })

  async function putMarker(markerId: string, updates: Partial<MapMarker>) {
    if (!selected) return
    const next = selected.markers.map((entry) => (entry.id === markerId ? { ...entry, ...updates } : entry))
    await putCampaignMap(campaignId, selected.id, { markers: next }).catch(report)
  }

  async function deleteMarker(markerId: string) {
    if (!selected) return
    if (editing === markerId) editing = null
    const next = selected.markers.filter((entry) => entry.id !== markerId)
    await putCampaignMap(campaignId, selected.id, { markers: next }).catch(report)
  }

  async function linkMap(markerId: string, childId: string) {
    if (!selected) return
    await putMarker(markerId, { link_map_id: childId || undefined })
    if (childId) await putCampaignMap(campaignId, childId, { parent_map_id: selected.id }).catch(report)
  }

  function getRecord(pin: MapMarker) {
    if (!pin.record_id) return null
    if (pin.record_kind === 'character') {
      const who = npcs.find((one) => one.id === pin.record_id)
      return who ? { word: 'NPC', title: who.metadata.name, body: who.character.info.description, image: who.character.info.imageUrl, href: `/main/character/${who.id}` } : null
    }
    if (pin.record_kind === 'entry') {
      const page = entries.find((one) => one.id === pin.record_id)
      return page ? { word: 'Page', title: page.title, body: page.description || getPageText(page.content), image: page.image, href: `/main/scribe/${page.id}` } : null
    }
    const part = pin.record_kind === 'place' ? 'places' : pin.record_kind === 'item' ? 'items' : pin.record_kind === 'session' ? 'sessions' : null
    const rows: Resource[] = part === 'places' ? locations : part === 'items' ? items : part === 'sessions' ? sessions : []
    const one = rows.find((row) => row.id === pin.record_id)
    return one && part ? { word: RESOURCES[part].one, title: one.title, body: one.description, image: one.image, href: `/main/campaign/${campaignId}/${part}/${one.id}` } : null
  }

  function getPageText(content: string): string {
    if (!content) return ''
    try {
      return marDocumentToMarkdown(marDocumentFromJson(content))
        .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
        .replace(/[#*_>`~|]/g, '')
    } catch {
      return ''
    }
  }

  function getExcerpt(text: string): string {
    const flat = text.replace(/\s+/g, ' ').trim()
    if (flat.length <= 140) return flat
    return `${flat.slice(0, flat.lastIndexOf(' ', 140) > 80 ? flat.lastIndexOf(' ', 140) : 140)}…`
  }

  function lookup(pin: MapMarker) {
    const record = getRecord(pin)
    const child = pin.link_map_id ? visible.find((one) => one.id === pin.link_map_id) : null
    const lines = [
      record ? `${record.word}: ${record.title}.` : '',
      child ? `Opens the map ${child.title}.` : '',
      getExcerpt(record?.body || pin.description || '')
    ]
    return {
      name: pin.title,
      note: pin.kind,
      body: lines.filter(Boolean).join(' '),
      image: record?.image || child?.image_url || '',
      href: record?.href
    }
  }

  function open(pin: MapMarker) {
    const card = lookup(pin)
    if (card.href) navigate(card.href)
  }

  function follow(pin: MapMarker) {
    if (pin.link_map_id && visible.some((map) => map.id === pin.link_map_id)) {
      selectedId = pin.link_map_id
      editing = null
      return
    }
    if (!may.pins) return
    editing = pin.id
    putTools(true)
  }

  function pickLayer(action: string, layerId: string) {
    if (action === 'remove') void deleteLayer(layerId)
  }

  function pickMap(action: string) {
    if (action === 'remove' && selected) deleteCampaignMap(campaignId, selected.id).catch(report)
  }

  function pickPin(action: string, markerId: string) {
    if (action === 'remove') void deleteMarker(markerId)
  }
</script>

{#snippet controls()}
  {#if level}
    <IconBtn title="The picture" active={view === 'picture'} onclick={() => putQuery({ display: null, level: null }, 'push')}>
      <Glyph name="picture" />
    </IconBtn>
    <IconBtn title="The plan in 3D" active={view === 'plan'} onclick={() => putQuery({ display: 'plan' }, 'push')}>
      <Glyph name="cube" />
    </IconBtn>
  {/if}
  {#if view === 'plan' && levels.length > 1}
    <Dropdown label="Level" glyph="floorplan" value={level?.id} options={levels.map((one) => ({ value: one.id, label: one.name }))} onchange={(next) => putQuery({ level: next }, 'push')} />
  {/if}
{/snippet}

<section class="dnd-maps">
  {#if error}
    <p class="dnd-maps-error">{error}</p>
  {/if}

  {#if !selected}
    <div class="dnd-maps-empty">
      <p class="dnd-maps-note">No map has been shared yet.</p>
    </div>
  {:else if view === 'plan' && level}
    <div class="dnd-maps-scene">
      <MapView {level} look={getLook()} />
      <div class="dnd-maps-bar" role="group" aria-label="The plan">{@render controls()}</div>
    </div>
  {:else}
    <MapCanvas
      map={selected}
      canEdit={may.pins}
      addressed
      {placing}
      onPlace={place}
      onSelect={follow}
      onDescend={follow}
      {lookup}
      onOpen={open}
      {controls}
    />
  {/if}

  {#if tooled}
  <div class="dnd-maps-tools" class:dnd-maps-tools-open={tooling} role="region" aria-label="Map tools">
    <header class="dnd-maps-head">
      <Glyph name="wrench" />
      <span class="dnd-maps-head-title">Map tools</span>
      {#if canAdd}
        <IconBtn title="Add a map" onclick={() => (adding = true)}><Glyph name="add" /></IconBtn>
      {/if}
      <IconBtn title={tooling ? 'Collapse the tools' : 'Expand the tools'} expanded={tooling} onclick={() => putTools(!tooling)}>
        <Glyph name={tooling ? 'chevronup' : 'chevrondown'} />
      </IconBtn>
    </header>

    <div class="dnd-maps-fold">
      <div class="dnd-scroll dnd-maps-body" inert={!tooling}>
        {#if !selected}
          <p class="dnd-maps-note">No map yet. Add one to start placing pins.</p>
        {:else}
          {#if may.plan || may.reveal || may.drop}
            <Fold title="This map" glyph="map" variant="row" count={selected.is_visible ? 'shared' : 'hidden'} open={shown.chart} ontoggle={() => toggle('chart')}>
              <div class="dnd-maps-acts">
                {#if may.plan}
                  <Button variant="plain" size="sm" onclick={() => (drawing = true)}><Glyph name="wall" /> Draw the plan</Button>
                {/if}
                {#if may.reveal}
                  <Button variant="plain" size="sm" onclick={() => (sharing = true)}>
                    <Glyph name={selected.is_visible ? 'reveal' : 'conceal'} />
                    Access
                  </Button>
                {/if}
                {#if may.drop}
                  <span class="dnd-maps-acts-end">
                    <Menu label="More for {selected.title}" glyph="more" groups={[{ title: selected.title, items: [{ value: 'remove', label: 'Delete the map' }] }]} onpick={pickMap} />
                  </span>
                {/if}
              </div>
            </Fold>
          {/if}

          {#if may.pins}
          <Fold title="Drop a pin" glyph="mappin" variant="row" count={selected.markers.length} open={shown.pins} ontoggle={() => toggle('pins')}>
            {#each FAMILIES as family (family.name)}
              <p class="dnd-maps-title">{family.name}</p>
              <div class="dnd-maps-kinds">
                {#each family.kinds as kind (kind)}
                  <IconBtn title="Place a {kind} pin" active={placing === kind && !seed} onclick={() => pickKind(kind)}>
                    <MapIcon {kind} size={18} />
                  </IconBtn>
                {/each}
              </div>
            {/each}
            {#if placing}
              <p class="dnd-maps-note">Click the map to drop a {placing} pin at the current zoom.</p>
            {/if}
          </Fold>

          <Fold title="Pin from the campaign" glyph="link" variant="row" count={sources.length} open={shown.sources} ontoggle={() => toggle('sources')}>
            <SearchInput value={hunt} placeholder="Search pages, places, NPCs, items, sessions and maps..." label="Search the campaign" onsearch={(next) => putQuery({ pinSearch: next || null })} />
            {#if found.length > 0}
              <Tree rows={found.map((one) => ({ id: one.key, title: one.title, mark: one.word, glyph: one.glyph }))} on={seed?.key ?? ''} onopen={pickFound} />
            {:else}
              <p class="dnd-maps-note">Nothing in the campaign matches.</p>
            {/if}
          </Fold>

          {#if marker}
            <Fold title={marker.title} glyph="edit" variant="row" count={marker.kind} open ontoggle={() => (editing = null)}>
              <div class="dnd-maps-form">
                <Field label="Title" id="pin-title">
                  <input id="pin-title" value={marker.title} onchange={(e) => putMarker(marker.id, { title: e.currentTarget.value })} />
                </Field>
                <Field label="Description" id="pin-description">
                  <textarea id="pin-description" rows="2" value={marker.description ?? ''} onchange={(e) => putMarker(marker.id, { description: e.currentTarget.value })}></textarea>
                </Field>
                <div class="dnd-maps-pair">
                  <Field label="Icon" id="pin-kind">
                    <Dropdown id="pin-kind" label="Icon" value={marker.kind} options={KINDS.map((kind) => ({ value: kind, label: kind }))} onchange={(next) => putMarker(marker.id, { kind: next as MapMarkerKind })} />
                  </Field>
                  <Field label="Opens map" id="pin-link">
                    <Dropdown id="pin-link" label="Opens map" glyph="link" value={marker.link_map_id ?? ''} options={[{ value: '', label: 'None' }, ...maps.filter((entry) => entry.id !== selected.id).map((entry) => ({ value: entry.id, label: entry.title }))]} onchange={(next) => linkMap(marker.id, next)} />
                  </Field>
                </div>
                <Field label="Stands for" id="pin-record">
                  <Dropdown
                    id="pin-record"
                    label="Stands for"
                    value={marker.record_kind && marker.record_id ? `${marker.record_kind}:${marker.record_id}` : ''}
                    options={[
                      { value: '', label: 'Nothing' },
                      ...locations.map((place) => ({ value: `place:${place.id}`, label: `Place — ${place.title}` })),
                      ...npcs.map((npc) => ({ value: `character:${npc.id}`, label: `NPC — ${npc.metadata.name}` }))
                    ]}
                    onchange={(next) => {
                      const [kind, id] = next.split(':')
                      putMarker(marker.id, { record_kind: id ? (kind as CampaignRecordKind) : undefined, record_id: id || undefined })
                    }}
                  />
                </Field>
                <div class="dnd-maps-pair">
                  <Field label="Appears from zoom" id="pin-min">
                    <input id="pin-min" type="number" step="0.1" min={selected.min_zoom} max={selected.max_zoom} value={marker.min_zoom} onchange={(e) => putMarker(marker.id, { min_zoom: Number(e.currentTarget.value) })} />
                  </Field>
                  <Field label="Gone past zoom" id="pin-max">
                    <input id="pin-max" type="number" step="0.1" min={selected.min_zoom} max={selected.max_zoom} value={marker.max_zoom} onchange={(e) => putMarker(marker.id, { max_zoom: Number(e.currentTarget.value) })} />
                  </Field>
                </div>
                <div class="dnd-maps-acts">
                  <Button variant="plain" size="sm" onclick={() => putMarker(marker.id, { is_visible: !marker.is_visible })}>
                    <Glyph name={marker.is_visible ? 'conceal' : 'reveal'} />
                    {marker.is_visible ? 'Hide from the players' : 'Reveal to the players'}
                  </Button>
                  <span class="dnd-maps-acts-end">
                    <Menu label="More for {marker.title}" glyph="more" groups={[{ title: marker.title, items: [{ value: 'remove', label: 'Remove the pin' }] }]} onpick={(action) => pickPin(action, marker.id)} />
                  </span>
                </div>
              </div>
            </Fold>
          {/if}
          {/if}

          {#if may.layers}
          <Fold title="Detail layers" glyph="images" variant="row" count={selected.layers.length} open={shown.layers} ontoggle={() => toggle('layers')}>
            <p class="dnd-maps-note">A layer replaces the picture once the zoom passes its threshold.</p>
            {#each selected.layers as entry (entry.id)}
              <div class="dnd-maps-layer">
                <div class="dnd-maps-row">
                  <input class="dnd-maps-input" aria-label="Layer name" value={entry.title} onchange={(e) => putLayer(entry.id, { title: e.currentTarget.value })} />
                  <Menu label="More for {entry.title}" glyph="more" groups={[{ title: entry.title, items: [{ value: 'remove', label: 'Remove the layer' }] }]} onpick={(action) => pickLayer(action, entry.id)} />
                </div>
                <div class="dnd-maps-row">
                  <label class="dnd-maps-inline">from <input class="dnd-maps-number" type="number" step="0.1" value={entry.min_zoom} onchange={(e) => putLayer(entry.id, { min_zoom: Number(e.currentTarget.value) })} /></label>
                  <label class="dnd-maps-inline">to <input class="dnd-maps-number" type="number" step="0.1" value={entry.max_zoom} onchange={(e) => putLayer(entry.id, { max_zoom: Number(e.currentTarget.value) })} /></label>
                </div>
                <div class="dnd-maps-row">
                  <label class="dnd-maps-inline">x <input class="dnd-maps-number" type="number" step="0.01" min="0" max="1" value={entry.x ?? 0} onchange={(e) => putLayer(entry.id, { x: Number(e.currentTarget.value) })} /></label>
                  <label class="dnd-maps-inline">y <input class="dnd-maps-number" type="number" step="0.01" min="0" max="1" value={entry.y ?? 0} onchange={(e) => putLayer(entry.id, { y: Number(e.currentTarget.value) })} /></label>
                  <label class="dnd-maps-inline">w <input class="dnd-maps-number" type="number" step="0.01" min="0" max="1" value={entry.width ?? ''} placeholder="whole" onchange={(e) => putLayer(entry.id, { width: e.currentTarget.value === '' ? undefined : Number(e.currentTarget.value) })} /></label>
                  <label class="dnd-maps-inline">h <input class="dnd-maps-number" type="number" step="0.01" min="0" max="1" value={entry.height ?? ''} placeholder="whole" onchange={(e) => putLayer(entry.id, { height: e.currentTarget.value === '' ? undefined : Number(e.currentTarget.value) })} /></label>
                </div>
              </div>
            {/each}
            <label class="dnd-maps-upload">
              <span class="dnd-maps-upload-word"><Glyph name="add" /> Add a detail layer</span>
              <input type="file" accept="image/*" disabled={busy} onchange={addLayer} />
            </label>
          </Fold>
          {/if}
        {/if}
      </div>
    </div>
  </div>
  {/if}

  {#if adding}
    <BaseDialog bind:isOpen={adding} title="Add a map" width="420px">
      <div class="dnd-maps-form dnd-maps-dialog">
        <Field label="Title" id="map-title" help="Left blank, the file name is used.">
          <input id="map-title" bind:value={title} placeholder="The Sword Coast" />
        </Field>
        <label class="dnd-maps-upload">
          <span class="dnd-maps-upload-word"><Glyph name="picture" /> {busy ? 'Uploading...' : 'Choose an image'}</span>
          <input type="file" accept="image/*" disabled={busy} onchange={addMap} />
        </label>
      </div>
    </BaseDialog>
  {/if}

  {#if drawing && selected}
    <dialog class="dnd-maps-drawing" aria-label="Draw the plan" {@attach (element: HTMLDialogElement) => element.showModal()} onclose={() => (drawing = false)}>
      {#key selected.id}
        <DocumentEditor
          document={selected.plan ?? createDocument({ name: selected.title, levels: [createLevel({ name: '1' })] })}
          title={selected.title}
          onchange={putPlan}
          {chooseImage}
          actions={[{ label: 'Done', primary: true, run: () => (drawing = false) }]}
        />
      {/key}
    </dialog>
  {/if}
</section>

{#if sharing && selected}
  <AccessDialog
    bind:isOpen={sharing}
    title="Access"
    description="Your table sees this map once it is shared with it."
    claims={[
      {
        id: campaignId,
        label: table?.name ?? 'This table',
        glyph: 'campaign',
        word: 'campaign',
        meta: 'The dungeon master and every seated player',
        access: selected.is_visible ? ACCESS_READ : undefined
      }
    ]}
    selectedClaims={[campaignId]}
    accessOptions={['read']}
    claimsLabel="Tables"
    claimsDescription="Each table named here sees this map and its pins."
    claimPlaceholder="Type a campaign"
    confirmLabel="Save"
    {busy}
    {error}
    onconfirm={putVisible}
  />
{/if}

<style>
  .dnd-maps {
    position: relative;
    flex: 1;
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .dnd-maps-empty {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-4);
  }

  .dnd-maps-scene {
    position: relative;
    flex: 1;
    min-height: 0;
    display: flex;
    overflow: hidden;
  }

  .dnd-maps-bar {
    position: absolute;
    right: var(--space-3);
    bottom: var(--space-3);
    z-index: 3;
    display: flex;
    align-items: center;
    gap: var(--space-0);
    padding: var(--space-0);
    background: var(--ground-raised);
    border-radius: var(--radius-pill);
    box-shadow: var(--shadow-md);
    white-space: nowrap;
  }

  .dnd-maps-tools {
    --tools-reach: 0;
    position: absolute;
    top: var(--space-3);
    right: var(--space-3);
    z-index: 6;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    inline-size: min(var(--size-chat-max), calc(100% - var(--space-6)));
    max-block-size: calc(100% - var(--space-6));
    border-radius: var(--radius-lg);
    background: var(--ground-deep);
    box-shadow: var(--shadow-lg);
    color: var(--ink);
    overflow: hidden;
  }

  .dnd-maps-tools-open {
    --tools-reach: 100vh;
  }

  .dnd-maps-fold {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: var(--tools-reach);
    overflow: hidden;
    transition: max-height var(--speed) var(--ease);
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-maps-fold {
      transition: none;
    }
  }

  .dnd-maps-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1) var(--space-2) var(--space-1) var(--space-4);
    color: var(--metal);
  }

  .dnd-maps-head-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-maps-body {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow-y: auto;
  }

  .dnd-maps-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-maps-dialog {
    padding: var(--space-4) var(--space-5) var(--space-5);
  }

  .dnd-maps-acts,
  .dnd-maps-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
  }

  .dnd-maps-acts-end {
    margin-inline-start: auto;
  }

  .dnd-maps-layer {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .dnd-maps-drawing {
    inline-size: 100%;
    block-size: 100%;
    max-inline-size: none;
    max-block-size: none;
    margin: 0;
    padding: 0;
    border: none;
    color: var(--ink);
    background: var(--ground-deep);
  }

  .dnd-maps-drawing[open] {
    display: flex;
  }

  .dnd-maps-kinds {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: var(--space-0);
    justify-items: center;
  }

  .dnd-maps-title {
    margin: 0;
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-maps-pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-2);
  }

  .dnd-maps-input,
  .dnd-maps-number {
    min-width: 0;
    padding: var(--space-1) var(--space-2);
    background: transparent;
    border: none;
    border-block-end: var(--border-hair) solid color-mix(in srgb, var(--ink) 18%, transparent);
    border-radius: 0;
    color: var(--ink);
    font-family: inherit;
    font-size: var(--text-sm);
    transition: box-shadow var(--speed) var(--ease);
  }

  .dnd-maps-input:focus,
  .dnd-maps-number:focus {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-maps-input {
    flex: 1;
  }

  .dnd-maps-number {
    width: 4.5rem;
    font-family: var(--font-figures);
    font-variant-numeric: lining-nums tabular-nums;
  }

  .dnd-maps-inline {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-maps-upload {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-maps-upload-word {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--metal);
  }

  .dnd-maps-upload input {
    font-family: inherit;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-maps-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-maps-error {
    margin: 0;
    padding: var(--space-2) var(--space-4);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    color: var(--ink);
    font-size: var(--text-sm);
  }
</style>
