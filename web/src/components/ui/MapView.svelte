<script lang="ts">
  import type { MarBlock } from '@nimling/marblocks/core'
  import { readerContext, type BlockReaderContext } from '@nimling/marblocks/svelte'
  import type { CampaignMap, MapMarker } from '$lib/api/types'
  import MapCanvas from '$components/campaign/MapCanvas.svelte'
  import Field from './Field.svelte'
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

  const reader: BlockReaderContext | undefined = readerContext()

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
    min_zoom: 1,
    max_zoom: 8,
    created_at: '',
    updated_at: ''
  })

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
        onSelect={follow}
        onOpen={follow}
        inline
      />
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
