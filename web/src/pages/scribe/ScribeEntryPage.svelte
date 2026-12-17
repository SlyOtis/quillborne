<script lang="ts">
  import { onMount } from 'svelte'
  import { getAssets, getAssetTab, getResources, postFile } from '$lib/api'
  import type { AccessClaim } from '$lib/api/generated_auth'
  import { holds } from '$lib/access'
  import type { MarMediaAsset, MarMediaKind } from '@nimling/marblocks/core'
  import { MarBlockEditor, MarBlockReader } from '@nimling/marblocks/svelte'
  import { createPoll, getGuardedBlock, setBlockHost, slashCommands } from '$lib/blocks'
  import { putOne, type Resource } from '$lib/resources'
  import { postNotice } from '$lib/stores/ui.store'
  import MediaDialog from '$components/MediaDialog.svelte'
  import { getScribe } from '../ScribePage.svelte'

  const SAVE_DELAY = 600

  const scribe = getScribe()

  let media = $state<{ kind: MarMediaKind; current?: string; resolve: (asset: MarMediaAsset | null) => void } | null>(null)
  let timer: ReturnType<typeof setTimeout> | undefined
  let pending: Resource | null = null

  function write(content: string) {
    const open = scribe.open
    if (!open || open.content === content) return
    const held = { ...open, content }
    scribe.putPage(held)
    pending = held
    clearTimeout(timer)
    timer = setTimeout(() => void save(held), SAVE_DELAY)
  }

  async function save(held: Resource) {
    if (pending === held) pending = null
    const owner = scribe.owner
    if (!owner) return
    scribe.table.saving = true
    try {
      await putOne(owner, 'entries', held.id, { ...held })
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : String(reason))
    } finally {
      scribe.table.saving = false
    }
  }

  let writable = $state(false)
  const openId = $derived(scribe.open?.id ?? '')

  $effect(() => {
    const id = openId
    const owner = scribe.owner
    writable = false
    if (!id || !owner) return
    getResources<{ id: string; access?: AccessClaim }>(owner, 'entries', true).then(
      (rows) => (writable = holds(rows.find((row) => row.id === id)?.access, 'write')),
      (reason) => postNotice(reason instanceof Error ? reason.message : String(reason))
    )
  })

  setBlockHost({
    get writable() {
      return writable
    },
    write
  })

  function getMedia(kind: MarMediaKind, current?: string): Promise<MarMediaAsset | null> {
    return new Promise((resolve) => (media = { kind, current, resolve }))
  }

  function postMedia(file: File): Promise<MarMediaAsset> {
    return postFile(file, { kind: 'user' })
  }

  onMount(() => () => {
    clearTimeout(timer)
    if (pending) void save(pending)
  })
</script>

<section class="scribe-page" aria-label="Page">
  {#if scribe.table.loading}
    <div class="dnd-loading"><span class="dnd-spinner"></span></div>
  {:else if scribe.open}
    {#key scribe.open.id}
      {#if scribe.mode === 'edit'}
        <MarBlockEditor
          value={scribe.open.content}
          placeholder="Write, or press slash for a block"
          {slashCommands}
          {createPoll}
          readonlyDisplay="block"
          onchange={write}
          searchMentions={scribe.seek}
          onopenmention={scribe.follow}
          requestMedia={getMedia}
          uploadFile={postMedia}
          openAsset={getAssetTab}
          loadGuarded={(block) => getGuardedBlock(scribe.open?.id ?? '', block)}
        />
      {:else}
        <MarBlockReader value={scribe.open.content} readonlyDisplay="block" onopenmention={scribe.follow} openAsset={getAssetTab} loadGuarded={(block) => getGuardedBlock(scribe.open?.id ?? '', block)} />
      {/if}
    {/key}
  {/if}
</section>

{#if media}
  <MediaDialog
    kind={media.kind}
    current={media.current}
    getAssets={(query, kind) => getAssets(query, kind, { kind: 'user' })}
    uploadFile={postMedia}
    onclose={(asset) => {
      media?.resolve(asset)
      media = null
    }}
  />
{/if}

<style>
  .scribe-page {
    min-width: 0;
    padding: var(--space-3) var(--space-6) var(--space-6);
  }

  .scribe-page :global(.mar-block-editor-readonly .mar-block-surface) {
    padding-inline: var(--mar-block-inset, 3rem);
  }

  .scribe-page :global(.mar-block-editor-readonly .mar-block-edit-block:not(table, tr, td, th, .mar-cb)) {
    margin-inline: calc(-1 * var(--mar-block-pad-x));
  }

  .scribe-page :global(.mar-block-editor-readonly .mar-be-text:empty) {
    min-height: 1lh;
  }

  .scribe-page :global(.mar-block-editor-readonly .mar-block-surface [data-type='column']) {
    min-height: 2.5rem;
  }

  .scribe-page :global(.mar-block-editor-readonly .mar-be-feature:hover) {
    transform: none;
  }
</style>
