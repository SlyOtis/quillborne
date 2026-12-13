<script lang="ts">
  import { navigate } from 'sly-svelte-location-router'
  import { getCatalogFacts, type CatalogEntry, type CatalogKind } from '$lib/catalog'
  import { SOURCE_ACCEPT } from '$lib/sources'
  import StoredImage from '$components/ui/StoredImage.svelte'

  const {
    kind,
    entries,
    selected,
    reading,
    onpick,
    onupload
  }: {
    /** Which catalogue the rows belong to. */
    kind: CatalogKind
    /** The rows to draw, in the order they are shown. */
    entries: CatalogEntry[]
    /** The name of the row drawn as chosen. */
    selected: string
    /** The file being read, shown on the upload row while it works. */
    reading?: string | null
    /** Runs when a row is chosen. */
    onpick: (entry: CatalogEntry) => void
    /** Runs when source material is dropped on the upload row. */
    onupload: (files: File[]) => void
  } = $props()

  const one = $derived(kind === 'classes' ? 'class' : 'race')

  let dragging = $state(false)
  let waiting = $state<File[]>([])

  function drop(event: DragEvent) {
    event.preventDefault()
    dragging = false
    const files = event.dataTransfer?.files
    if (files?.length) waiting = [...waiting, ...Array.from(files)]
  }

  function pick(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const files = Array.from(input.files ?? [])
    input.value = ''
    if (files.length) waiting = [...waiting, ...files]
  }

  function drops(index: number) {
    waiting = waiting.filter((_, seat) => seat !== index)
  }

  function postImport() {
    const files = waiting
    waiting = []
    onupload(files)
  }

  function open(entry: CatalogEntry, event: MouseEvent) {
    event.preventDefault()
    navigate(`/main/sources/${kind}/${entry.id}`)
  }
</script>

<ul class="dnd-catalog">
  {#each entries as entry (entry.id)}
    <li class="dnd-catalog-seat" class:dnd-catalog-seat-taken={selected === entry.name}>
      <button
        type="button"
        class="dnd-catalog-row"
        aria-pressed={selected === entry.name}
        onclick={() => onpick(entry)}
      >
        <span class="dnd-catalog-body">
        <span class="dnd-catalog-head">
          <span class="dnd-catalog-face dnd-arch">
            {#if entry.image}
              <StoredImage src={String(entry.image)} alt="" />
            {:else}
              <span class="dnd-catalog-initial">{entry.name.charAt(0).toUpperCase()}</span>
            {/if}
          </span>
          <span class="dnd-catalog-name">{entry.name}</span>
        </span>
          <span class="dnd-catalog-facts">
            {#each getCatalogFacts(kind, entry) as fact (fact.key)}
              <span class="dnd-catalog-fact">
                <span class="dnd-catalog-fact-key">{fact.key}</span>
                <span>{fact.value}</span>
              </span>
            {/each}
          </span>

        <span class="dnd-catalog-note">{entry.description}</span>
        </span>
      </button>

      <a class="dnd-catalog-more" href="/main/sources/{kind}/{entry.id}" onclick={(event) => open(entry, event)}>
        Read more
      </a>
    </li>
  {/each}

  <li
    class="dnd-catalog-seat dnd-catalog-own"
    class:dnd-catalog-own-live={dragging}
    role="region"
    aria-label="Define your own {one}"
    ondragover={(event) => {
      event.preventDefault()
      dragging = true
    }}
    ondragleave={() => (dragging = false)}
    ondrop={drop}
  >
    <div class="dnd-catalog-row dnd-catalog-still">
      <span class="dnd-catalog-body">
      <span class="dnd-catalog-head">
        <span class="dnd-catalog-name">Define your own</span>
      </span>

      <span class="dnd-catalog-note">
        Drop a {one} you wrote, a homebrew PDF, or a screenshot of one. It is read once, kept for the whole table,
        and sits in this list like any other.
      </span>

      {#if waiting.length > 0}
        <ul class="dnd-catalog-waiting">
          {#each waiting as file, index (file.name + index)}
            <li class="dnd-catalog-waits">
              <span class="dnd-catalog-waits-name">{file.name}</span>
              <button type="button" class="dnd-catalog-waits-drop" onclick={() => drops(index)}>Remove</button>
            </li>
          {/each}
        </ul>
      {/if}

      {#if reading}
        <span class="dnd-catalog-reading"><span class="dnd-spinner dnd-catalog-mark"></span>{reading}…</span>
      {/if}

      {#if waiting.length > 0}
        <button type="button" class="dnd-catalog-import" disabled={Boolean(reading)} onclick={postImport}>
          Import {waiting.length} file{waiting.length === 1 ? '' : 's'}
        </button>
      {/if}

      </span>

      <input
        class="dnd-catalog-input"
        type="file"
        multiple
        accept={SOURCE_ACCEPT}
        aria-label="{one} source material"
        disabled={Boolean(reading)}
        onchange={pick}
      />
    </div>
  </li>
</ul>

<style>
  .dnd-catalog {
    --catalog-seat: 17rem;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--catalog-seat), 100%), 1fr));
    gap: var(--space-4);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .dnd-catalog-seat {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
    padding: var(--space-4) var(--space-4) var(--space-3);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    transition: background var(--speed) var(--ease), box-shadow var(--speed) var(--ease);
  }

  .dnd-catalog-seat:hover {
    background: linear-gradient(color-mix(in srgb, var(--ink) 6%, transparent), color-mix(in srgb, var(--ink) 6%, transparent)), var(--ground-raised);
  }

  .dnd-catalog-seat:has(.dnd-catalog-row:focus-visible) {
    box-shadow: var(--focus-ring);
  }

  .dnd-catalog-seat-taken,
  .dnd-catalog-seat-taken:hover {
    background: linear-gradient(var(--metal-wash), var(--metal-wash)), var(--ground-raised);
    box-shadow: inset 0 0 0 var(--border-width) var(--metal);
  }

  .dnd-catalog-row {
    display: flex;
    flex: 1;
    min-width: 0;
    padding: 0;
    border: none;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
    text-align: start;
  }

  .dnd-catalog-row:focus-visible {
    outline: none;
    box-shadow: none;
  }

  .dnd-catalog-row:active {
    transform: scale(0.98);
  }

  .dnd-catalog-still {
    cursor: default;
  }

  .dnd-catalog-still:active {
    transform: none;
  }

  .dnd-catalog-body {
    display: flex;
    flex: 1;
    min-width: 0;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-3);
  }

  .dnd-catalog-head {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    min-width: 0;
  }

  .dnd-catalog-name {
    flex: 1;
    min-width: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.2;
    color: var(--ink);
  }

  .dnd-catalog-seat-taken .dnd-catalog-name {
    color: var(--metal-bright);
  }

  .dnd-catalog-facts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-2);
  }

  .dnd-catalog-fact {
    display: inline-flex;
    gap: var(--space-1);
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-size: var(--text-xs);
    font-variant-numeric: lining-nums tabular-nums;
    color: var(--ink);
  }

  .dnd-catalog-fact-key {
    color: var(--ink-faint);
  }

  .dnd-catalog-note {
    display: -webkit-box;
    -webkit-line-clamp: 4;
    line-clamp: 4;
    -webkit-box-orient: vertical;
    overflow: hidden;
    font-size: var(--text-sm);
    line-height: 1.55;
    color: var(--ink-dim);
  }

  .dnd-catalog-face {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 2.75rem;
    height: 3.5rem;
    overflow: hidden;
    background: var(--ground-lift);
  }

  .dnd-catalog-face :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-catalog-initial {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    color: var(--metal);
  }

  .dnd-catalog-more {
    align-self: flex-start;
    display: inline-flex;
    align-items: center;
    min-height: 2.25rem;
    margin-inline-start: calc(var(--space-3) * -1);
    padding: 0 var(--space-3);
    border-radius: var(--radius-pill);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
    white-space: nowrap;
    transition: background var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-catalog-more:hover {
    background: var(--ground-veil);
    color: var(--metal-bright);
  }

  .dnd-catalog-more:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-catalog-waiting {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .dnd-catalog-waits {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .dnd-catalog-waits-name {
    flex: 1;
    min-width: 0;
    font-size: var(--text-xs);
    color: var(--ink-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-catalog-waits-drop {
    border: none;
    background: none;
    font: inherit;
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink-faint);
    cursor: pointer;
  }

  .dnd-catalog-waits-drop:hover {
    color: var(--state-bad);
  }

  .dnd-catalog-import {
    position: relative;
    z-index: 1;
    min-height: 2.25rem;
    padding: 0 var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--metal);
    font: inherit;
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-on);
    cursor: pointer;
    transition: background var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-catalog-import:hover:not(:disabled) {
    background: var(--metal-bright);
  }

  .dnd-catalog-import:active:not(:disabled) {
    transform: scale(0.98);
  }

  .dnd-catalog-import:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .dnd-catalog-own {
    background: transparent;
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--ink) 18%, transparent);
  }

  .dnd-catalog-own:hover {
    background: var(--ground-veil);
  }

  .dnd-catalog-own-live,
  .dnd-catalog-own:focus-within {
    background: var(--metal-wash);
    box-shadow: inset 0 0 0 var(--border-hair) var(--metal);
  }

  .dnd-catalog-input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: pointer;
  }

  .dnd-catalog-reading {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-catalog-mark {
    width: 1rem;
    height: 1rem;
    flex: none;
  }
</style>
