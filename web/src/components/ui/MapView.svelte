<script lang="ts">
  import type { MarBlock } from '@nimling/marblocks/core'
  import { readerContext as editorReaderContext, type BlockReaderContext } from '@nimling/marblocks/svelte'
  import { readerContext as readOnlyReaderContext } from '@nimling/marblocks/svelte/reader'
  import type { CampaignMap, MapMarker, MapMarkerKind } from '$lib/api/types'
  import { getBlockHost } from '$lib/blocks'
  import MapCanvas from '$components/campaign/MapCanvas.svelte'
  import Field from './Field.svelte'
  import MapTools, { getPinEditing } from './MapTools.svelte'
  import { query } from '$lib/navigation'
  import StoredImage from './StoredImage.svelte'

  const {
    block,
    node,
    editable = false,
    updateAttributes
  }: {
    /** The map block as the reader draws it. */
    block?: MarBlock
    /** The map block as the editor hands it to a view. */
    node?: { id: string; options: Record<string, unknown> }
    /** Set while the document is written, so the address can be changed. */
    editable?: boolean
    /** Writes options back onto the block the editor holds. */
    updateAttributes?: (patch: Record<string, unknown>) => void
  } = $props()

  const reader: BlockReaderContext | undefined = editorReaderContext() ?? readOnlyReaderContext()

  const id = $derived(block?.id ?? node?.id ?? '')
  const options = $derived((block ?? node)?.options ?? {})
  const src = $derived(String(options.src ?? ''))
  const label = $derived(String(options.label ?? ''))
  const address = $derived(String(options.address ?? '').trim())
  const framed = $derived(/^https?:\/\//i.test(address))

  const chart = $derived<CampaignMap>({
    id,
    user_id: '',
    owner_id: '',
    title: label,
    image_url: src,
    layers: [],
    markers: Array.isArray(options.markers) ? (options.markers as MapMarker[]) : [],
    is_visible: true,
    kind: 'map',
    fields: {},
    unit: '',
    unit_per_px: 0,
    grid: 0,
    min_zoom: 1,
    max_zoom: 8,
    plan: null,
    created_at: '',
    updated_at: ''
  })

  const host = getBlockHost()
  const writable = $derived(Boolean(updateAttributes) || Boolean(reader && host?.writable))
  let placing = $state<MapMarkerKind | null>(null)
  let editing = $state<string | null>(null)
  const marker = $derived(chart.markers.find((one) => one.id === editing) ?? null)

  function putMarkers(markers: MapMarker[]) {
    if (updateAttributes) return updateAttributes({ markers })
    if (!reader || !host) return
    reader.update(id, { markers })
    host.write(JSON.stringify(reader.doc))
  }

  function place(x: number, y: number) {
    if (!placing) return
    const pin: MapMarker = { id: `${Date.now()}`, title: `New ${placing}`, kind: placing, x, y, is_visible: true, min_zoom: chart.min_zoom, max_zoom: chart.max_zoom }
    placing = null
    editing = pin.id
    putMarkers([...chart.markers, pin])
  }

  function follow(marker: MapMarker) {
    const name = marker.title.replace(/\s+/g, '')
    reader?.openMention({ id: name, type: '', href: name })
  }

  function commit(event: Event) {
    updateAttributes?.({ address: (event.currentTarget as HTMLInputElement).value.trim() })
  }
</script>

<div class="dnd-map-view" data-block-id={id} contenteditable="false">
  {#if src}
    <figure class="dnd-map-view-figure">
      <MapCanvas
        map={chart}
        lookup={(marker) => ({ name: marker.title, note: marker.kind, body: marker.description ?? '', href: reader ? marker.title : undefined })}
        canEdit={writable}
        {placing}
        onPlace={place}
        onEdit={writable ? (marker) => (editing = marker.id) : undefined}
        edits={writable && getPinEditing($query, id)}
        onOpen={follow}
        inline
      />
      {#if writable}
        <MapTools
          {id}
          pins
          {placing}
          {marker}
          onkind={(kind) => (placing = placing === kind ? null : kind)}
          onput={(updates) => marker && putMarkers(chart.markers.map((one) => (one.id === marker.id ? { ...one, ...updates } : one)))}
          onremove={() => {
            if (!marker) return
            putMarkers(chart.markers.filter((one) => one.id !== marker.id))
            editing = null
          }}
          onclose={() => (editing = null)}
        />
      {/if}
      {#if label}<figcaption>{label}</figcaption>{/if}
    </figure>
  {:else}
    {#if editable}
      <Field id="map-{id}" label="Address" help="A map address to frame, or a stored picture">
        <input id="map-{id}" type="text" value={address} placeholder="https://" onchange={commit} />
      </Field>
    {/if}
    {#if framed}
      <div class="dnd-map-view-frame">
        <iframe src={address} title="Map" loading="lazy" referrerpolicy="no-referrer"></iframe>
      </div>
    {:else if address}
      <figure class="dnd-map-view-figure">
        <StoredImage src={address} alt="Map" />
      </figure>
    {/if}
  {/if}
</div>

<style>
  .dnd-map-view {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-map-view-figure {
    position: relative;
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .dnd-map-view-figure :global(img) {
    display: block;
    width: 100%;
    border-radius: var(--radius-lg);
  }

  .dnd-map-view-figure figcaption {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-map-view-frame {
    overflow: hidden;
    border-radius: var(--radius-lg);
    background: var(--ground-deep);
  }

  .dnd-map-view-frame iframe {
    display: block;
    width: 100%;
    aspect-ratio: 16 / 9;
    border: none;
  }
</style>
