<script lang="ts">
  import { onMount } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { getCatalogEntry, getCatalogFacts, type CatalogEntry, type CatalogKind } from '$lib/catalog'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Ornament from '$components/ui/Ornament.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import Section from '$components/ui/Section.svelte'
  import Shell from '$components/ui/Shell.svelte'

  const { route }: { route?: { params?: Record<string, string> } } = $props()

  let entry = $state<CatalogEntry | null>(null)
  let loading = $state(true)
  let error = $state<string | null>(null)

  const kind = $derived((route?.params?.kind ?? 'classes') as CatalogKind)
  const one = $derived(kind === 'classes' ? 'class' : 'race')

  const traits = $derived(
    ((entry?.features ?? entry?.traits ?? []) as { id: string; name: string; description: string; level?: number }[])
  )

  const levels = $derived(
    [...new Set(traits.map((trait) => trait.level ?? 0))].sort((first, second) => first - second)
  )

  onMount(async () => {
    setTheme(getTheme())

    const id = route?.params?.id
    if (!id) {
      error = 'Nothing was named in the address.'
      loading = false
      return
    }

    try {
      entry = await getCatalogEntry(kind, id)
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      loading = false
    }
  })
</script>

<Shell title={entry?.name ?? one}>
  {#if loading}
    <div class="dnd-loading"><span class="dnd-spinner"></span></div>
  {:else if error || !entry}
    <div class="source-alarm" role="alert">
      <p class="source-alarm-text">{error ?? 'That is not on the shelf.'}</p>
      <IconBtn title="Back to the table" onclick={() => navigate('/main')}><Glyph name={ACTION_GLYPHS.back} /></IconBtn>
    </div>
  {:else}
    <header class="source-crown">
      {#if entry.image}
        <Portrait src={String(entry.image)} alt={entry.name} frame="arch" size="lg" />
      {:else}
        <span class="source-crest">
          <span class="source-plate dnd-shield"></span>
          <Ornament name="crest" tone="metal" />
        </span>
      {/if}
      <p class="dnd-label source-eyebrow">{one}</p>
      <h1 class="source-name">{entry.name}</h1>
      <p class="source-lede">{entry.description}</p>

      <dl class="source-facts">
        {#each getCatalogFacts(kind, entry) as fact (fact.key)}
          <div class="source-fact">
            <dt>{fact.key}</dt>
            <dd>{fact.value}</dd>
          </div>
        {/each}
      </dl>
    </header>

    {#if (entry.full as string[] | undefined)?.length}
      <Section title="About the {one}">
        <div class="source-about">
          {#each entry.full as string[] as paragraph, index (index)}
            <p class="source-prose">{paragraph}</p>
          {/each}
        </div>
      </Section>
    {/if}

    {#if traits.length === 0}
      <Section title={kind === 'classes' ? 'Features' : 'Traits'}>
        <p class="source-note">
          Nothing is written down for this {one} yet. Upload a source for it on the {one} step and the reading fills
          this page.
        </p>
      </Section>
    {:else if kind === 'classes'}
      {#each levels as level (level)}
        <Section title={level ? `Level ${level}` : 'Always'}>
          <ul class="source-list">
            {#each traits.filter((trait) => (trait.level ?? 0) === level) as trait (trait.id)}
              <li class="source-trait">
                <p class="source-trait-name">{trait.name}</p>
                <p class="source-trait-note">{trait.description}</p>
              </li>
            {/each}
          </ul>
        </Section>
      {/each}
    {:else}
      <Section title="Traits">
        <ul class="source-list">
          {#each traits as trait (trait.id)}
            <li class="source-trait">
              <p class="source-trait-name">{trait.name}</p>
              <p class="source-trait-note">{trait.description}</p>
            </li>
          {/each}
        </ul>
      </Section>
    {/if}
  {/if}
</Shell>

<style>
  .source-crown {
    --source-crest-w: calc(var(--space-7) + var(--space-3));
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    min-width: 0;
    padding-block: var(--space-4) var(--space-2);
  }

  .source-crest {
    font-size: var(--text-2xl);
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--source-crest-w);
    aspect-ratio: 5 / 6;
    margin-block-end: var(--space-2);
  }

  .source-plate {
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(--ground-raised);
  }

  .source-eyebrow {
    margin: 0;
  }

  .source-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-3xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.1;
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  .source-lede {
    max-width: var(--size-read-max);
    margin: 0;
    font-size: var(--text-md);
    line-height: 1.6;
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .source-facts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin: var(--space-3) 0 0;
  }

  .source-fact {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    padding: var(--space-2) var(--space-4);
    border-radius: var(--radius-md);
    background: var(--ground-raised);
  }

  .source-fact dt {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .source-fact dd {
    margin: 0;
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    font-variant-numeric: lining-nums tabular-nums;
    color: var(--ink);
  }

  .source-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .source-trait {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding-block: var(--space-4);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .source-trait:first-child {
    padding-top: 0;
  }

  .source-trait:last-child {
    padding-bottom: 0;
    border-bottom: none;
  }

  .source-trait-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .source-trait-note {
    margin: 0;
    max-width: var(--size-read-max);
    font-family: var(--font-prose);
    font-size: var(--text-sm);
    line-height: 1.65;
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .source-about {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
  }

  .source-prose {
    max-width: var(--size-read-max);
    margin: 0;
    font-family: var(--font-prose);
    font-size: var(--text-md);
    line-height: 1.7;
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  .source-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .source-alarm {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
  }

  .source-alarm-text {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
  }
</style>
