<script lang="ts">
  import { getCampaignsQuery } from '$lib/api'
  import { untrack } from 'svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import { postSong } from '$lib/music'

  const campaignList = getCampaignsQuery()

  type Lot = {
    file: File
    state: 'held' | 'busy' | 'done' | 'bad'
    note: string | null
  }

  let {
    isOpen = $bindable(false),
    campaignId,
    files = []
  }: {
    /** Whether the dialog is showing. */
    isOpen: boolean
    /** The campaign the songs land in; empty for the reader's own songs. */
    campaignId: string
    /** Files handed in before the dialog opened, from a drop on a group of the playlist. */
    files?: File[]
  } = $props()

  let lots = $state<Lot[]>(untrack(() => files.map((file) => ({ file, state: 'held', note: null }))))
  let busy = $state(false)
  let dragging = $state(false)
  let picker = $state<HTMLInputElement>()

  const left = $derived(lots.filter((lot) => lot.state !== 'done').length)
  const description = $derived(
    campaignId ? `Drop or choose audio files; Import adds each one to the campaign's playlist.` : 'Drop or choose audio files; Import adds each one to your own playlist.'
  )
  const title = $derived(
    campaignId ? `Import songs to ${campaignList.data.value.find((one) => one.id === campaignId)?.name ?? 'the campaign'}` : 'Import your own songs'
  )

  function add(more: FileList | null) {
    if (!more) return
    for (const file of Array.from(more)) {
      if (lots.some((lot) => lot.file.name === file.name && lot.file.size === file.size)) continue
      lots.push({ file, state: 'held', note: null })
    }
  }

  function pickFiles(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    add(input.files)
    input.value = ''
  }

  function drop(event: DragEvent) {
    event.preventDefault()
    dragging = false
    add(event.dataTransfer?.files ?? null)
  }

  function getSize(bytes: number) {
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  }

  async function send() {
    busy = true
    for (const lot of lots) {
      if (lot.state === 'done') continue
      lot.state = 'busy'
      lot.note = null
      try {
        await postSong(campaignId, lot.file)
        lot.state = 'done'
      } catch (reason) {
        lot.state = 'bad'
        lot.note = reason instanceof Error ? reason.message : String(reason)
      }
    }
    busy = false
    if (lots.every((lot) => lot.state === 'done')) isOpen = false
  }
</script>

<BaseDialog bind:isOpen {title} {description} width="560px" closeOnBackdropClick={!busy} closeOnEscape={!busy}>
  <div class="dnd-songimport">
    <div
      class="dnd-songimport-drop"
      class:dnd-songimport-drop-live={dragging}
      role="region"
      aria-label="Song drop zone"
      ondragover={(event) => {
        event.preventDefault()
        dragging = true
      }}
      ondragleave={() => (dragging = false)}
      ondrop={drop}
    >
      <h3 class="dnd-songimport-drop-title">Drop audio files here</h3>
      <IconBtn title="Choose files" disabled={busy} onclick={() => picker?.click()}><Glyph name={ACTION_GLYPHS.upload} /></IconBtn>
      <input
        bind:this={picker}
        class="dnd-songimport-pick"
        type="file"
        accept="audio/*"
        multiple
        aria-label="Choose songs"
        onchange={pickFiles}
      />
    </div>

    {#if lots.length === 0}
      <p class="dnd-songimport-empty">Nothing is picked yet.</p>
    {:else}
      <ol class="dnd-songimport-rows">
        {#each lots as lot, index (lot.file.name + lot.file.size)}
          <li class="dnd-songimport-row" class:dnd-songimport-row-bad={lot.state === 'bad'}>
            <span class="dnd-songimport-mark">
              {#if lot.state === 'busy'}
                <span class="dnd-spinner"></span>
              {:else if lot.state === 'done'}
                <Glyph name="save" />
              {:else if lot.state === 'bad'}
                <Glyph name="close" />
              {:else}
                <Glyph name="music" />
              {/if}
            </span>
            <span class="dnd-songimport-name">
              {lot.file.name}
              {#if lot.note}
                <span class="dnd-songimport-note">{lot.note}</span>
              {/if}
            </span>
            <span class="dnd-songimport-size">{getSize(lot.file.size)}</span>
            <span class="dnd-songimport-acts">
              {#if !busy && lot.state !== 'done'}
                <Menu label="Actions for {lot.file.name}" glyph="morevert" groups={[{ title: lot.file.name, items: [{ value: 'remove', label: 'Remove from the list' }] }]} onpick={() => lots.splice(index, 1)} />
              {/if}
            </span>
          </li>
        {/each}
      </ol>
    {/if}
  </div>
  {#snippet actions()}
    <Button variant="primary" loading={busy} disabled={left === 0} onclick={send}>
      Import {left} {left === 1 ? 'song' : 'songs'}
    </Button>
  {/snippet}
</BaseDialog>

<style>
  .dnd-songimport {
    display: grid;
    gap: var(--space-4);
  }

  .dnd-songimport-drop {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-6) var(--space-5);
    background: color-mix(in srgb, var(--stone) 35%, transparent);
    border: var(--border-hair) dashed var(--stone-light);
    border-radius: var(--radius-lg);
    transition: border-color var(--speed) var(--ease), background-color var(--speed) var(--ease);
  }

  .dnd-songimport-drop-live,
  .dnd-songimport-drop:focus-within {
    border-color: var(--metal);
    background: var(--metal-wash);
  }

  .dnd-songimport-drop-title {
    margin: 0;
    text-align: center;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .dnd-songimport-pick {
    display: none;
  }

  .dnd-songimport-empty {
    margin: 0;
    color: var(--ink-faint);
    font-size: var(--text-sm);
  }

  .dnd-songimport-rows {
    display: flex;
    flex-direction: column;
    max-height: 40vh;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }

  .dnd-songimport-row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-7);
    padding: 0 var(--space-2);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-songimport-row-bad {
    background: color-mix(in srgb, var(--state-bad) 12%, transparent);
  }

  .dnd-songimport-row-bad .dnd-songimport-mark {
    color: var(--state-bad);
  }

  .dnd-songimport-mark {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--space-6);
    height: var(--space-6);
    color: var(--metal);
  }

  .dnd-songimport-name {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-songimport-note {
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-songimport-size {
    flex: none;
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-songimport-acts {
    display: flex;
    flex: none;
    height: var(--space-6);
  }
</style>
