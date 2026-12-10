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
    background:
      radial-gradient(ellipse at 50% 40%, transparent 30%, color-mix(in srgb, var(--shadow-ink) 60%, transparent) 100%),
      linear-gradient(180deg, color-mix(in srgb, var(--stone-light) 12%, transparent), color-mix(in srgb, var(--shadow-ink) 55%, transparent)),
      var(--texture-noise),
      var(--stone-dark);
    box-shadow: inset 0 0 0 1px var(--keyline);
  }

  :global(:root[data-design='plain']) .dnd-stored-image-emblem {
    clip-path: inset(13%);
    transform: scale(1.35);
    filter: url(#dnd-fx-emblem);
  }

  :global(:root[data-design='plain']) .dnd-stored-image-missing {
    background: var(--ground-veil);
    box-shadow: none;
  }
</style>
