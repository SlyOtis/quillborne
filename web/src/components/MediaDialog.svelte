<script lang="ts">
  import { getSize } from '$lib/api'
  import type { MarMediaAsset, MarMediaKind } from '@nimling/marblocks/core'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import PillTabs, { type PillTab } from '$components/ui/PillTabs.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import Glyph, { getMimeGlyph } from '$components/ui/Glyph.svelte'

  const {
    kind,
    current = '',
    getAssets,
    uploadFile,
    onclose
  }: {
    /** Which kind of media is asked for, which narrows both tabs to it. */
    kind: MarMediaKind
    /** The address the block holds now, picked once the pick tab lists it. */
    current?: string
    /** Lists what the pick tab offers for the words searched, each folder before what it holds. */
    getAssets: (query: string, kind: MarMediaKind) => Promise<MarMediaAsset[]>
    /** Stores the file the upload tab holds and hands back the asset it became. */
    uploadFile: (file: File, kind: MarMediaKind) => Promise<MarMediaAsset>
    /** Runs with what was chosen, or with null when the dialog closes without it. */
    onclose: (asset: MarMediaAsset | null) => void
  } = $props()

  type Tab = 'pick' | 'upload'
  type Shelf = { folder: MarMediaAsset | null; assets: MarMediaAsset[] }

  const FOLDER = 'inode/directory'

  const NAMES: Record<MarMediaKind, { one: string; many: string }> = {
    image: { one: 'an image', many: 'images' },
    video: { one: 'a video', many: 'videos' },
    audio: { one: 'a sound', many: 'sounds' },
    pdf: { one: 'a PDF', many: 'PDFs' },
    file: { one: 'a file', many: 'files' }
  }

  const ACCEPTS: Record<MarMediaKind, string> = {
    image: 'image/*',
    video: 'video/*',
    audio: 'audio/*',
    pdf: 'application/pdf',
    file: '*/*'
  }

  const TABS: PillTab[] = [
    { value: 'pick', label: 'Pick', glyph: 'images' },
    { value: 'upload', label: 'Upload', glyph: 'upload' }
  ]

  let tab = $state<Tab>('pick')
  let query = $state('')
  let found = $state<MarMediaAsset[]>([])
  let loading = $state(true)
  let picked = $state<MarMediaAsset | null>(null)
  let held = $state<File | null>(null)
  let uploading = $state(false)
  let dragging = $state(false)
  let error = $state<string | null>(null)
  let input = $state<HTMLInputElement>()
  let camera = $state<HTMLInputElement>()
  let timer: ReturnType<typeof setTimeout> | undefined
  let asked = 0

  const names = $derived(NAMES[kind])

  const shelves = $derived(
    found.reduce<Shelf[]>((all, asset) => {
      if (asset.mimeType === FOLDER) all.push({ folder: asset, assets: [] })
      else if (all.length === 0) all.push({ folder: null, assets: [asset] })
      else all[all.length - 1].assets.push(asset)
      return all
    }, [])
  )

  $effect(() => {
    const words = query
    const wait = timer === undefined ? 0 : 300
    timer = setTimeout(() => void seek(words), wait)
    return () => clearTimeout(timer)
  })

  async function seek(words: string) {
    const turn = ++asked
    loading = true
    error = null
    try {
      const listed = await getAssets(words, kind)
      if (turn !== asked) return
      found = listed
      picked ??= listed.find((asset) => asset.mimeType !== FOLDER && asset.url === current) ?? null
    } catch (reason) {
      if (turn !== asked) return
      found = []
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      if (turn === asked) loading = false
    }
  }

  function isFitting(file: File): boolean {
    if (kind === 'file') return true
    if (kind === 'pdf') return file.type === 'application/pdf'
    return file.type.startsWith(`${kind}/`)
  }

  function hold(file: File | undefined) {
    if (!file) return
    if (!isFitting(file)) {
      error = `${file.name} is not ${names.one}.`
      return
    }
    error = null
    held = file
    tab = 'upload'
    void send(file)
  }

  function paste(event: ClipboardEvent) {
    const file = event.clipboardData?.files?.[0]
    if (!file || uploading) return
    event.preventDefault()
    hold(file)
  }

  function choose(event: Event) {
    const target = event.currentTarget as HTMLInputElement
    hold(target.files?.[0])
    target.value = ''
  }

  function drop(event: DragEvent) {
    event.preventDefault()
    dragging = false
    hold(event.dataTransfer?.files?.[0])
  }

  async function send(file: File) {
    uploading = true
    error = null
    try {
      onclose(await uploadFile(file, kind))
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
      held = null
    } finally {
      uploading = false
    }
  }
</script>

<svelte:window onpaste={paste} />

<BaseDialog
  isOpen={true}
  onClose={() => onclose(null)}
  title="Pick or upload {names.one}"
  width="clamp(20rem, 64vw, 52rem)"
  closeOnBackdropClick={!uploading}
  closeOnEscape={!uploading}
>
  <div class="dnd-media">
    <PillTabs value={tab} options={TABS} name="dnd-media" onchange={(next) => (tab = uploading ? tab : (next as Tab))} />

    {#if tab === 'pick'}
      <div class="dnd-media-panel" role="tabpanel" id="dnd-media-panel-pick" aria-labelledby="dnd-media-tab-pick">
        <SearchInput bind:value={query} placeholder="A name, or #tag" label="Search {names.many}" />

        <div class="dnd-media-shelves dnd-scroll">
          {#if loading && found.length === 0}
            <div class="dnd-loading"><span class="dnd-spinner"></span></div>
          {:else}
            {#if shelves.length === 0}
              <p class="dnd-media-none">{query.trim() ? `No ${names.many} match ${query.trim()}.` : `No ${names.many} to pick yet.`}</p>
            {/if}
            {#each shelves as shelf, index (shelf.folder?.id ?? `loose-${index}`)}
              <section class="dnd-media-shelf">
                {#if shelf.folder}
                  <h3 class="dnd-media-shelf-name">{shelf.folder.name} <span>{shelf.assets.length}</span></h3>
                {/if}
                <div class="dnd-media-grid">
                  {#each shelf.assets as asset (asset.id)}
                    <button
                      type="button"
                      class="dnd-media-tile"
                      class:dnd-media-tile-on={picked?.id === asset.id}
                      aria-pressed={picked?.id === asset.id}
                      title={asset.name}
                      onclick={() => (picked = asset)}
                      ondblclick={() => onclose(asset)}
                    >
                      {#if asset.mimeType.startsWith('image/')}
                        <img class="dnd-media-tile-image" src={asset.url} alt="" loading="lazy" />
                      {:else}
                        <span class="dnd-media-tile-mark"><Glyph name={getMimeGlyph(asset.mimeType)} /></span>
                      {/if}
                      <span class="dnd-media-tile-name">{asset.name}</span>
                      {#if picked?.id === asset.id}
                        <span class="dnd-media-tile-check" aria-hidden="true"><Glyph name="check" /></span>
                      {/if}
                    </button>
                  {/each}
                  {#if index === shelves.length - 1}
                    {@render add()}
                  {/if}
                </div>
              </section>
            {/each}
            {#if shelves.length === 0}
              <div class="dnd-media-grid">{@render add()}</div>
            {/if}
          {/if}
        </div>
      </div>
    {:else}
      <div class="dnd-media-panel" role="tabpanel" id="dnd-media-panel-upload" aria-labelledby="dnd-media-tab-upload">
        {#if uploading && held}
          <div class="dnd-media-held" role="status">
            <span class="dnd-media-held-name">{held.name}</span>
            <span class="dnd-media-held-note">{getSize(held.size)}, uploading</span>
            <span class="dnd-media-progress" aria-hidden="true"></span>
          </div>
        {:else}
          <button
            type="button"
            class="dnd-media-drop"
            class:dnd-media-drop-live={dragging}
            aria-label="Drop {names.one} here, paste it or click to browse"
            onclick={() => input?.click()}
            ondragover={(event) => {
              event.preventDefault()
              dragging = true
            }}
            ondragleave={() => (dragging = false)}
            ondrop={drop}
          >
            <span class="dnd-media-drop-mark" aria-hidden="true"><Glyph name="cloudupload" /></span>
            <span class="dnd-media-held-note">Drop {names.one} here, paste it or click to browse</span>
          </button>
          {#if kind === 'image'}
            <span class="dnd-media-sources">
              <IconBtn title="Take a photo" onclick={() => camera?.click()}>
                <Glyph name="camera" />
              </IconBtn>
            </span>
          {/if}
        {/if}
      </div>
    {/if}

    <input bind:this={input} class="dnd-media-pick" type="file" accept={ACCEPTS[kind]} aria-label="Choose {names.one}" onchange={choose} />
    {#if kind === 'image'}
      <input bind:this={camera} class="dnd-media-pick" type="file" accept="image/*" capture="environment" aria-label="Take a photo" onchange={choose} />
    {/if}

    {#if error}
      <p class="dnd-media-alarm" role="alert">{error}</p>
    {/if}

    <footer class="dnd-media-foot">
      <span class="dnd-media-foot-note">
        {#if tab === 'pick'}{picked ? picked.name : `Pick ${names.one}, or upload one`}{:else}{uploading ? 'Uploading' : `It is stored as soon as it lands`}{/if}
      </span>
      <Button variant="ghost" size="sm" disabled={uploading} onclick={() => onclose(null)}>Cancel</Button>
      {#if tab === 'pick'}
        <Button variant="primary" size="sm" disabled={!picked} onclick={() => onclose(picked)}>Use it</Button>
      {/if}
    </footer>
  </div>
</BaseDialog>

{#snippet add()}
  <button type="button" class="dnd-media-tile dnd-media-add" onclick={() => input?.click()}>
    <span class="dnd-media-add-mark"><Glyph name="plus" /></span>
    <span>Upload</span>
  </button>
{/snippet}

<style>
  .dnd-media {
    display: grid;
    gap: var(--space-3);
    padding: 0 var(--space-5) var(--space-4);
  }

  .dnd-media-panel {
    display: grid;
    gap: var(--space-3);
    min-width: 0;
  }

  .dnd-media-shelves {
    display: grid;
    align-content: start;
    gap: var(--space-4);
    max-height: min(28rem, 52vh);
    min-height: calc(var(--space-8) * 2);
    padding-inline-end: var(--space-1);
  }

  .dnd-media-shelf {
    display: grid;
    gap: var(--space-2);
  }

  .dnd-media-shelf-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xs);
    font-weight: 500;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-media-shelf-name span {
    color: var(--ink-faint);
    opacity: 0.7;
  }

  .dnd-media-none {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .dnd-media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 6.5rem), 1fr));
    gap: var(--space-2);
  }

  .dnd-media-tile {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    aspect-ratio: 1;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    border: none;
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    color: var(--ink-dim);
    font: inherit;
    cursor: pointer;
    transition: box-shadow var(--speed) var(--ease), background-color var(--speed) var(--ease);
  }

  .dnd-media-tile-image {
    position: absolute;
    inset: 0;
    inline-size: 100%;
    block-size: 100%;
    object-fit: cover;
  }

  .dnd-media-tile-mark {
    font-size: var(--text-xl);
    display: flex;
    color: var(--metal);
  }

  .dnd-media-tile-name {
    position: absolute;
    inset: auto 0 0;
    padding: var(--space-1) var(--space-2);
    overflow: hidden;
    background: color-mix(in srgb, var(--ground) 82%, transparent);
    font-size: var(--text-xs);
    text-align: start;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink);
    transform: translateY(101%);
    transition: transform var(--speed) var(--ease);
  }

  .dnd-media-tile:hover .dnd-media-tile-name,
  .dnd-media-tile:focus-visible .dnd-media-tile-name,
  .dnd-media-tile-on .dnd-media-tile-name {
    transform: none;
  }

  .dnd-media-tile-check {
    position: absolute;
    inset: var(--space-1) var(--space-1) auto auto;
    display: flex;
    padding: var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--metal);
    color: var(--ink-on);
  }

  .dnd-media-tile-on {
    box-shadow: 0 0 0 var(--border-width) var(--metal);
  }

  .dnd-media-tile:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-media-add-mark {
    display: flex;
    font-size: var(--text-xl);
  }

  .dnd-media-add {
    flex-direction: column;
    gap: var(--space-1);
    background: var(--metal-wash);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-media-add :global(svg) {
    color: var(--metal);
  }

  .dnd-media-add:hover {
    color: var(--ink);
    background: color-mix(in srgb, var(--metal) 20%, transparent);
  }

  .dnd-media-drop {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-block-size: calc(var(--space-8) * 2);
    padding: var(--space-4);
    border: calc(var(--border-hair) * 2) dashed color-mix(in srgb, var(--ink) 20%, transparent);
    border-radius: var(--radius-md);
    background: none;
    color: var(--ink-dim);
    font: inherit;
    cursor: pointer;
    transition: border-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-media-drop-live,
  .dnd-media-drop:hover,
  .dnd-media-drop:focus-visible {
    outline: none;
    border-color: var(--metal);
    color: var(--metal);
  }

  .dnd-media-progress {
    display: block;
    inline-size: 100%;
    block-size: var(--space-1);
    margin-block-start: var(--space-2);
    border-radius: var(--radius-pill);
    background: linear-gradient(90deg, transparent, var(--metal), transparent) 0 0 / 40% 100% no-repeat, var(--ground-veil);
    animation: dnd-media-run 1.2s var(--ease) infinite;
  }

  @keyframes dnd-media-run {
    from {
      background-position: -40% 0, 0 0;
    }

    to {
      background-position: 140% 0, 0 0;
    }
  }

  .dnd-media-drop-mark {
    font-size: var(--text-xl);
    display: flex;
    color: var(--metal);
  }

  .dnd-media-held {
    display: grid;
    justify-items: center;
    padding: var(--space-5) var(--space-4);
    gap: var(--space-0);
    min-width: 0;
    max-width: 100%;
    text-align: center;
  }

  .dnd-media-held-name {
    max-width: 100%;
    overflow: hidden;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink);
  }

  .dnd-media-held-note {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-media-sources {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-media-pick {
    display: none;
  }

  .dnd-media-alarm {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-media-foot {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-media-foot-note {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: var(--text-xs);
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ink-faint);
  }
  @media (prefers-reduced-motion: reduce) {
    .dnd-media-progress {
      animation: none;
    }
  }
</style>
