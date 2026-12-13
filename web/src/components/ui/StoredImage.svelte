<script lang="ts">
  import { getFileUrl, isDeadFile, isStoredFile } from '$lib/api'
  import { onDestroy } from 'svelte'

  const {
    src,
    alt,
    draggable,
    onload,
    onerror
  }: {
    /** A hosted address, a file: record or a local: reference. A blob: address is dead and draws the missing mark. */
    src: string
    /** Alternative text for the image. */
    alt: string
    /** Passed straight to the img element. */
    draggable?: boolean
    /** Runs once the picture has drawn. */
    onload?: () => void
    /** Runs when the picture cannot be drawn at its resolved address. */
    onerror?: () => void
  } = $props()

  const EMBLEMS = '/sources/art/'

  let resolved = $state('')
  let looked = $state(false)
  let objectUrl = ''

  function release() {
    if (objectUrl) URL.revokeObjectURL(objectUrl)
    objectUrl = ''
  }

  $effect(() => {
    const address = src
    let stale = false

    looked = false

    if (!isStoredFile(address)) {
      release()
      resolved = isDeadFile(address) ? '' : address
      return
    }

    getFileUrl(address)
      .catch(() => '')
      .then((url) => {
        if (stale) {
          if (url) URL.revokeObjectURL(url)
          return
        }
        release()
        objectUrl = url
        resolved = url
      })

    return () => {
      stale = true
    }
  })

  async function relook() {
    if (looked || !isStoredFile(src)) {
      resolved = ''
      return
    }

    looked = true
    release()
    resolved = await getFileUrl(src).catch(() => '')
  }

  onDestroy(release)
</script>

{#if resolved}
  <img class:dnd-stored-image-emblem={resolved.startsWith(EMBLEMS)} src={resolved} {alt} draggable={draggable} {onload} onerror={() => { void relook(); onerror?.() }} />
{:else}
  <span class="dnd-stored-image-missing" aria-label="{alt}, not on this device"></span>
{/if}

<style>
  .dnd-stored-image-missing {
    display: block;
    width: 100%;
    height: 100%;
    background: var(--ground-lift);
  }

  :global(:root) .dnd-stored-image-emblem {
    filter: url(#dnd-fx-emblem);
  }
</style>
