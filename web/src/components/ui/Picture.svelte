<script lang="ts">
  import { getAssets, postFile } from '$lib/api'
  import GalleryDialog from '$components/GalleryDialog.svelte'
  import MediaDialog from '$components/MediaDialog.svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import StoredImage from './StoredImage.svelte'

  const {
    src = '',
    images = [],
    glyph,
    alt,
    onput
  }: {
    /** The picture drawn in the tile, empty when the thing has none. */
    src?: string
    /** Every picture the viewer steps through, the tile's own first when the list is empty. */
    images?: string[]
    /** Drawn in the tile when there is no picture, the glyph of the thing's kind. */
    glyph: GlyphName
    /** What the picture shows, its name. */
    alt: string
    /** Puts the picture chosen in the media dialog in place of this one; without it no replace button is drawn. */
    onput?: (address: string) => void
  } = $props()

  let viewing = $state(false)
  let at = $state(0)
  let choosing = $state(false)
  const shown = $derived(images.length ? images : src ? [src] : [])

  function view() {
    if (!src) {
      if (onput) choosing = true
      return
    }
    at = Math.max(0, shown.indexOf(src))
    viewing = true
  }
</script>

<span class="dnd-picture dnd-frame dnd-frame-sm">
  <button type="button" class="dnd-picture-face" title={src ? `Show the picture of ${alt}` : onput ? `Choose a picture of ${alt}` : alt} onclick={view}>
    {#if src}
      <StoredImage {src} {alt} />
    {:else}
      <Glyph name={glyph} />
    {/if}
  </button>
  {#if onput}
    <span class="dnd-picture-acts">
      <IconBtn title="Replace the picture of {alt}" onclick={() => (choosing = true)}><Glyph name="upload" /></IconBtn>
    </span>
  {/if}
</span>

{#if viewing}
  <GalleryDialog bind:isOpen={viewing} bind:at images={shown} main={src} {alt} />
{/if}

{#if choosing}
  <MediaDialog
    kind="image"
    current={src || undefined}
    getAssets={(query, wanted) => getAssets(query, wanted, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={(asset) => {
      choosing = false
      if (asset) onput?.(asset.url)
    }}
  />
{/if}

<style>
  .dnd-picture {
    position: relative;
    display: grid;
    flex: none;
    inline-size: clamp(2.75rem, 9cqi, 4rem);
    aspect-ratio: 1;
    border-radius: var(--radius-md);
    background: var(--ground-lift);
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--metal) 28%, transparent);
  }

  .dnd-picture-face {
    display: grid;
    place-items: center;
    overflow: hidden;
    padding: 0;
    border: none;
    border-radius: inherit;
    background: none;
    font-size: var(--text-xl);
    color: var(--ink-dim);
    cursor: zoom-in;
  }

  .dnd-picture-face:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-picture-face :global(img) {
    display: block;
    inline-size: 100%;
    block-size: 100%;
    object-fit: cover;
  }

  .dnd-picture-acts {
    position: absolute;
    inset-block-start: 0;
    inset-inline-end: 0;
    display: flex;
    block-size: 45%;
    opacity: 0;
    transition: opacity var(--speed) var(--ease);
  }

  .dnd-picture:hover .dnd-picture-acts,
  .dnd-picture:focus-within .dnd-picture-acts {
    opacity: 1;
  }

  @media (hover: none) {
    .dnd-picture-acts {
      opacity: 1;
    }
  }
</style>
