<script lang="ts">
  import { getAssets, getAssetTab, getCampaign, getCampaignCharacters, getCharacters, getCampaignGuards, assetBannerUrl, deleteObjectAsset, getObjectAssets, IMAGE_TYPE_BANNER, postFile, postCampaignGuard, postObjectAsset, putAsset, putAttachments, putResource, type UploadScope } from '$lib/api'
  import type { Campaign, Guard, ObjectAsset, Owner } from '$lib/api/types'
  import { onMount, setContext, type Snippet } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { user } from '$lib/stores/auth.store'
  import { anyDialogOpen, uiStore } from '$lib/stores/ui.store'
  import {
    deleteOne,
    getAll,
    getBlank,
    getChildren,
    getRoots,
    getTrail,
    postOne,
    putOne,
    RESOURCES,
    type Resource,
    type ResourceKind
  } from '$lib/resources'
  import { joinDoc, type Session } from '$lib/collab'
  import { insertBlock, makeBlock, marDocumentFromJson, putGuarded, takeGuarded, updateBlock, type MarBlockGuard, type MarBlockMention, type MarDocument, type MarMediaAsset, type MarMediaKind, type MarPollData } from '@nimling/marblocks/core'
  import { MarBlockEditor, MarBlockReader, type BlockEngine, type SlashCommand } from '@nimling/marblocks/svelte'
  import { createYBinding } from '@nimling/marblocks/collab'
  import { createPoll, deleteGuardedBlock, getGuardedBlock, getGuardOptions, postGuardedBlock, putGuardedBlock, putSnapshotContent, slashCommands } from '$lib/blocks'
  import ResourceAccess from '$components/campaign/ResourceAccess.svelte'
  import AccessDialog from '$components/AccessDialog.svelte'
  import Field from '$components/ui/Field.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import FrameDialog from '$components/FrameDialog.svelte'
  import GalleryDialog from '$components/GalleryDialog.svelte'
  import MediaDialog from '$components/MediaDialog.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import { PORTRAIT_FRAMES, type PortraitFrame } from '$components/ui/Portrait.svelte'
  import BlockSidebar from '$components/ui/BlockSidebar.svelte'
  import Sidebar from '$components/ui/Sidebar.svelte'
  import Button from '$components/ui/Button.svelte'
  import Chip from '$components/ui/Chip.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import PageHead from '$components/ui/PageHead.svelte'
  import Shell, { type Crumb } from '$components/ui/Shell.svelte'
  import Tree, { type TreeRow } from '$components/ui/Tree.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'

  const {
    kind,
    fixed,
    line,
    facts,
    form,
    tail,
    bar
  }: {
    /** Which resource the page it scaffolds is for. */
    kind: ResourceKind
    /** A resource handed in whole, read and never written, such as a general item. */
    fixed?: Record<string, unknown> & Resource
    /** The type's own line under the title, drawn while reading. */
    line?: Snippet<[Record<string, unknown> & Resource]>
    /** The type's own facts, drawn while reading. */
    facts?: Snippet<[Record<string, unknown> & Resource]>
    /** The type's own fields, drawn while writing. */
    form?: Snippet<[Record<string, unknown> & Resource]>
    /** The type's own part under the page, handed whether it is being written. */
    tail?: Snippet<[Record<string, unknown> & Resource, boolean]>
    /** The type's own actions, placed among the page's while reading. */
    bar?: Snippet<[Record<string, unknown> & Resource, Owner]>
  } = $props()

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  const steps = $derived($resolvedRoute.path.split('/').filter(Boolean).slice(1))
  const campaignId = $derived(steps[0] === 'campaign' ? steps[1] ?? '' : '')
  const shape = $derived(RESOURCES[kind])
  const owner = $derived<Owner>(
    campaignId ? { at: 'campaign', id: campaignId } : { at: 'user', id: $user?.user_id ?? '' }
  )
  const under = $derived(campaignId ? `/main/campaign/${campaignId}/${kind}` : `/main/${kind}`)
  const scope = $derived<UploadScope>(campaignId ? { kind: 'campaignFile', campaignId } : { kind: 'user' })
  const recordId = $derived((campaignId ? steps[3] : steps[1]) ?? 'create')
  const fresh = $derived(recordId === 'create')

  let campaign = $state<Campaign | null>(null)
  let all = $state<Resource[]>([])
  let one = $state<Record<string, unknown> & Resource>(blank())

  let tabsOpen = $state(true)
  let asideOpen = $state(false)
  let loading = $state(true)
  let busy = $state(false)
  let error = $state<string | null>(null)
  let word = $state<string | null>(null)
  let picker = $state<HTMLInputElement>()
  let accessOpen = $state(false)
  let dropOpen = $state(false)
  let frameOpen = $state(false)
  let galleryOpen = $state(false)
  let blocksOpen = $state(false)
  let editor = $state<ReturnType<typeof MarBlockEditor>>()
  let galleryAt = $state(0)
  let media = $state<{ kind: MarMediaKind; current?: string; resolve: (asset: MarMediaAsset | null) => void } | null>(null)
  let frame = $state('')
  let tagLine = $state('')

  const traced = $derived(PORTRAIT_FRAMES.find((choice) => choice.id === one.frame)?.id ?? null)

  const canWrite = $derived(
    fixed ? false : fresh || !one.user_id ? Boolean($user) : Boolean($user && one.user_id === $user.user_id)
  )
  let editing = $state(false)
  const writing = $derived(editing || fresh)

  let past = $state<string[]>([])
  let ahead = $state<string[]>([])
  let began = $state('')
  let held = $state('')
  let stepping = $state(false)

  const shot = $derived(
    JSON.stringify({ ...one, created_at: null, id: null }) + `|${tagLine}`
  )
  const changed = $derived(shot !== began)

  $effect(() => {
    const now = shot
    if (!writing) return
    if (now === held) return

    if (stepping) {
      stepping = false
      held = now
      return
    }

    past = [...past, held]
    ahead = []
    held = now
  })
  const named = $derived(one.title.trim().length > 0)
  const kids = $derived(getChildren(all, recordId))
  const trail = $derived(fresh ? [] : getTrail(all, recordId))
  const twigs = $derived(getRoots(all).map(limb))
  const crumbs = $derived<Crumb[]>([
    ...trail.filter((step) => step.id !== recordId).map((step) => ({ id: `${under}/${step.id}`, title: step.title }))
  ])
  const names = $derived<MarBlockMention[]>(all.map((entry) => ({ id: entry.id, label: entry.title, href: entry.id, image: entry.image || undefined })))

  /** What the mention popup offers, out of the roll that is already loaded. */
  async function seek(query: string): Promise<MarBlockMention[]> {
    const wanted = query.toLowerCase()
    return names.filter((one) => one.label.toLowerCase().includes(wanted))
  }

  /**
   * A mention is resolved against what the roll actually holds: by the id it was
   * picked with, or by the name a mention written before the picker carries.
   * A name nothing answers to is left alone rather than opening the wrong page.
   */
  async function follow(mention: { id: string }) {
    if (/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(mention.id)) {
      navigate(`${under}/${mention.id}`)
      return
    }

    const wanted = mention.id.replace(/\s+/g, '').toLowerCase()
    const matches = (entry: Resource) => entry.title.replace(/\s+/g, '').toLowerCase() === wanted

    const here = all.find(matches)
    if (here) {
      navigate(`${under}/${here.id}`)
      return
    }

    const base = campaignId ? `/main/campaign/${campaignId}` : '/main'
    for (const roll of Object.keys(RESOURCES) as ResourceKind[]) {
      if (roll === kind) continue
      const found = (await getAll(owner, roll).catch(() => [])).find(matches)
      if (found) {
        navigate(`${base}/${roll}/${found.id}`)
        return
      }
    }

    const sheets = await (campaignId ? getCampaignCharacters(campaignId) : getCharacters()).catch(() => [])
    const sheet = sheets.find((entry) => entry.metadata.name.replace(/\s+/g, '').toLowerCase() === wanted)
    if (sheet) {
      navigate(`/main/character/${sheet.id}`)
      return
    }

    word = `Nothing on any roll is called ${mention.id}.`
  }

  function limb(entry: Resource): TreeRow {
    return {
      id: entry.id,
      title: entry.title,
      mark: shape.mark(entry),
      kids: getChildren(all, entry.id).map(limb)
    }
  }

  function blank(): Record<string, unknown> & Resource {
    return { ...getBlank(kind, $user?.user_id ?? ''), share_campaigns: owner.at === 'campaign' && !shape.locks ? [owner.id] : [] }
  }

  onMount(() => setTheme(getTheme()))

  let read = $state('')

  $effect(() => {
    if (fixed) {
      one = fixed
      loading = false
      return
    }
    if (!owner.id) return

    const now = `${owner.at}/${owner.id}/${kind}`
    if (now === read) return
    read = now

    void (async () => {
      try {
        campaign = campaignId ? await getCampaign(campaignId) : null
        await reload()
      } catch (reason) {
        error = reason instanceof Error ? reason.message : String(reason)
      } finally {
        loading = false
      }
    })()
  })

  async function reload() {
    all = await getAll(owner, kind)
  }

  let drawn = $state('')

  $effect(() => {
    if (loading || fixed) return

    const found = all.find((entry) => entry.id === recordId)
    const now = `${recordId}/${all.length}/${found ? 'held' : 'void'}`
    if (now === drawn) return
    drawn = now

    if (fresh) {
      one = blank()
      tagLine = ''
      return
    }

    if (!found) return
    one = found as Record<string, unknown> & Resource
    tagLine = found.tags.join(', ')
  })

  let session = $state.raw<Session | null>(null)
  let bound = $state(false)

  function openWriting() {
    began = shot
    held = shot
    past = []
    ahead = []
    editing = true
    if (!fresh) joinShared()
  }

  function joinShared() {
    const joined = joinDoc(owner, shape.part, recordId)
    session = joined
    void joined.ready.then(() => {
      if (session === joined) bound = true
    })
  }

  /** Binds the editor to the shared document the page is written in, once it holds what was stored. */
  function share(engine: BlockEngine) {
    return createYBinding(engine, { ydoc: (session as Session).ydoc })
  }

  async function leaveShared() {
    const held = session
    session = null
    bound = false
    await held?.leave()
  }

  function wear(snapshot: string) {
    if (!snapshot) return
    const [body, tags] = snapshot.split('|')
    const held = JSON.parse(body) as Record<string, unknown>
    stepping = true
    one = { ...one, ...held, id: one.id, created_at: one.created_at }
    tagLine = tags ?? ''
    const engine = session ? editor?.getEngine() : undefined
    engine?.dispatch(() => ({ doc: marDocumentFromJson(one.content) }))
  }

  function stepBack() {
    if (past.length === 0) return
    const last = past[past.length - 1]
    past = past.slice(0, -1)
    ahead = [shot, ...ahead]
    wear(last)
  }

  function stepForward() {
    if (ahead.length === 0) return
    const next = ahead[0]
    ahead = ahead.slice(1)
    past = [...past, shot]
    wear(next)
  }

  function revert() {
    past = []
    ahead = []
    wear(began)
  }

  /** Stores a file the editor made, through the one uploader the app keeps. */
  async function postMedia(file: File) {
    error = null
    try {
      return await postFile(file, scope)
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
      throw reason
    }
  }

  function getMedia(kind: MarMediaKind, current?: string): Promise<MarMediaAsset | null> {
    return new Promise((resolve) => (media = { kind, current, resolve }))
  }

  /** The question, the choices and the tally of a poll, read from the votes the block keeps. */
  async function resolvePoll(pollId: string): Promise<MarPollData> {
    const block = Object.values(marDocumentFromJson(one.content).blocks ?? {}).find((entry) => entry.kind === 'poll' && entry.options.pollId === pollId)
    const options = Array.isArray(block?.options.options) ? (block.options.options as string[]) : []
    const votes = (block?.options.votes ?? {}) as Record<string, string>
    const mine = options.indexOf(votes[$user?.user_id ?? ''] ?? '')
    return {
      question: String(block?.options.question ?? ''),
      options,
      votes: options.map((choice) => Object.values(votes).filter((entry) => entry === choice).length),
      userVoteIndex: mine < 0 ? null : mine,
      status: 'open'
    }
  }

  /** A poll is answered in place, and the answer is written with the resource. */
  async function votePoll(pollId: string, index: number): Promise<MarPollData> {
    const userId = $user?.user_id
    const document = marDocumentFromJson(one.content)
    const block = Object.values(document.blocks ?? {}).find((entry) => entry.kind === 'poll' && entry.options.pollId === pollId)
    const choice = Array.isArray(block?.options.options) ? (block.options.options as string[])[index] : undefined
    if (userId && block && choice !== undefined) {
      const votes = { ...((block.options.votes ?? {}) as Record<string, string>) }
      if (votes[userId] === choice) delete votes[userId]
      else votes[userId] = choice
      const written = JSON.stringify(updateBlock(document, block.id, (entry) => ({ ...entry, options: { ...entry.options, votes } })))
      one.content = written
      await putOne(owner, kind, recordId, { ...one, content: written })
    }
    return resolvePoll(pollId)
  }

  function openGallery(address: string) {
    galleryAt = Math.max(0, one.images.indexOf(address))
    galleryOpen = true
  }

  async function keepMain(address: string) {
    one.image = address
    if (writing) return
    busy = true
    error = null
    try {
      await putOne(owner, kind, recordId, one)
      await reload()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function openFrame() {
    frame = one.frame
    frameOpen = true
  }

  $effect(() => {
    if (frameOpen || frame === one.frame) return
    one.frame = frame
    if (!writing) void keepFrame()
  })

  async function keepFrame() {
    busy = true
    error = null
    try {
      await putOne(owner, kind, recordId, one)
      await reload()
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function addImage(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return

    busy = true
    error = null
    try {
      const { url: address } = await postFile(file, campaignId ? { kind: 'campaignMap', campaignId } : { kind: 'user' })
      one.images = [...one.images, address]
      if (!one.image) one.image = address
      if (!writing) {
        await putOne(owner, kind, recordId, one)
        await reload()
      }
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function save() {
    busy = true
    error = null
    word = null
    one.tags = tagLine.split(',').map((one) => one.trim()).filter(Boolean)
    one.facts = one.facts
      .map((fact) => ({ label: fact.label.trim(), value: fact.value.trim() }))
      .filter((fact) => fact.label || fact.value)

    try {
      if (fresh) {
        const id = await postOne(owner, kind, one)
        await putAttachments(id, one.content)
        await reload()
        navigate(`${under}/${id}`)
      } else {
        await putOne(owner, kind, recordId, one)
        await putAttachments(recordId, one.content)
        await reload()
        editing = false
        past = []
        ahead = []
        began = shot
        await leaveShared()
      }
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function drop() {
    busy = true
    error = null
    try {
      await leaveShared()
      await deleteOne(owner, kind, one)
      dropOpen = false
      navigate(under)
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
      dropOpen = false
    } finally {
      busy = false
    }
  }

  const fail = (reason: unknown) => (error = reason instanceof Error ? reason.message : String(reason))

  let banner = $state<ObjectAsset | null>(null)
  let picking = $state(false)
  const bannerId = $derived(fresh || fixed ? '' : recordId)
  const picture = $derived(assetBannerUrl(banner?.asset_id) ?? '')

  async function getBanners(id: string) {
    return ((await getObjectAssets('resource', id)) ?? []).filter((link) => link.asset?.type === IMAGE_TYPE_BANNER)
  }

  async function loadBanner(id: string) {
    const links = await getBanners(id)
    if (id === bannerId) banner = links[0] ?? null
  }

  $effect(() => {
    banner = null
    if (bannerId) void loadBanner(bannerId).catch(fail)
  })

  async function clearBanner() {
    const id = bannerId
    if (!id) return
    try {
      for (const link of await getBanners(id)) await deleteObjectAsset(link.asset_id, link.id)
      banner = null
    } catch (reason) {
      fail(reason)
    }
  }

  async function pickBanner(asset: MarMediaAsset | null) {
    picking = false
    const id = bannerId
    if (!asset || !id) return
    try {
      if (banner && banner.asset_id !== asset.id) await clearBanner()
      await putAsset(asset.id, { type: IMAGE_TYPE_BANNER })
      const links = (await getObjectAssets('resource', id)) ?? []
      if (!links.some((link) => link.asset_id === asset.id)) await postObjectAsset(asset.id, 'resource', id)
      await loadBanner(id)
    } catch (reason) {
      fail(reason)
    }
  }

  let guards = $state<Guard[]>([])
  let guarding = $state(false)
  let guardOpen = $state(false)
  let guardName = $state('')
  let guardNote = $state('')
  let guardBusy = $state(false)
  let guardError = $state<string | null>(null)
  let guardAsked: ((guard: MarBlockGuard | null) => void) | null = null

  $effect(() => {
    guards = []
    guarding = false
    const asked = campaignId
    if (!asked || !writing || fresh) return
    void getCampaignGuards(asked)
      .then((held) => {
        if (asked !== campaignId) return
        guards = held
        guarding = true
      })
      .catch(() => undefined)
  })

  $effect(() => {
    if (guardOpen || !guardAsked) return
    guardAsked(null)
    guardAsked = null
  })

  const guardHost = $derived(guarding ? { guards: getGuardOptions(guards), requestGuard, createGuarded, updateGuarded, deleteGuarded } : {})

  function requestGuard(): Promise<MarBlockGuard | null> {
    guardAsked?.(null)
    guardName = ''
    guardNote = ''
    guardError = null
    guardOpen = true
    return new Promise((resolve) => (guardAsked = resolve))
  }

  async function makeGuard() {
    guardBusy = true
    guardError = null
    try {
      const made = await postCampaignGuard(campaignId, { name: guardName.trim(), description: guardNote.trim() })
      guards = [...guards, made]
      guardAsked?.(getGuardOptions([made])[0])
      guardAsked = null
      guardOpen = false
    } catch (reason) {
      guardError = reason instanceof Error ? reason.message : String(reason)
    } finally {
      guardBusy = false
    }
  }

  function resolveGuarded(block: string) {
    return getGuardedBlock(recordId, block)
  }

  async function createGuarded(block: string, guard: MarBlockGuard, content: MarDocument): Promise<boolean> {
    const stored = await postGuardedBlock(recordId, block, guard, content).catch((reason) => {
      fail(reason)
      return false
    })
    if (!stored) return false
    const guarded = { ...makeBlock('guarded'), id: block }
    const ids = Object.keys(content.blocks)
    setTimeout(() => {
      putSnapshots((doc) => putGuarded(doc, ids, guarded))
      void keepHidden().catch(fail)
    }, 0)
    return true
  }

  async function updateGuarded(block: string, patch: { guard: MarBlockGuard; content: MarDocument }) {
    await putGuardedBlock(recordId, block, patch.guard, patch.content).catch((reason) => {
      fail(reason)
      throw reason
    })
  }

  async function keepHidden() {
    await putResource(recordId, { body: one.content })
    await session?.fold()
  }

  async function deleteGuarded(block: string) {
    const content = await deleteGuardedBlock(recordId, block).catch((reason) => {
      fail(reason)
      return null
    })
    if (content) setTimeout(() => putSnapshots((doc) => takeGuarded(doc, block, content)), 0)
    return content
  }

  function putSnapshots(change: (doc: MarDocument) => MarDocument) {
    past = past.map((snapshot) => putSnapshotContent(snapshot, change))
    ahead = ahead.map((snapshot) => putSnapshotContent(snapshot, change))
    began = putSnapshotContent(began, change)
  }

  async function createPageBlock(title: string) {
    const id = await postOne(owner, kind, { ...blank(), title, parent_id: recordId })
    await reload()
    asideOpen = true
    return { assetId: id, label: title }
  }

  function openPageBlock(id: string) {
    navigate(`${under}/${id}`)
  }

  function addBlock(command: SlashCommand) {
    const engine = editor?.getEngine()
    if (!engine) return
    const paragraph = makeBlock('paragraph')
    engine.dispatch((document) => ({ doc: insertBlock(document, paragraph, null, document.root.length) }))
    command.run({ engine, blockId: paragraph.id })
  }

  function dragBlock(event: PointerEvent, command: SlashCommand) {
    editor?.startExternalDrag(event, {
      label: command.title,
      icon: command.icon,
      insert: ({ engine }) => {
        const blockId = engine.currentBlockId()
        if (blockId) command.run({ engine, blockId })
      }
    })
  }
</script>

{#snippet ground()}
  <span class="page-ground"></span>
{/snippet}

{#snippet heading()}
  <input class="dnd-heading dnd-heading-hero page-name page-title-host" placeholder="Name it" aria-label="Title" bind:value={one.title} />
{/snippet}

{#snippet actions()}
  {#if writing}
    <IconBtn title="Back" disabled={past.length === 0} onclick={stepBack}>
      <Glyph name={ACTION_GLYPHS.back} />
    </IconBtn>
    <IconBtn title="Forward" disabled={ahead.length === 0} onclick={stepForward}>
      <Glyph name="forward" />
    </IconBtn>
    <IconBtn title="Revert" disabled={!changed} onclick={revert}>
      <Glyph name={ACTION_GLYPHS.revert} />
    </IconBtn>
    <IconBtn title="Save" tone="verdigris" disabled={busy || !named} onclick={save}>
      <Glyph name={ACTION_GLYPHS.save} />
    </IconBtn>
    {#if fresh}
      <IconBtn title={busy ? 'Uploading' : 'Add a picture'} disabled={busy} onclick={() => picker?.click()}>
        <Glyph name="picture" />
      </IconBtn>
    {/if}
  {:else}
    {#if !fixed}
      <IconBtn title={picture ? 'Change banner' : 'Set banner'} disabled={!canWrite} onclick={() => (picking = true)}>
        <Glyph name="image" />
      </IconBtn>
      {#if picture}
        <IconBtn title="Clear banner" disabled={!canWrite} onclick={clearBanner}>
          <Glyph name="cross" />
        </IconBtn>
      {/if}
      <IconBtn title={busy ? 'Uploading' : 'Add a picture'} disabled={!canWrite || busy} onclick={() => picker?.click()}>
        <Glyph name="picture" />
      </IconBtn>
      <IconBtn title={canWrite ? 'Edit' : 'Only the owner may edit this'} disabled={!canWrite} onclick={openWriting}>
        <Glyph name={ACTION_GLYPHS.edit} />
      </IconBtn>
      <IconBtn title="Choose the frame" disabled={!canWrite || !one.image} onclick={openFrame}>
        <Glyph name="gear" />
      </IconBtn>
      <IconBtn title={canWrite ? `Delete this ${shape.word}` : 'Only the owner may delete this'} disabled={!canWrite || busy} onclick={() => (dropOpen = true)}>
        <Glyph name={ACTION_GLYPHS.remove} />
      </IconBtn>
    {/if}
    {@render bar?.(one, owner)}
    <IconBtn title={tabsOpen ? 'Fold the head' : 'Unfold the head'} active={!tabsOpen} onclick={() => (tabsOpen = !tabsOpen)}>
      <Glyph name={tabsOpen ? ACTION_GLYPHS.fold : ACTION_GLYPHS.unfold} />
    </IconBtn>
  {/if}
{/snippet}

{#snippet center()}
  {@render line?.(one)}
{/snippet}

{#snippet cover()}
  <StoredImage src={picture} alt="" />
{/snippet}

<Shell
  drawers
  title={fresh ? `New ${shape.one}` : one.title || shape.one}
  width="full"
  backdrop={ground}
  {crumbs}
  oncrumb={navigate}
  onshare={canWrite ? () => (accessOpen = true) : undefined}
>
  {#snippet crown()}
    <PageHead
      title={one.title}
      heading={writing ? heading : undefined}
      {actions}
      center={!writing && line ? center : undefined}
      description={fresh ? `New ${shape.word}` : writing ? '' : one.description}
      banner={picture ? cover : undefined}
    />
  {/snippet}

  {#if loading}
    <div class="dnd-loading"><span class="dnd-spinner"></span></div>
  {:else}
    <input bind:this={picker} class="page-pick" type="file" accept="image/*" aria-label="Add a picture" onchange={addImage} />

    <div class="page-band-grid" class:page-band-grid-bare={!one.image && one.images.length === 0}>
      {#if one.image || one.images.length > 0}
        <div class="page-side">
          {#if one.image}
            <button type="button" class="page-face" class:page-face-traced={Boolean(traced)} title="Open the pictures" onclick={() => openGallery(one.image)}>
              {#if traced}
                <Portrait src={one.image} alt={one.title} frame={traced} size="fill" />
              {:else}
                <StoredImage src={one.image} alt={one.title} />
              {/if}
            </button>
          {/if}

          {#if one.images.length > 0}
            <div class="dnd-unfold" class:dnd-unfold-open={tabsOpen} inert={!tabsOpen} style:--unfold-reach="calc(var(--space-7) + var(--space-4))">
              <div class="page-gallery-fold">
                <div class="page-gallery" aria-label="Pictures">
                  {#each one.images as address, index (address)}
                    <button
                      type="button"
                      class="page-shot"
                      class:page-shot-on={one.image === address}
                      title={one.image === address ? 'The main picture' : `Picture ${index + 1}`}
                      onclick={() => openGallery(address)}
                    >
                      <StoredImage src={address} alt="" />
                    </button>
                  {/each}
                </div>
              </div>
            </div>
          {/if}
        </div>
      {/if}

      <div class="page-band-main">
        {#if writing}
          <input class="page-lede-host" placeholder="A line that says what this is" aria-label="Description" bind:value={one.description} />
        {/if}
        <div class="dnd-unfold" class:dnd-unfold-open={tabsOpen} inert={!tabsOpen} style:--unfold-reach="calc(var(--space-8) * 10)">
          <div class="page-head">
            {#if error}<p class="page-alarm" role="alert">{error}</p>{/if}
            {#if word}<p class="page-word">{word}</p>{/if}

            <section class="page-part" aria-label="What it is">
              {#if writing}
                <dl class="dnd-facts">
                  {@render form?.(one)}
                  <dt><label for="field-tags">Tags</label></dt>
                  <dd>
                    <input id="field-tags" type="text" placeholder="Comma, separated" bind:value={tagLine} />
                  </dd>
                  {#each one.facts as fact, index (index)}
                    <dt>
                      <input class="page-fact-label" type="text" size="8" placeholder="Label" aria-label="Label" bind:value={fact.label} />
                    </dt>
                    <dd class="page-fact-line">
                      <input type="text" aria-label={fact.label || 'Value'} bind:value={fact.value} />
                      <IconBtn title="Remove the label" onclick={() => (one.facts = one.facts.filter((_, at) => at !== index))}>
                        <Glyph name={ACTION_GLYPHS.remove} />
                      </IconBtn>
                    </dd>
                  {/each}
                </dl>
                <IconBtn title="Add a label" onclick={() => (one.facts = [...one.facts, { label: '', value: '' }])}>
                  <Glyph name={ACTION_GLYPHS.add} />
                </IconBtn>
              {:else}
                <dl class="dnd-facts">
                  {@render facts?.(one)}
                  {#each one.facts as fact (fact)}
                    {#if fact.label}
                      <dt>{fact.label}</dt>
                      <dd>{fact.value}</dd>
                    {/if}
                  {/each}
                </dl>

                {#if one.tags.length > 0}
                  <div class="page-tags">
                    {#each one.tags as tag (tag)}<Chip onclick={() => uiStore.openSearchDialog(tag)}>#{tag}</Chip>{/each}
                  </div>
                {/if}
              {/if}
            </section>
          </div>
        </div>
      </div>
    </div>

    <section class="page-body" aria-label="Content">
      {#if kids.length > 0}
        <header class="page-divide">
          <span class="page-divide-run"></span>
          <IconBtn title={asideOpen ? 'Hide the pages' : 'Show the pages'} active={asideOpen} onclick={() => (asideOpen = !asideOpen)}>
            <Glyph name="sources" />
          </IconBtn>
        </header>
      {/if}

      {#if kids.length > 0}
        <div class="dnd-unfold" class:dnd-unfold-open={asideOpen} inert={!asideOpen} style:--unfold-reach="calc(var(--space-8) * 2)">
          <div class="page-kids">
            {#each kids as kid (kid.id)}
              <button type="button" class="page-kid" onclick={() => navigate(`${under}/${kid.id}`)}>
                {kid.title}
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if writing}
        <div class="page-write" class:page-write-blocks={blocksOpen}>
        {#if !session || bound}
          <MarBlockEditor
            bind:this={editor}
            value={one.content}
            collab={session ? share : undefined}
            placeholder="Write, or press slash for a block"
            {slashCommands}
            {createPoll}
            readonlyDisplay="block"
            onchange={(next) => (one.content = next)}
            requestMedia={getMedia}
            uploadFile={postMedia}
            openAsset={getAssetTab}
            searchMentions={seek}
            onopenmention={follow}
            {createPageBlock}
            onopenpageblock={openPageBlock}
            {resolveGuarded}
            {...guardHost}
          />
        {/if}
        <Sidebar side="end" open={blocksOpen} run="calc(var(--space-8) * 3)">
          <BlockSidebar
            commands={editor?.getEngine().config.slashCommands ?? []}
            onadd={addBlock}
            ondrag={dragBlock}
            onclose={() => (blocksOpen = false)}
          />
        </Sidebar>
        </div>
      {:else}
        <MarBlockReader value={one.content} readonlyDisplay="block" onopenmention={follow} onopenpageblock={openPageBlock} {resolvePoll} {votePoll} openAsset={getAssetTab} {resolveGuarded} />
      {/if}
    </section>

    {@render tail?.(one, writing)}

    {#if fresh}
      <div class="page-acts-row">
        <Button variant="primary" loading={busy} disabled={!named} onclick={save}>
          Create the {shape.word}
        </Button>
        <IconBtn title="Leave without creating" onclick={() => navigate(under)}><Glyph name={ACTION_GLYPHS.close} /></IconBtn>
      </div>
    {/if}

    {#if galleryOpen}
      <GalleryDialog
        bind:isOpen={galleryOpen}
        bind:at={galleryAt}
        images={one.images}
        main={one.image}
        alt={one.title}
        {canWrite}
        onmain={keepMain}
      />
    {/if}

    {#if frameOpen}
      <FrameDialog bind:isOpen={frameOpen} bind:frame src={one.image} alt={one.title} />
    {/if}

    {#if media}
      <MediaDialog
        kind={media.kind}
        current={media.current}
        getAssets={(query, wanted) => getAssets(query, wanted, scope)}
        uploadFile={postMedia}
        onclose={(asset) => {
          media?.resolve(asset)
          media = null
        }}
      />
    {/if}

    {#if picking}
      <MediaDialog
        kind="image"
        current={picture}
        getAssets={(query, wanted) => getAssets(query, wanted, scope)}
        uploadFile={postMedia}
        onclose={pickBanner}
      />
    {/if}

    {#if dropOpen}
      <BaseDialog bind:isOpen={dropOpen} title="Delete {shape.word}">
        <div class="page-drop">
          <p class="page-drop-lede">{one.title} goes for good, with its pictures and every edit written into it. Its sub pages stay on the roll.</p>
        </div>

        {#snippet actions()}
          <Button variant="danger" loading={busy} onclick={drop}>Delete</Button>
        {/snippet}
      </BaseDialog>
    {/if}

    {#if accessOpen}
      <ResourceAccess
        bind:isOpen={accessOpen}
        {owner}
        {campaign}
        {kind}
        bind:one
        onChange={reload}
      />
    {/if}

    {#if guardOpen}
      <AccessDialog
        bind:isOpen={guardOpen}
        mode="guard"
        title="New guard"
        description="A guard is a claim of this campaign. Only the people you give it read what hides behind it."
        confirmLabel="Make guard"
        pending={guardName.trim().length > 0}
        busy={guardBusy}
        error={guardError}
        onconfirm={makeGuard}
      >
        <Field id="guard-name" label="Name">
          <input id="guard-name" type="text" bind:value={guardName} disabled={guardBusy} />
        </Field>
        <Field id="guard-description" label="Description">
          <textarea id="guard-description" rows="3" bind:value={guardNote} disabled={guardBusy}></textarea>
        </Field>
      </AccessDialog>
    {/if}
  {/if}
</Shell>

<style>
  .page-ground {
    position: absolute;
    inset: 0;
    background: var(--ground);
  }

  .page-band-grid {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: start;
    gap: var(--space-6);
    min-width: 0;
  }

  .page-band-grid-bare {
    grid-template-columns: minmax(0, 1fr);
  }

  .page-side {
    display: grid;
    gap: var(--space-3);
    width: calc(var(--space-8) * 3.5);
    max-width: 100%;
    min-width: 0;
  }

  .page-band-main {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
  }

  .page-face {
    display: block;
    width: 100%;
    aspect-ratio: 1;
    padding: 0;
    overflow: hidden;
    border: none;
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    cursor: zoom-in;
    transition: transform var(--speed) var(--ease), opacity var(--speed) var(--ease);
  }

  .page-face:hover {
    opacity: 0.92;
  }

  .page-face:active {
    transform: scale(0.98);
  }

  .page-face-traced {
    aspect-ratio: 100 / 140;
    overflow: visible;
    border-radius: 0;
    background: none;
  }

  .page-face :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .page-gallery-fold {
    display: grid;
  }

  .page-gallery {
    --page-shot: var(--space-7);
    display: flex;
    gap: var(--space-2);
    overflow-x: auto;
    scroll-snap-type: x mandatory;
    scrollbar-width: thin;
  }

  .page-shot {
    flex: none;
    width: var(--page-shot);
    height: var(--page-shot);
    padding: 0;
    overflow: hidden;
    border: none;
    border-radius: var(--radius-md);
    background: var(--ground-raised);
    scroll-snap-align: start;
    cursor: zoom-in;
    opacity: 0.7;
    transition: opacity var(--speed) var(--ease);
  }

  .page-shot:hover,
  .page-shot-on {
    opacity: 1;
  }

  .page-shot-on {
    box-shadow: 0 0 0 var(--border-width) var(--metal);
  }

  .page-shot :global(img) {
    display: block;
    width: 100%;
    aspect-ratio: 1;
    object-fit: cover;
  }

  .page-name {
    margin: 0;
    min-width: 0;
  }

  .page-title-host {
    flex: 1;
    min-width: 0;
    padding: 0;
    border: none;
    border-radius: 0;
    background: none;
    color: var(--ink);
    caret-color: var(--metal);
  }

  .page-title-host:focus-visible,
  .page-lede-host:focus-visible {
    outline: none;
    box-shadow: none;
  }

  .page-lede-host {
    width: 100%;
    max-width: var(--size-read-max);
    padding: 0;
    border: none;
    border-radius: 0;
    background: none;
    font: inherit;
    color: var(--ink-dim);
    caret-color: var(--metal);
  }

  .page-head {
    display: grid;
    min-width: 0;
  }

  .page-part {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-4);
    max-width: var(--size-read-max);
    min-width: 0;
  }

  .page-part > dl:empty,
  .page-part:not(:has(dl > *, .page-tags, input)) {
    display: none;
  }

  .page-pick {
    display: none;
  }

  .page-fact-label {
    width: auto;
    color: var(--ink-dim);
  }

  .page-fact-line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .page-fact-line input {
    flex: 1;
  }

  .page-tags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .page-write {
    --page-blocks: 0rem;
    display: grid;
    grid-template-columns: minmax(0, 1fr) var(--page-blocks);
    align-items: stretch;
    min-width: 0;
    transition: grid-template-columns 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .page-write-blocks {
    --page-blocks: calc(var(--space-8) * 3);
  }

  .page-body {
    display: flex;
    flex-direction: column;
    flex: 1;
    gap: var(--space-3);
    width: 100%;
    max-width: var(--size-read-max);
    min-width: 0;
    min-height: 0;
  }

  .page-body:has(.page-write-blocks) {
    max-width: none;
  }

  .page-divide {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .page-divide-run {
    flex: 1;
    min-width: 0;
  }

  .page-kids {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .page-kid {
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .page-kid:hover {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
    color: var(--metal-bright);
  }

  .page-kid:active {
    transform: scale(0.98);
  }

  .page-kid:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .page-acts-row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .page-word {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ember);
  }

  .page-drop {
    display: grid;
    gap: var(--space-4);
  }

  .page-drop-lede {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .page-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }

  @container (max-width: 40rem) {
    .page-band-grid {
      grid-template-columns: minmax(0, 1fr);
    }

    .page-side {
      width: 100%;
    }

    .page-face {
      aspect-ratio: 3 / 2;
    }
  }
</style>
