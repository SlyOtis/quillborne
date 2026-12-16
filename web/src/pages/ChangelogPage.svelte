<script lang="ts">
  import { onMount } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { marDocumentFromMarkdown } from '@nimling/marblocks/core'
  import { MarBlockReader } from '@nimling/marblocks/svelte'
  import { getAssetTab } from '$lib/api'
  import Shell from '$components/ui/Shell.svelte'
  import PageHead from '$components/ui/PageHead.svelte'

  type Changelog = { title: string; entries: { date: string; items: string[] }[] }

  let log = $state<Changelog | null>(null)
  let error = $state<string | null>(null)

  const content = $derived(
    log
      ? JSON.stringify(
          marDocumentFromMarkdown(log.entries.map((entry) => `## ${entry.date}\n\n${entry.items.map((item) => `- ${item}`).join('\n')}`).join('\n\n'))
        )
      : ''
  )

  onMount(async () => {
    const answer = await fetch('/changelog.json')
    if (!answer.ok) {
      error = `The changelog did not load: ${answer.status} ${answer.statusText}`
      return
    }
    log = (await answer.json()) as Changelog
  })
</script>

<Shell drawers title="What is new" width="wide">
  {#snippet crown()}
    <PageHead title="What is new" description="What has landed on the table, newest first" crumbs={[{ id: 'scribe', title: 'Scribe' }]} oncrumb={() => navigate('/main/scribe')} />
  {/snippet}

  {#if error}
    <p class="dnd-changelog-alarm" role="alert">{error}</p>
  {:else if !log}
    <div class="dnd-loading"><span class="dnd-spinner"></span></div>
  {:else}
    <section class="dnd-changelog" aria-label="Changelog">
      <MarBlockReader value={content} readonlyDisplay="block" openAsset={getAssetTab} />
    </section>
  {/if}
</Shell>

<style>
  .dnd-changelog {
    min-width: 0;
    max-width: var(--size-read-max);
    padding-block: var(--space-5) var(--space-7);
  }

  .dnd-changelog-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }
</style>
