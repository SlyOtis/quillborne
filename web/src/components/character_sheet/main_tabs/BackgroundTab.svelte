<script lang="ts">
  import { getAssets, getAssetTab, isDeadFile, postFile } from '$lib/api'
  import {getContext} from "svelte";
  import type {CharacterContext} from "$lib/types";
  import {getColumns, getDocument, type Block, type MediaAsset, type MediaKind, type Mention} from "$lib/blocks";
  import BlockEditor from "$components/ui/BlockEditor.svelte";
  import GalleryDialog from "$components/GalleryDialog.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import StoredImage from "$components/ui/StoredImage.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Field from "$components/ui/Field.svelte";
  import Section from "$components/ui/Section.svelte";
  import { putNotes } from "$lib/engine";
  import { navigate } from "sly-svelte-location-router";

  const {view = 'tab'}: {
    /** `tab` stacks the story over the notes, `page` sets the prose beside the traits and the notes. */
    view?: 'tab' | 'page'
  } = $props()

  const {background, info} = getContext<CharacterContext>('character')

  let media = $state<{kind: MediaKind, current?: string, resolve: (asset: MediaAsset | null) => void} | null>(null)

  const story = $derived($background.description ?? '')
  const pictures = $derived(view === 'page' ? [...new Set([$info.imageUrl, ...getPictures(getDocument(story).blocks)])].filter(address => address && !isDeadFile(address)) : [])
  let galleryOpen = $state(false)
  let galleryAt = $state(0)

  function getPictures(blocks: Block[]): string[] {
    return blocks.flatMap((block) =>
      block.kind === 'columns' ? getColumns(block.text).flatMap((column) => getPictures(getDocument(column).blocks))
        : block.kind === 'image' && block.options.src ? [block.options.src]
          : []
    )
  }

  function openPicture(at: number) {
    galleryAt = at
    galleryOpen = true
  }

  function write(next: string) {
    background.update((state) => ({...state, description: next}))
  }

  async function seek(mark: '@' | '#', query: string): Promise<Mention[]> {
    if (mark === '#') return []
    const wanted = query.toLowerCase()
    return ($background.additional ?? [])
      .filter((one) => one.title.toLowerCase().includes(wanted))
      .map((one) => ({id: one.title, label: one.title.replace(/\s+/g, '')}))
  }

  function getMedia(kind: MediaKind, current?: string): Promise<MediaAsset | null> {
    return new Promise((resolve) => (media = {kind, current, resolve}))
  }

  function postMedia(file: File): Promise<MediaAsset> {
    return postFile(file, {kind: 'user'})
  }
</script>

{#snippet prose()}
    <BlockEditor
        value={story}
        placeholder="Write their story, or press slash for a block"
        onchange={write}
        onsearch={seek}
        requestMedia={getMedia}
        uploadFile={postMedia}
        openAsset={getAssetTab}
    />

    {#if media}
        <MediaDialog
            kind={media.kind}
            current={media.current}
            getAssets={(query, wanted) => getAssets(query, wanted, {kind: 'user'})}
            uploadFile={postMedia}
            onclose={(asset) => {
                media?.resolve(asset)
                media = null
            }}
        />
    {/if}
{/snippet}

{#snippet notes()}
    <Field label="Notes" id="character-notes" help="What you write down at the table, kept on the character">
        <textarea id="character-notes" rows="6" value={$info.notes ?? ''} onchange={event => putNotes(event.currentTarget.value)}></textarea>
    </Field>
{/snippet}

{#if view === 'page'}
<div class="dnd-story">
    <div class="dnd-story-prose">
        <Section title={$background.title || 'Background'} note={$background.subTitle}>
            {#snippet actions()}
                <IconBtn title="Edit as scribe" onclick={() => navigate('/main/scribe')}><Glyph name="edit" size="sm" /></IconBtn>
            {/snippet}
            <div class="dnd-story-text">
                {@render prose()}
            </div>
        </Section>
    </div>
    <div class="dnd-story-side">
        {#if pictures.length}
            <Section title="Pictures" note={String(pictures.length)}>
                <div class="dnd-story-pictures">
                    {#each pictures as address, at (address)}
                        <button type="button" class="dnd-story-picture" title="Show picture {at + 1} of {$info.name || 'the character'}" onclick={() => openPicture(at)}>
                            <StoredImage src={address} alt={$info.name || 'Character'} />
                        </button>
                    {/each}
                </div>
            </Section>
        {/if}
        {#if $background?.additional?.length}
            <Section title="Traits">
                <dl class="dnd-story-traits">
                    {#each $background.additional as additional (additional.title)}
                        <div class="dnd-story-trait">
                            <dt>{additional.type}</dt>
                            <dd>
                                <b>{additional.title}</b>
                                {#if additional.description}<span>{additional.description}</span>{/if}
                            </dd>
                        </div>
                    {/each}
                </dl>
            </Section>
        {/if}
        <Section title="Notes">
            <div class="dnd-story-notes">
                {@render notes()}
            </div>
        </Section>
    </div>
</div>
{#if galleryOpen}
    <GalleryDialog bind:isOpen={galleryOpen} bind:at={galleryAt} images={pictures} main={$info.imageUrl} alt={$info.name || 'Character'} />
{/if}
{:else}
<div class="root">
    <div class="scroll">
        <ul>
            <li>
                <div class="title-line">
                    <h4>{$background.title}</h4>
                    <IconBtn title="Edit as scribe" onclick={() => navigate('/main/scribe')}><Glyph name="edit" size="sm" /></IconBtn>
                </div>
                {#if $background?.subTitle}
                    <span class="sub-title">{$background.subTitle}</span>
                {/if}
                <div class="story">
                    {@render prose()}
                </div>
                {#if $background?.additional?.length}
                    <ul class="additional">
                        {#each $background?.additional as additional}
                            <li>
                                <h5>{additional.title}</h5>
                                <span>{additional.type}</span>
                                {#if additional.description}
                                    <p>{additional.description}</p>
                                {/if}
                            </li>
                        {/each}
                    </ul>
                {/if}
            </li>
            <li>
                {@render notes()}
            </li>
        </ul>
    </div>
</div>
{/if}

<style>
    .title-line {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
    }

    .story {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
    }

    .root {
        position: relative;
        width: 100%;
        height: 100%;
        max-height: 100%;
        display: flex;
        justify-content: start;
        align-items: start;
        flex-direction: column;
        overflow: hidden;
    }

    .scroll {
        position: relative;
        width: 100%;
        flex: 1;
        min-height: 0;
        overflow: hidden;
        overflow-y: auto;
    }

    ul, li {
        position: relative;
        list-style: none;
        padding: 0;
        margin: 0;
        width: 100%;
        height: auto;
    }

    ul {
        padding: var(--space-2) var(--space-3);
    }

    li {
        margin-bottom: var(--space-3);
    }

    h4, p, h5 {
        padding: 0;
        margin: 0;
    }

    h4 {
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-lg);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    h5 {
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-md);
        font-weight: 600;
        color: var(--ink);
    }

    .sub-title {
        display: block;
        font-size: var(--text-sm);
        color: var(--ink-faint);
        margin-bottom: var(--space-2);
    }

    .additional {
        margin-top: var(--space-4);
        padding: var(--space-4);
        background: var(--ground-veil);
        border-radius: var(--radius-md);
    }

    .additional span {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }


    .dnd-story {
        display: grid;
        grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr);
        align-items: start;
        gap: var(--space-5);
        min-width: 0;
    }

    .dnd-story-prose,
    .dnd-story-side {
        display: flex;
        flex-direction: column;
        gap: var(--space-6);
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .dnd-story-text {
        max-width: 68ch;
        font-family: var(--font-prose);
        font-size: var(--text-md);
        line-height: 1.7;
    }

    .dnd-story-text :global(p) {
        font-family: var(--font-prose);
    }

    .dnd-story-traits {
        display: flex;
        flex-direction: column;
        margin: 0;
    }

    .dnd-story-trait {
        display: grid;
        grid-template-columns: minmax(0, 0.3fr) minmax(0, 1fr);
        gap: var(--space-3);
        padding-block: var(--space-3);
        border-block-end: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
    }

    .dnd-story-trait:last-child {
        border-block-end: none;
    }

    .dnd-story-trait dt {
        padding-block-start: var(--space-0);
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
        overflow-wrap: anywhere;
    }

    .dnd-story-trait dd {
        display: grid;
        gap: var(--space-0);
        margin: 0;
        font-size: var(--text-sm);
        line-height: 1.55;
        color: var(--ink-dim);
    }

    .dnd-story-trait dd b {
        font-weight: 600;
        color: var(--ink);
    }

    .dnd-story-pictures {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(6rem, 100%), 1fr));
        gap: var(--space-2);
    }

    .dnd-story-picture {
        display: block;
        aspect-ratio: 1;
        padding: 0;
        overflow: hidden;
        border: none;
        border-radius: var(--radius-md);
        background: var(--ground-veil);
        cursor: zoom-in;
        transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
    }

    .dnd-story-picture:hover {
        background: color-mix(in srgb, var(--ink) 10%, transparent);
    }

    .dnd-story-picture:active {
        transform: scale(0.98);
    }

    .dnd-story-picture:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .dnd-story-picture :global(img) {
        display: block;
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }

    .dnd-story-notes :global(textarea) {
        font-family: var(--font-prose);
    }

    @container page (max-width: 900px) {
        .dnd-story {
            grid-template-columns: minmax(0, 1fr);
        }
    }
</style>
