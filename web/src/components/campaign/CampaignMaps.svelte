<script lang="ts">
  import { deleteCampaignMap, deleteCampaignMapMark, getCampaignGuards, getCampaignMapMarksQuery, getCampaignMapMarksQueryStream, postCampaignMap, postCampaignMapMark, postFile, putCampaignMap, putCampaignMapMark, getCampaignsQuery } from '$lib/api'
  import type { Campaign, CampaignMap, CampaignRecordKind, Character, Guard, MapAreaFields, MapAreaShape, MapLayer, MapMark, MapMarker, MapMarkerKind, MapPinFields } from '$lib/api/types'
  import { onDestroy, untrack, type Snippet } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { putQuery, query } from '$lib/navigation'
  import { marDocumentFromJson } from '@nimling/marblocks/core'
  import { marDocumentToMarkdown } from '@nimling/marblocks/formats/markdown'
  import { RESOURCES, type Entry, type Item, type Place, type Resource, type Session } from '$lib/resources'
  import { ACCESS_READ } from '$lib/api/generated_auth'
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
  import MapTools, { getPinEditing, KINDS } from '$components/ui/MapTools.svelte'
  import FloatPanel from '$components/ui/FloatPanel.svelte'
  import Glyph, { ACTION_GLYPHS, type GlyphName } from '$components/ui/Glyph.svelte'
  import DocumentEditor from '$components/nimap/DocumentEditor.svelte'
  import MapView from '$components/nimap/MapView.svelte'
  import { createDocument, createLevel, type MapDocument } from '$lib/nimap'
  import { orderedLevels } from '$lib/nimap-editor/levels'
  import { getLook } from '$lib/nimap-editor/look'
  import { holds } from '$lib/access'
  import { MAP_TOOL_DELETE, MAP_TOOL_LAYERS, MAP_TOOL_PINS, MAP_TOOL_PLAN, MAP_TOOL_REVEAL } from '$lib/api/generated'

  const campaignList = getCampaignsQuery()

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
    editing = $bindable(null),
    acts = $bindable(null),
    dock = $bindable(null)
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
    /** The open map's own acts the reader may do, for the page to draw in one menu beside its crumbs. */
    acts?: { title: string; items: { value: string; label: string }[]; pick: (action: string) => void } | null
    /** The tools as the page docks them in its end drawer, while the address holds `side`. */
    dock?: Snippet | null
  } = $props()

  let error = $state<string | null>(null)
  let busy = $state(false)
  let sharing = $state(false)
  const table = $derived(campaignList.data.value.find((one) => one.id === campaignId) ?? null)
  let title = $state('')
  let adding = $state(false)
  let layerPicker = $state<HTMLInputElement>()
  let shown = $state<Record<string, boolean>>({ pins: true, sources: false, layers: false })

  type Source = { key: string; title: string; word: string; glyph: GlyphName; kind: MapMarkerKind; record_kind?: CampaignRecordKind; record_id?: string; link_map_id?: string }

  let placing = $state<MapMarkerKind | null>(null)
  let seed = $state<Source | null>(null)
  const hunt = $derived($query.get('pinSearch') ?? '')

  function pickKind(kind: MapMarkerKind) {
    seed = null
    shaping = null
    placing = placing === kind ? null : kind
  }

  function pickSource(source: Source) {
    seed = source
    shaping = null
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
  const markList = getCampaignMapMarksQuery(() => campaignId, () => selected?.id ?? '')
  const marks = $derived<MapMark[]>(markList.data.value ?? [])
  const areas = $derived(marks.filter((one): one is Extract<MapMark, { kind: 'area' }> => one.kind === 'area'))
  const guarded = $derived(marks.filter((one): one is Extract<MapMark, { kind: 'pin' }> => one.kind === 'pin'))
  const guardedPins = $derived<MapMarker[]>(guarded.map((one) => ({ ...one.fields, id: one.id, title: one.title, is_visible: true })))
  const pins = $derived([...(selected?.markers ?? []), ...guardedPins])
  const chart = $derived(selected ? { ...selected, markers: pins } : null)
  const marker = $derived(pins.find((entry) => entry.id === editing) ?? null)

  $effect(() => getCampaignMapMarksQueryStream(campaignId))

  let guards = $state<Guard[]>([])

  $effect(() => {
    guards = []
    const asked = campaignId
    if (!asked || !may.pins) return
    void getCampaignGuards(asked)
      .then((held) => {
        if (asked === campaignId) guards = held
      })
      .catch(() => undefined)
  })

  const guardOptions = $derived([{ value: '', label: 'No guard: whoever sees the map' }, ...guards.map((one) => ({ value: one.id, label: one.name }))])

  function getPinFields(pin: MapMarker): MapPinFields {
    const { id: _id, title: _title, is_visible: _shown, ...fields } = pin
    return fields
  }

  async function guardPin(pin: MapMarker, guardId: string) {
    if (!selected) return
    const mark = guarded.find((one) => one.id === pin.id)
    try {
      if (!mark && guardId) {
        const made = await postCampaignMapMark(campaignId, selected.id, { kind: 'pin', title: pin.title, fields: getPinFields(pin), guard_id: guardId })
        await putCampaignMap(campaignId, selected.id, { markers: selected.markers.filter((entry) => entry.id !== pin.id) })
        editing = made.id
      } else if (mark && guardId) {
        await putCampaignMapMark(campaignId, selected.id, mark.id, { guard_id: guardId })
      } else if (mark) {
        const back: MapMarker = { ...mark.fields, id: `${Date.now()}`, title: mark.title, is_visible: false }
        await putCampaignMap(campaignId, selected.id, { markers: [...selected.markers, back] })
        await deleteCampaignMapMark(campaignId, selected.id, mark.id)
        editing = back.id
      }
    } catch (reason) {
      report(reason)
    }
  }

  let shaping = $state<MapAreaShape | null>(null)
  let areaId = $state<string | null>(null)
  const area = $derived(areas.find((one) => one.id === areaId) ?? null)

  function pickShape(shape: MapAreaShape) {
    placing = null
    seed = null
    shaping = shaping === shape ? null : shape
  }

  async function drawArea(shape: MapAreaShape, points: [number, number][]) {
    if (!selected) return
    shaping = null
    try {
      const made = await postCampaignMapMark(campaignId, selected.id, { kind: 'area', title: `New ${shape} area`, fields: { shape, points } })
      areaId = made.id
    } catch (reason) {
      report(reason)
    }
  }

  async function putArea(updates: { title?: string; fields?: Partial<MapAreaFields>; guard_id?: string | null }) {
    if (!selected || !area) return
    const { fields, ...rest } = updates
    await putCampaignMapMark(campaignId, selected.id, area.id, { ...rest, ...(fields ? { fields: { ...area.fields, ...fields } } : {}) }).catch(report)
  }

  async function deleteArea() {
    if (!selected || !area) return
    const gone = area.id
    areaId = null
    await deleteCampaignMapMark(campaignId, selected.id, gone).catch(report)
  }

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
    const mark = guarded.find((one) => one.id === markerId)
    if (mark) {
      const { title, is_visible: _shown, id: _id, ...fields } = updates
      await putCampaignMapMark(campaignId, selected.id, mark.id, { ...(title !== undefined ? { title } : {}), fields: { ...mark.fields, ...fields } }).catch(report)
      return
    }
    const next = selected.markers.map((entry) => (entry.id === markerId ? { ...entry, ...updates } : entry))
    await putCampaignMap(campaignId, selected.id, { markers: next }).catch(report)
  }

  async function deleteMarker(markerId: string) {
    if (!selected) return
    if (editing === markerId) editing = null
    if (guarded.some((one) => one.id === markerId)) {
      await deleteCampaignMapMark(campaignId, selected.id, markerId).catch(report)
      return
    }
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
      getExcerpt(record?.body || pin.description || ''),
      record ? `${record.word}: ${record.title}.` : '',
      child ? `Opens the map ${child.title}.` : ''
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

  function descend(pin: MapMarker) {
    if (!pin.link_map_id || !visible.some((map) => map.id === pin.link_map_id)) return
    selectedId = pin.link_map_id
    editing = null
  }

  function pickLayer(action: string, layerId: string) {
    if (action === 'remove') void deleteLayer(layerId)
  }

  const docked = $derived($query.get('side') === 'tools')
  let focusId = $state<string | null>(null)

  const legendRows = $derived([
    ...[...new Set(pins.map((one) => one.kind))].sort().map((kind) => ({
      id: `kind:${kind}`,
      title: kind,
      glyph: 'mappin' as const,
      kids: pins.filter((one) => one.kind === kind).map((one) => ({ id: one.id, title: one.title, glyph: 'mappin' as const }))
    })),
    ...(areas.length > 0
      ? [{ id: 'kind:area', title: 'areas', glyph: 'map' as const, kids: areas.map((one) => ({ id: one.id, title: one.title, glyph: 'map' as const })) }]
      : [])
  ])

  function focusOn(id: string) {
    if (id.startsWith('kind:')) return
    focusId = id
    if (may.pins && areas.some((one) => one.id === id)) areaId = id
  }

  $effect(() => {
    dock = tooled ? toolsDocked : null
  })

  let picture = $state<HTMLInputElement>()

  function pickMap(action: string) {
    if (!selected) return
    if (action === 'plan') drawing = true
    else if (action === 'share') sharing = true
    else if (action === 'picture') picture?.click()
    else if (action === 'remove') deleteCampaignMap(campaignId, selected.id).catch(report)
  }

  async function putPicture(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    if (!file || !selected) return
    busy = true
    try {
      const { url } = await postFile(file, { kind: 'campaignMap', campaignId })
      await putCampaignMap(campaignId, selected.id, { image_url: url })
    } catch (reason) {
      report(reason)
    } finally {
      busy = false
      input.value = ''
    }
  }

  $effect(() => {
    acts = selected
      ? {
          title: selected.title,
          items: [
            ...(may.plan ? [{ value: 'plan', label: 'Draw the plan' }] : []),
            ...(may.plan ? [{ value: 'picture', label: 'Replace the picture' }] : []),
            ...(may.reveal ? [{ value: 'share', label: 'Share this map' }] : []),
            ...(may.drop ? [{ value: 'remove', label: 'Delete the map' }] : [])
          ],
          pick: pickMap
        }
      : null
  })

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

{#snippet tools(docked: boolean)}
  <MapTools
    {docked}
    dockable
    id={selected?.id ?? campaignId}
    pins={Boolean(selected) && may.pins}
    placing={seed ? null : placing}
    {marker}
    onkind={pickKind}
    onput={(updates) => marker && putMarker(marker.id, updates)}
    onremove={() => marker && deleteMarker(marker.id)}
    onclose={() => (editing = null)}
    {shaping}
    onshape={pickShape}
    cell={selected?.grid ?? null}
    oncell={selected && may.plan ? (cell) => selected && putCampaignMap(campaignId, selected.id, { grid: cell }).catch(report) : undefined}
  >
    {#snippet actions()}
      {#if canAdd}
        <IconBtn title="Add a map" onclick={() => (adding = true)}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
      {/if}
    {/snippet}

    {#snippet foot(pin: MapMarker)}
      {#if !guarded.some((one) => one.id === pin.id)}
        <Button variant="secondary" size="sm" onclick={() => putMarker(pin.id, { is_visible: !pin.is_visible })}>{pin.is_visible ? 'Hide from the players' : 'Reveal to the players'}</Button>
      {/if}
    {/snippet}

    {#if selected && may.plan}
      <section class="dnd-maps-scale" aria-label="Scale">
        <span class="dnd-label">Scale</span>
        <div class="dnd-maps-pair">
          <input class="dnd-num" type="number" aria-label="Units for one pixel of the picture" min="0" step="any" value={selected.unit_per_px} onchange={(e) => selected && putCampaignMap(campaignId, selected.id, { unit_per_px: Number(e.currentTarget.value) }).catch(report)} />
          <input aria-label="Unit" placeholder="ft" value={selected.unit} onchange={(e) => selected && putCampaignMap(campaignId, selected.id, { unit: e.currentTarget.value.trim() }).catch(report)} />
        </div>
      </section>
    {/if}

    {#snippet editor(pin: MapMarker)}
      {#if selected}
        <Field label="Kept behind" id="pin-guard">
          <Dropdown id="pin-guard" label="Kept behind" value={guarded.find((one) => one.id === pin.id)?.guard?.id ?? ''} options={guardOptions} onchange={(next) => guardPin(pin, next)} />
        </Field>
        <Field label="Opens map" id="pin-link">
          <Dropdown id="pin-link" label="Opens map" value={pin.link_map_id ?? ''} options={[{ value: '', label: 'None' }, ...maps.filter((entry) => entry.id !== selected.id).map((entry) => ({ value: entry.id, label: entry.title }))]} onchange={(next) => linkMap(pin.id, next)} />
        </Field>
        <Field label="Stands for" id="pin-record">
          <Dropdown
            id="pin-record"
            label="Stands for"
            value={pin.record_kind && pin.record_id ? `${pin.record_kind}:${pin.record_id}` : ''}
            options={[
              { value: '', label: 'Nothing' },
              ...locations.map((place) => ({ value: `place:${place.id}`, label: `Place — ${place.title}` })),
              ...npcs.map((npc) => ({ value: `character:${npc.id}`, label: `NPC — ${npc.metadata.name}` }))
            ]}
            onchange={(next) => {
              const [kind, id] = next.split(':')
              putMarker(pin.id, { record_kind: id ? (kind as CampaignRecordKind) : undefined, record_id: id || undefined })
            }}
          />
        </Field>
        <div class="dnd-maps-zoom" role="group" aria-label="Shown between zooms">
          <span class="dnd-label">Shown between zooms</span>
          <div class="dnd-maps-pair">
            <input class="dnd-num" type="number" aria-label="Appears from zoom" step="0.1" min={selected.min_zoom} max={selected.max_zoom} value={pin.min_zoom} onchange={(e) => putMarker(pin.id, { min_zoom: Number(e.currentTarget.value) })} />
            <input class="dnd-num" type="number" aria-label="Gone past zoom" step="0.1" min={selected.min_zoom} max={selected.max_zoom} value={pin.max_zoom} onchange={(e) => putMarker(pin.id, { max_zoom: Number(e.currentTarget.value) })} />
          </div>
        </div>
      {/if}
    {/snippet}

  </MapTools>
{/snippet}

{#snippet toolsDocked()}
  {@render tools(true)}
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
      map={chart ?? selected}
      marks={areas}
      {shaping}
      onShape={drawArea}
      onArea={may.pins ? (mark) => (areaId = mark.id) : undefined}
      canEdit={may.pins}
      addressed
      {placing}
      onPlace={place}
      onEdit={may.pins ? (pin) => (editing = pin.id) : undefined}
      edits={may.pins && Boolean(selected) && getPinEditing($query, selected.id)}
      focus={focusId}
      onDescend={descend}
      {lookup}
      onOpen={open}
      {controls}
    />
  {/if}

  {#if tooled && !docked}
    {@render tools(false)}
  {/if}

  <FloatPanel title="Legend" side="start" openKey="legend" id={selected?.id ?? campaignId} glyph="list">
    {#if selected}
      <Fold title="On this map" glyph="mappin" variant="row" count={pins.length + areas.length} empty={pins.length + areas.length === 0} open={shown.pins} ontoggle={() => toggle('pins')}>
        <Tree rows={legendRows} on={focusId ?? ''} onopen={focusOn} />
      </Fold>
    {/if}
      {#if !selected}
        <p class="dnd-maps-note">No map yet. Add one to start placing pins.</p>
      {:else}
        {#if may.pins}
          <Fold title="Pin from the campaign" glyph="link" variant="row" count={sources.length} open={shown.sources} ontoggle={() => toggle('sources')}>
            <SearchInput value={hunt} placeholder="Search pages, places, NPCs, items, sessions and maps..." label="Search the campaign" onsearch={(next) => putQuery({ pinSearch: next || null })} />
            {#if found.length > 0}
              <Tree rows={found.map((one) => ({ id: one.key, title: one.title, mark: one.word, glyph: one.glyph }))} on={seed?.key ?? ''} onopen={pickFound} />
            {:else}
              <p class="dnd-maps-note">Nothing in the campaign matches.</p>
            {/if}
          </Fold>
        {/if}
  
      {#if may.layers}
      <Fold title="Detail layers" glyph="images" variant="row" count={selected.layers.length} open={shown.layers} ontoggle={() => toggle('layers')}>
        <p class="dnd-maps-note">A layer replaces the picture once the zoom passes its threshold.</p>
        {#each selected.layers as entry (entry.id)}
          <div class="dnd-maps-layer">
            <div class="dnd-maps-row">
              <input class="dnd-maps-input" aria-label="Layer name" value={entry.title} onchange={(e) => putLayer(entry.id, { title: e.currentTarget.value })} />
              <Menu label="More for {entry.title}" glyph="morevert" groups={[{ title: entry.title, items: [{ value: 'remove', label: 'Remove the layer' }] }]} onpick={(action) => pickLayer(action, entry.id)} />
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
        <div class="dnd-maps-acts">
          <IconBtn title={busy ? 'Uploading' : 'Add a detail layer'} disabled={busy} onclick={() => layerPicker?.click()}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
          <input bind:this={layerPicker} type="file" accept="image/*" aria-label="Add a detail layer" hidden disabled={busy} onchange={addLayer} />
        </div>
      </Fold>
      {/if}
      {/if}
  </FloatPanel>

  <input bind:this={picture} type="file" accept="image/*" aria-label="Replace the picture" hidden disabled={busy} onchange={putPicture} />

  {#if area && may.pins}
    <BaseDialog isOpen title={area.title} description="Name this area, say what is here and choose who sees it; each change is kept on the map as you make it." onClose={() => (areaId = null)}>
      {#snippet head()}
        <span class="dnd-maps-area-head">
          <h2 class="dnd-maps-area-name">{area.title}</h2>
          <Menu label="More for {area.title}" glyph="morevert" groups={[{ title: area.title, items: [{ value: 'remove', label: 'Remove the area' }] }]} onpick={() => deleteArea()} />
        </span>
      {/snippet}
      <div class="dnd-maps-area-form">
        <Field label="Title" id="area-title">
          <input id="area-title" value={area.title} onchange={(e) => putArea({ title: e.currentTarget.value })} />
        </Field>
        <Field label="Description" id="area-description">
          <textarea id="area-description" rows="2" value={area.fields.description ?? ''} onchange={(e) => putArea({ fields: { description: e.currentTarget.value } })}></textarea>
        </Field>
        <Field label="Kept behind" id="area-guard">
          <Dropdown id="area-guard" label="Kept behind" value={area.guard?.id ?? ''} options={guardOptions} onchange={(next) => putArea({ guard_id: next || null })} />
        </Field>
        <Field label="Opens map" id="area-link">
          <Dropdown id="area-link" label="Opens map" value={area.fields.link_map_id ?? ''} options={[{ value: '', label: 'None' }, ...maps.filter((entry) => entry.id !== selected?.id).map((entry) => ({ value: entry.id, label: entry.title }))]} onchange={(next) => putArea({ fields: { link_map_id: next || undefined } })} />
        </Field>
      </div>
      {#snippet actions()}
        <Button variant="primary" size="sm" onclick={() => (areaId = null)}>Done</Button>
      {/snippet}
    </BaseDialog>
  {/if}

  {#if adding}
    <BaseDialog bind:isOpen={adding} title="Add a map" description="Name the map and choose its image; it is uploaded and added to the campaign as soon as you pick the file." width="420px">
      <div class="dnd-maps-form">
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

  .dnd-maps-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-maps-acts,
  .dnd-maps-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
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

  .dnd-maps-zoom {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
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

  .dnd-maps-scale,
  .dnd-maps-area-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-maps-scale {
    gap: var(--space-1);
  }

  .dnd-maps-area-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 1;
    min-width: 0;
  }

  .dnd-maps-area-name {
    flex: 1;
    min-width: 0;
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    color: var(--ink);
  }
</style>
