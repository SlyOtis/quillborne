<script lang="ts">
  import { getAssets, getAssetTab, isDeadFile, postFile } from '$lib/api'
  import {getContext} from "svelte";
  import type {CharacterContext} from "$lib/types";
  import {marDocumentFromJson, type MarBlockMention, type MarMediaAsset, type MarMediaKind} from "@nimling/marblocks/core";
  import {MarBlockEditor} from "@nimling/marblocks/svelte";
  import {createPoll, slashCommands} from "$lib/blocks";
  import GalleryDialog from "$components/GalleryDialog.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import StoredImage from "$components/ui/StoredImage.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Field from "$components/ui/Field.svelte";
  import Section from "$components/ui/Section.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import { characterWriteError, deletePicture, postPictures, putNotes, putPicture } from "$lib/engine";
  import type { CharacterPicture } from "$lib/character.types";
  import { putQuery, query } from "$lib/navigation";
  import { navigate } from "sly-svelte-location-router";
  import { aiService, getReadPicture, hasReplicateKey } from "$lib/ai";

  const {background, info} = getContext<CharacterContext>('character')

  const TAG_LENGTH = 24
  const TAG_COUNT = 12

  let media = $state<{kind: MarMediaKind, current?: string, resolve: (asset: MarMediaAsset | null) => void} | null>(null)

  const story = $derived($background.description ?? '')
  const kept = $derived($info.pictures ?? [])
  const told = $derived(getPictures(story))
  const all = $derived<CharacterPicture[]>([...new Set([$info.imageUrl, ...kept.map((one) => one.url), ...told])]
    .filter(address => address && !isDeadFile(address))
    .map((url) => kept.find((one) => one.url === url) ?? {url}))
  const tags = $derived(getTagCounts(all))
  const tag = $derived(tags.some(([one]) => one === $query.get('pictureTag')) ? $query.get('pictureTag') ?? '' : '')
  const shown = $derived(tag ? all.filter((one) => one.tags?.includes(tag)) : all)
  const pictures = $derived(shown.map((one) => one.url))
  let galleryOpen = $state(false)
  let galleryAt = $state(0)
  let picker = $state<HTMLInputElement>()
  let uploading = $state(false)
  let editing = $state<CharacterPicture | null>(null)
  let draftTag = $state('')
  let describing = $state<string[]>([])

  function getPictures(content: string): string[] {
    return Object.values(marDocumentFromJson(content).blocks ?? {})
      .filter((block) => block.kind === 'image' && block.options.src)
      .map((block) => String(block.options.src))
  }

  function getTagCounts(list: CharacterPicture[]): [string, number][] {
    const counts = new Map<string, number>()
    for (const one of list) for (const each of one.tags ?? []) counts.set(each, (counts.get(each) ?? 0) + 1)
    return [...counts].sort(([a, left], [b, right]) => right - left || a.localeCompare(b))
  }

  function getTag(word: string): string {
    return word.toLowerCase().replace(/[^\p{L}\p{N} ]/gu, ' ').replace(/\s+/g, ' ').trim().slice(0, TAG_LENGTH)
  }

  function isRemovable(picture: CharacterPicture): boolean {
    return picture.url === $info.imageUrl || kept.some((one) => one.url === picture.url)
  }

  function openPicture(at: number) {
    galleryAt = at
    galleryOpen = true
  }

  function putPortrait(url: string) {
    info.update((state) => ({...state, imageUrl: url}))
  }

  async function postUploads(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const files = [...(input.files ?? [])].filter((file) => file.type.startsWith('image/'))
    input.value = ''
    if (!files.length) return
    uploading = true
    const urls: string[] = []
    try {
      for (const file of files) urls.push((await postFile(file, {kind: 'user'})).url)
    } catch (reason) {
      characterWriteError.set(reason instanceof Error ? reason.message : String(reason))
    } finally {
      uploading = false
    }
    if (urls.length) postPictures(urls)
    if ($hasReplicateKey) for (const url of urls) describe({url}, false)
  }

  function describe(picture: CharacterPicture, force: boolean) {
    if (describing.includes(picture.url)) return
    describing = [...describing, picture.url]
    aiService.postPictureReading(picture.url)
      .then((reading) => {
        const next = getReadPicture(kept.find((one) => one.url === picture.url) ?? picture, reading, force, getTag, TAG_COUNT)
        putPicture(next)
        if (editing?.url === next.url) editing = {...next, tags: [...(next.tags ?? [])]}
      })
      .catch((reason) => characterWriteError.set(reason instanceof Error ? reason.message : String(reason)))
      .finally(() => (describing = describing.filter((one) => one !== picture.url)))
  }

  function openEditor(picture: CharacterPicture) {
    editing = {...picture, tags: [...(picture.tags ?? [])]}
    draftTag = ''
  }

  function putEditing(next: Partial<CharacterPicture>) {
    if (!editing) return
    editing = {...editing, ...next}
    putPicture(editing)
  }

  function postTag() {
    const word = getTag(draftTag)
    draftTag = ''
    const held = editing?.tags ?? []
    if (!word || held.includes(word) || held.length >= TAG_COUNT) return
    putEditing({tags: [...held, word]})
  }

  function keyTag(event: KeyboardEvent) {
    if (event.key !== 'Enter') return
    event.preventDefault()
    postTag()
  }

  function deleteEditing() {
    if (!editing) return
    deletePicture(editing.url)
    editing = null
  }

  function write(next: string) {
    background.update((state) => ({...state, description: next}))
  }

  async function seek(query: string): Promise<MarBlockMention[]> {
    const wanted = query.toLowerCase()
    return ($background.additional ?? [])
      .filter((one) => one.title.toLowerCase().includes(wanted))
      .map((one) => ({id: one.title, label: one.title}))
  }

  function getMedia(kind: MarMediaKind, current?: string): Promise<MarMediaAsset | null> {
    return new Promise((resolve) => (media = {kind, current, resolve}))
  }

  function postMedia(file: File): Promise<MarMediaAsset> {
    return postFile(file, {kind: 'user'})
  }
</script>

{#snippet prose()}
    <MarBlockEditor
        value={story}
        placeholder="Write their story, or press slash for a block"
        {slashCommands}
        {createPoll}
        readonlyDisplay="block"
        onchange={write}
        searchMentions={seek}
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
    <Field label="Alignment" id="character-alignment" help="Written after the class under the name">
        <input id="character-alignment" value={$info.alignment ?? ''} placeholder="Neutral Good" onchange={event => { const alignment = event.currentTarget.value.trim(); info.update(state => ({...state, alignment: alignment || undefined})) }} />
    </Field>
    <Field label="Notes" id="character-notes" help="What you write down at the table, kept on the character">
        <textarea id="character-notes" rows="6" value={$info.notes ?? ''} onchange={event => putNotes(event.currentTarget.value)}></textarea>
    </Field>
{/snippet}

<div class="dnd-story">
    <div class="dnd-story-gallery">
        <Section title="Pictures" note={String(all.length)}>
            {#if tags.length}
                <div class="dnd-story-tags" role="group" aria-label="Show only the pictures tagged">
                    {#each tags as [one, count] (one)}
                        <Chip on={tag === one} onclick={() => putQuery({pictureTag: tag === one ? null : one})}>{one} <span class="dnd-story-tag-count">{count}</span></Chip>
                    {/each}
                </div>
            {/if}
            <div class="dnd-story-pictures">
                {#each shown as picture, at (picture.url)}
                    {@const main = picture.url === $info.imageUrl}
                    <div class="dnd-story-picture" class:dnd-story-picture-main={main}>
                        <button type="button" class="dnd-story-picture-face" title={picture.title || `Show picture ${at + 1} of ${$info.name || 'the character'}`} onclick={() => openPicture(at)}>
                            <StoredImage src={picture.url} alt={picture.title || $info.name || 'Character'} />
                            {#if describing.includes(picture.url)}
                                <span class="dnd-story-picture-word">Describing</span>
                            {:else if picture.title || picture.tags?.length}
                                <span class="dnd-story-picture-word">{picture.title || picture.tags?.slice(0, 4).join(', ')}</span>
                            {/if}
                        </button>
                        <span class="dnd-story-picture-acts">
                            {#if isRemovable(picture)}
                                <IconBtn title="Delete the picture" onclick={() => deletePicture(picture.url)}><Glyph name="trash" /></IconBtn>
                            {/if}
                            <span class="dnd-story-picture-gap"></span>
                            <IconBtn title="Edit the title and tags" onclick={() => openEditor(picture)}><Glyph name="info" /></IconBtn>
                            {#if main}
                                <span class="dnd-story-picture-seal" title="The portrait"><Glyph name="check" /></span>
                            {:else}
                                <IconBtn title="Use as portrait" onclick={() => putPortrait(picture.url)}><Glyph name="star" /></IconBtn>
                            {/if}
                        </span>
                    </div>
                {/each}
                <button type="button" class="dnd-story-picture dnd-story-picture-add" disabled={uploading} onclick={() => picker?.click()}>
                    <span class="dnd-story-picture-mark"><Glyph name="add" /></span>
                    <span>{uploading ? 'Uploading' : 'Add image'}</span>
                </button>
            </div>
            <input bind:this={picker} class="dnd-story-pick" type="file" accept="image/*" multiple aria-label="Add images" onchange={postUploads} />
        </Section>
    </div>
    <div class="dnd-story-prose">
        <Section title={$background.title || 'Background'} note={$background.subTitle}>
            {#snippet actions()}
                <IconBtn title="Edit as scribe" onclick={() => navigate('/main/scribe')}><Glyph name="edit" /></IconBtn>
            {/snippet}
            <div class="dnd-story-text">
                {@render prose()}
            </div>
        </Section>
    </div>
    <div class="dnd-story-side">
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
    <GalleryDialog bind:isOpen={galleryOpen} bind:at={galleryAt} images={pictures} main={$info.imageUrl} alt={$info.name || 'Character'} canWrite onmain={putPortrait} />
{/if}

<BaseDialog isOpen={Boolean(editing)} onClose={() => (editing = null)} title={editing?.title || 'Picture'} width="56rem">
    {#if editing}
        <div class="dnd-story-editor">
            <span class="dnd-story-editor-image"><StoredImage src={editing.url} alt={editing.title || $info.name || 'Character'} /></span>
            <div class="dnd-story-editor-side">
                <Field label="Title" id="picture-title">
                    <input id="picture-title" type="text" maxlength="60" placeholder="Name this image" value={editing.title ?? ''} onchange={event => putEditing({title: event.currentTarget.value.trim()})} />
                </Field>
                <Field label="Description" id="picture-description">
                    <textarea id="picture-description" rows="4" maxlength="400" placeholder="Describe this image" value={editing.description ?? ''} onchange={event => putEditing({description: event.currentTarget.value.trim()})}></textarea>
                </Field>
                <Field label="Tags" id="picture-tag">
                    <input id="picture-tag" type="text" maxlength={TAG_LENGTH} placeholder="Add a tag and press enter" bind:value={draftTag} onkeydown={keyTag} />
                </Field>
                <div class="dnd-story-editor-tags">
                    {#each editing.tags ?? [] as one (one)}
                        <Chip>
                            {one}
                            {#snippet action()}
                                <IconBtn title="Remove the tag {one}" tone="ink" onclick={() => putEditing({tags: (editing?.tags ?? []).filter((each) => each !== one)})}><Glyph name="close" /></IconBtn>
                            {/snippet}
                        </Chip>
                    {:else}
                        <span class="dnd-story-editor-none">No tags yet.</span>
                    {/each}
                    <IconBtn title="Add the tag" disabled={!getTag(draftTag)} onclick={postTag}><Glyph name="add" /></IconBtn>
                </div>
                <div class="dnd-story-editor-acts">
                    <IconBtn title={$hasReplicateKey ? (describing.includes(editing.url) ? 'Describing the picture' : 'Describe it again with AI, on your Replicate key') : 'Add a Replicate key on your profile to describe pictures with AI'} disabled={!$hasReplicateKey || describing.includes(editing.url)} onclick={() => { if (editing) describe(editing, true) }}><Glyph name="sparkles" /></IconBtn>
                    <IconBtn title="Use as portrait" active={editing.url === $info.imageUrl} onclick={() => { if (editing) putPortrait(editing.url); editing = null }}><Glyph name="user" /></IconBtn>
                    {#if isRemovable(editing)}
                        <IconBtn title="Delete the picture" tone="bane" onclick={deleteEditing}><Glyph name="trash" /></IconBtn>
                    {/if}
                </div>
            </div>
        </div>
    {/if}
</BaseDialog>

<style>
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
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .dnd-story-trait:last-child {
        background: none;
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

    .dnd-story-gallery {
        grid-column: 1 / -1;
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .dnd-story-tags {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
        margin-block-end: var(--space-3);
    }

    .dnd-story-tag-count {
        font-size: var(--text-xs);
        opacity: 0.65;
    }

    .dnd-story-pictures {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(7.5rem, 100%), 1fr));
        grid-auto-flow: dense;
        gap: var(--space-3);
    }

    .dnd-story-picture {
        position: relative;
        aspect-ratio: 1;
        min-width: 0;
        overflow: hidden;
        border-radius: var(--radius-md);
        background: var(--ground-lift);
    }

    .dnd-story-picture:first-child {
        grid-column: span 2;
        grid-row: span 2;
    }

    .dnd-story-picture-main {
        outline: var(--border-hair) solid color-mix(in srgb, var(--metal) 70%, transparent);
        outline-offset: calc(var(--border-hair) * -1);
    }

    .dnd-story-picture-face {
        position: absolute;
        inset: 0;
        display: block;
        inline-size: 100%;
        block-size: 100%;
        padding: 0;
        overflow: hidden;
        border: none;
        border-radius: inherit;
        background: none;
        cursor: zoom-in;
    }

    .dnd-story-picture-face:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .dnd-story-picture-face :global(img) {
        display: block;
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }

    .dnd-story-picture-word {
        position: absolute;
        inset-inline: 0;
        inset-block-end: 0;
        padding: var(--space-2) var(--space-3);
        overflow: hidden;
        background: linear-gradient(color-mix(in srgb, var(--metal) 45%, transparent), color-mix(in srgb, var(--metal) 45%, transparent)) top / 100% var(--border-hair) no-repeat, var(--shade-hard);
        font-size: var(--text-xs);
        font-weight: 500;
        text-align: start;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink);
        transform: translateY(101%);
        transition: transform var(--speed) var(--ease);
    }

    .dnd-story-picture:hover .dnd-story-picture-word,
    .dnd-story-picture:focus-within .dnd-story-picture-word {
        transform: none;
    }

    .dnd-story-picture-acts {
        position: absolute;
        inset-inline: 0;
        inset-block-start: 0;
        display: flex;
        align-items: center;
        gap: var(--space-0);
        padding: var(--space-1);
        background: linear-gradient(var(--shade-hard), transparent);
        opacity: 0;
        transition: opacity var(--speed) var(--ease);
    }

    .dnd-story-picture:hover .dnd-story-picture-acts,
    .dnd-story-picture:focus-within .dnd-story-picture-acts {
        opacity: 1;
    }

    .dnd-story-picture-main .dnd-story-picture-acts {
        opacity: 1;
        background: none;
    }

    .dnd-story-picture-main:hover .dnd-story-picture-acts,
    .dnd-story-picture-main:focus-within .dnd-story-picture-acts {
        background: linear-gradient(var(--shade-hard), transparent);
    }

    .dnd-story-picture-main .dnd-story-picture-acts > :global(.dnd-iconbtn) {
        visibility: hidden;
    }

    .dnd-story-picture-main:hover .dnd-story-picture-acts > :global(.dnd-iconbtn),
    .dnd-story-picture-main:focus-within .dnd-story-picture-acts > :global(.dnd-iconbtn) {
        visibility: visible;
    }

    @media (hover: none) {
        .dnd-story-picture-acts,
        .dnd-story-picture-word {
            opacity: 1;
            transform: none;
        }

        .dnd-story-picture-main .dnd-story-picture-acts > :global(.dnd-iconbtn) {
            visibility: visible;
        }
    }

    .dnd-story-picture-gap {
        flex: 1;
    }

    .dnd-story-picture-seal {
        display: flex;
        align-items: center;
        justify-content: center;
        align-self: stretch;
        aspect-ratio: 1;
        padding: var(--space-2);
        border-radius: var(--radius-pill);
        background: var(--metal);
        color: var(--ink-on);
    }

    .dnd-story-picture-add {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: var(--space-2);
        padding: var(--space-2);
        border: none;
        outline: var(--border-hair) solid color-mix(in srgb, var(--metal) 30%, transparent);
        outline-offset: calc(var(--border-hair) * -1);
        background: color-mix(in srgb, var(--metal) 5%, transparent);
        font: inherit;
        font-size: var(--text-sm);
        color: var(--ink-faint);
        cursor: pointer;
        transition: color var(--speed) var(--ease), outline-color var(--speed) var(--ease);
    }

    .dnd-story-picture-mark {
        display: flex;
        font-size: var(--text-xl);
    }

    .dnd-story-picture-add :global(svg) {
        color: var(--metal);
    }

    .dnd-story-picture-add:hover:not(:disabled) {
        outline-color: var(--metal);
        color: var(--ink);
    }

    .dnd-story-picture-add:disabled {
        cursor: progress;
        opacity: 0.6;
    }

    .dnd-story-picture-add:focus-visible {
        box-shadow: var(--focus-ring);
    }

    .dnd-story-pictures > .dnd-story-picture-add:first-child {
        grid-column: auto;
        grid-row: auto;
    }

    .dnd-story-pick {
        display: none;
    }

    .dnd-story-editor {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(18rem, 100%), 1fr));
        gap: var(--space-5);
        padding: var(--space-5);
    }

    .dnd-story-editor-image {
        display: flex;
        align-items: center;
        justify-content: center;
        min-width: 0;
        overflow: hidden;
        border-radius: var(--radius-md);
        background: var(--ground-deep);
    }

    .dnd-story-editor-image :global(img) {
        display: block;
        max-inline-size: 100%;
        max-block-size: 60vh;
        object-fit: contain;
    }

    .dnd-story-editor-side {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
    }

    .dnd-story-editor-tags {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .dnd-story-editor-none {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .dnd-story-editor-acts {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        margin-block-start: auto;
        padding-block-start: var(--space-3);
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
