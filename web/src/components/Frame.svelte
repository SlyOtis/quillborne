<script lang="ts">
  import { flushSync, setContext, tick, type Snippet } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import { getCampaignsQuery, getCharactersQuery, getProfiles } from '$lib/api'
  import type { Profile } from '$lib/api/types'
import { user, userProfile } from '$lib/stores/auth.store'
import { campaignPresence, currentCampaignId, getCampaignPresence, putChatCampaign } from '$lib/stores/campaign.store'
import { currentCharacterId } from '$lib/stores/character.store'
  import { anyDialogOpen, uiStore, menuOpen, menuView, chatOpen, shell, isSearchDialogOpen } from '$lib/stores/ui.store'
  import { getRouteCrumbs, putQuery, query } from '$lib/navigation'
  import { getClock, playNext, playPrev, playing, progress, seekSong, toggleSong, track } from '$lib/music'
  import Crest from '$components/ui/Crest.svelte'
  import Sigil from '$components/ui/Sigil.svelte'
  import Sidebar from '$components/ui/Sidebar.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import Loader from '$components/ui/Loader.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Presence, { type PresenceUser } from '$components/ui/Presence.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'
import Toast from '$components/ui/Toast.svelte'
  import MenuPanel from '$components/MenuPanel.svelte'
  import SongImportDialog from '$components/music/SongImportDialog.svelte'
  import Chat from '$chat/Chat.svelte'

  const campaignList = getCampaignsQuery()
  const characterList = getCharactersQuery()

  $effect(() => putChatCampaign(campaignList.data.value))

  const { children }: { children?: Snippet } = $props()

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  let importOpen = $state(false)
  let importTo = $state('')
  let dropped = $state<File[]>([])

  function openImport(campaignId: string, files: File[] = []) {
    importTo = campaignId
    dropped = files
    importOpen = true
  }

  const character = $derived(characterList.data.value.find((one) => one.id === ($currentCharacterId ?? $userProfile?.preferences?.active_characters?.[$currentCampaignId ?? campaignList.data.value[0]?.id ?? ''] ?? $userProfile?.preferences?.recent_characters?.[0])) ?? null)
  const campaign = $derived(campaignList.data.value.find((one) => one.id === ($currentCampaignId ?? character?.owner_id)) ?? campaignList.data.value[0] ?? null)
  const onSheet = $derived(Boolean(character) && $resolvedRoute.path === `/main/character/${character?.id}`)
  const atHome = $derived($resolvedRoute.path === '/main')
  const docked = $derived(Boolean($shell.side) && $query.get('side') !== null)

  function toggleChat() {
    if (!docked) return uiStore.toggleChat()
    putQuery({ side: null })
    if (!$chatOpen) uiStore.toggleChat()
  }
  const trail = $derived([
    ...getRouteCrumbs($resolvedRoute.path, campaignList.data.value).map((one) => ({ key: `route:${one.id}:${one.title}`, title: one.title, go: one.id ? () => navigate(one.id) : undefined })),
    ...($shell.crumbs ?? [])
      .filter((one) => one.title.trim())
      .map((one) => ({ key: `page:${one.id}:${one.title}`, title: one.title, go: $shell.oncrumb ? () => $shell.oncrumb?.(one.id) : undefined }))
  ])
  const searchKey = navigator.userAgent.includes('Mac') ? 'Cmd K' : 'Ctrl K'
  const seats = $derived(campaign ? [campaign.dm_id, ...campaign.player_ids.filter((id) => id !== campaign.dm_id)] : [])
  let profiles = $state<Record<string, Profile>>({})
  const campaignId = $derived(campaign?.id)
  const online = $derived(campaignId ? $campaignPresence[campaignId] : undefined)
  const members = $derived<PresenceUser[]>(
    seats.map((id) => ({
      id,
      name: profiles[id]?.display_name || profiles[id]?.email || 'A player',
      image: profiles[id]?.photo_url || undefined,
      self: id === $user?.user_id,
      online: online ? online.includes(id) : undefined
    }))
  )
  let canBack = $state(true)
  let canForward = $state(true)
  let toolsOpen = $state(false)
  let stackEl = $state<HTMLElement | null>(null)
  let shellEl = $state<HTMLElement | null>(null)
  let dropLeft = $state(0)
  const TIPPED = '.dnd-sigil[title], .dnd-picture-face[title], .figure-box[title], .worn-bond[title], .mark[title], .dnd-menu-opener[title], .dnd-chip[title], .dnd-dropdown-pick[title], .whose-word[title], .worn-name[title], .worn-row-press[title], .card-thumb[title], .imaging-face[title], .dnd-carried-part[title], .dnd-shell-handle[title], .dnd-shell-chip[title], .dnd-iconbtn[title], .dnd-button[title], .vitals-cell[title], .dnd-pagetab-item[title], .user-state[title], .user-link[title], .marks[title], .dnd-term[title], .spell-school[title], .spell-label[title], .worn-items[title], .row-text[title], .card-bond[title], .dnd-when[title], .mar-be-guard[title], .dnd-uses-source[title], .dnd-features-recover-fig[title], .dnd-features-book[title]'
  let tipEl = $state<HTMLElement | null>(null)
  let tipFor: Element | null = null
  let tipText = $state('')
  let tipBelow = $state(false)
  let tipX = $state(0)
  let tipY = $state(0)
  let tipShift = $state(0)

  $effect(() => {
    $resolvedRoute.path
    toolsOpen = false
    hideTip()
  })

  $effect(() => {
    if (!campaignId) return
    return getCampaignPresence(campaignId)
  })

  $effect(() => {
    const ids = seats
    if (ids.length === 0) return
    void getProfiles(ids)
      .then((held) => {
        profiles = Object.fromEntries(held.map((one) => [one.user_id, one]))
      })
      .catch(() => {})
  })

  $effect(() => {
    if (!('navigation' in window)) return
    const read = () => {
      canBack = navigation.canGoBack
      canForward = navigation.canGoForward
    }
    read()
    navigation.addEventListener('currententrychange', read)
    return () => navigation.removeEventListener('currententrychange', read)
  })

  function openCharacter() {
    if (!character) {
      navigate('/main/create/character')
      return
    }
    if (onSheet && $shell.tools) {
      dropLeft = stackEl && shellEl ? stackEl.getBoundingClientRect().left - shellEl.getBoundingClientRect().left : 0
      toolsOpen = !toolsOpen
      return
    }
    navigate(`/main/character/${character.id}`)
  }
  let scroller = $state<HTMLDivElement | null>(null)
  let path = ''
  let arrived = $state(false)

  $effect(() => {
    const next = $resolvedRoute.path
    if (next === path) return
    path = next
    arrived = false
    void tick().then(() => (arrived = true))
    if (location.hash) return
    void tick().then(() => scroller?.scrollTo({ top: 0 }))
  })

  let watch: MutationObserver | null = null

  function land(found: HTMLElement) {
    requestAnimationFrame(() => found.scrollIntoView({ behavior: 'smooth', block: 'start' }))
  }

  function reach() {
    watch?.disconnect()
    watch = null
    const mark = decodeURIComponent(location.hash.slice(1))
    const box = scroller
    if (!mark || !box) return
    const found = document.getElementById(mark)
    if (found) {
      land(found)
      return
    }
    const held = new MutationObserver(() => {
      const late = document.getElementById(mark)
      if (!late) return
      held.disconnect()
      land(late)
    })
    held.observe(box, { childList: true, subtree: true })
    watch = held
  }

  $effect(() => {
    $resolvedRoute
    reach()
    return () => watch?.disconnect()
  })

  function press(event: PointerEvent) {
    hideTip()
    if (!toolsOpen) return
    const target = event.target as Element | null
    if (target?.closest('.dnd-shell-drop') || target?.closest('.dnd-shell-chip-round')) return
    toolsOpen = false
  }

  function isCut(node: Element) {
    const look = getComputedStyle(node)
    if (look.textOverflow === 'ellipsis' && node.scrollWidth > node.clientWidth + 1) return true
    return look.webkitLineClamp !== 'none' && look.webkitLineClamp !== '' && node.scrollHeight > node.clientHeight + 1
  }

  function getCut(start: Element, inside: boolean): Element | null {
    for (let at: Element | null = start, depth = 0; at && at !== document.body && depth < 5; at = at.parentElement, depth += 1) {
      if (isCut(at)) return at
    }
    return inside ? [...start.querySelectorAll('*')].find(isCut) ?? null : null
  }

  function showTip(event: Event) {
    const start = event.target instanceof Element ? event.target : null
    const titled = start?.closest(TIPPED) ?? null
    const cut = titled || !start ? null : getCut(start, event.type === 'focusin')
    const held = titled ?? cut
    const text = titled ? titled.getAttribute('title') : cut?.textContent?.trim()
    if (!tipEl || !held || !text || held === tipFor) return
    if (event.type === 'focusin' && !start?.matches(':focus-visible')) return
    const at = held.getBoundingClientRect()
    tipFor = held
    tipText = text
    tipBelow = false
    tipShift = 0
    tipX = at.left + at.width / 2
    tipY = at.top
    flushSync()
    tipEl.togglePopover(true)
    let tip = tipEl.getBoundingClientRect()
    if (tip.top < 0) {
      tipBelow = true
      tipY = at.bottom
      flushSync()
      tip = tipEl.getBoundingClientRect()
    }
    tipShift = Math.max(0, -tip.left) + Math.min(0, window.innerWidth - tip.right)
  }

  function leaveTip(event: FocusEvent | PointerEvent) {
    if (!tipFor || !(event.target instanceof Node) || !(tipFor.contains(event.target) || event.target.contains(tipFor))) return
    if (event.relatedTarget instanceof Node && (tipFor.contains(event.relatedTarget) || event.relatedTarget.contains(tipFor))) return
    hideTip()
  }

  function hideTip() {
    tipFor = null
    tipEl?.togglePopover(false)
  }

  function stepDrawers(event: KeyboardEvent) {
    if (event.defaultPrevented || !event.shiftKey || !(event.metaKey || event.ctrlKey) || !$shell.drawers) return

    if (event.key.toLowerCase() === 'c') {
      event.preventDefault()
      uiStore.toggleChat()
      return
    }

    if (event.key.toLowerCase() !== 's') return

    event.preventDefault()
    uiStore.cycleDrawers()
  }
</script>

<svelte:window
  onkeydown={stepDrawers}
  onhashchange={reach}
  onpointerdown={press}
  onpointerover={showTip}
  onpointerout={leaveTip}
  onfocusin={showTip}
  onfocusout={leaveTip}
  onscrollcapture={hideTip}
/>

<main
  class="dnd-shell"
  bind:this={shellEl}
  class:dnd-shell-menu-open={$shell.drawers && $menuOpen}
  class:dnd-shell-chat-open={$shell.drawers && ($chatOpen || docked)}
>
  <header class="dnd-shell-bar">
    <span class="dnd-shell-handle dnd-shell-handle-start">
      {#if $shell.drawers}
        <Sigil title="Toggle the menu" active={$menuOpen} onclick={uiStore.toggleMenu}>
          <Glyph name="menu" />
        </Sigil>
      {/if}
      <button type="button" class="dnd-shell-handle dnd-shell-crest" class:dnd-shell-crest-on={atHome} title="Home" aria-current={atHome ? 'page' : undefined} onclick={() => navigate('/main')}>
        <Crest />
      </button>
      <Sigil title="Back" disabled={!canBack} onclick={() => history.back()}>
        <Glyph name="back" />
      </Sigil>
      <Sigil title="Forward" disabled={!canForward} onclick={() => history.forward()}>
        <Glyph name="forward" />
      </Sigil>
    </span>

    {#if $shell.title}
      <nav class="dnd-shell-trail" aria-label="Where you are">
        {#each trail as step (step.key)}
          {#if step.go}
            <button type="button" class="dnd-shell-crumb" onclick={step.go}>{step.title}</button>
          {:else}
            <span class="dnd-shell-crumb">{step.title}</span>
          {/if}
          <span class="dnd-shell-crumb-mark" aria-hidden="true">/</span>
        {/each}
        <span class="dnd-shell-crumb dnd-shell-crumb-here" aria-current="page">{$shell.title}</span>
        {#if $shell.onshare}
          <IconBtn title="Share" onclick={() => $shell.onshare?.()}><Glyph name="share" /></IconBtn>
        {/if}
      </nav>
    {/if}

    {#if $shell.nav}
      <nav class="dnd-shell-nav" aria-label="Page">{@render $shell.nav()}</nav>
    {/if}

    <span class="dnd-shell-run" aria-hidden="true"></span>

    {#if campaign}
      <Presence users={members} onclick={(one) => navigate(`/main/player/${one.id}`)} />
    {/if}

    <span class="dnd-shell-stack" bind:this={stackEl}>
      <button type="button" class="dnd-shell-chip dnd-shell-chip-round" title={character ? (onSheet ? "Open the sheet's tools" : `Open ${character.metadata.name}`) : 'Forge a character'} aria-expanded={onSheet ? toolsOpen : undefined} onclick={openCharacter}>
        <span class="dnd-shell-chip-face">
          {#if character?.character?.info?.imageUrl}
            <StoredImage src={character.character.info.imageUrl} alt="" />
          {:else if character}
            <span class="dnd-shell-chip-initial">{character.metadata.name.charAt(0).toUpperCase()}</span>
          {:else}
            <span class="dnd-shell-chip-initial"><Glyph name="character" /></span>
          {/if}
        </span>
        <span class="dnd-shell-chip-lines">
          <span class="dnd-shell-chip-head">
            <span class="dnd-shell-chip-name">{character?.metadata.name ?? 'No character chosen'}</span>
            {#if character}<span class="dnd-shell-chip-level">Lvl {character.metadata.level}</span>{/if}
          </span>
          <span class="dnd-shell-chip-mail">{character ? `${character.metadata.race} ${character.metadata.class}` : 'Character'}</span>
        </span>
      </button>
      <button type="button" class="dnd-shell-chip" title={campaign ? `Open ${campaign.name}` : 'Raise a campaign'} onclick={() => navigate(campaign ? `/main/campaign/${campaign.id}` : '/main/create/campaign')}>
        <span class="dnd-shell-chip-face">
          {#if campaign}
            <span class="dnd-shell-chip-initial">{campaign.name.charAt(0).toUpperCase()}</span>
          {:else}
            <span class="dnd-shell-chip-initial"><Glyph name="campaign" /></span>
          {/if}
        </span>
        <span class="dnd-shell-chip-lines">
          <span class="dnd-shell-chip-name">{campaign?.name ?? 'No campaign'}</span>
          <span class="dnd-shell-chip-mail">Campaign</span>
        </span>
      </button>

    </span>

    <span class="dnd-shell-handle">
      <Sigil title="Search {searchKey}" active={$isSearchDialogOpen} onclick={uiStore.toggleSearchDialog}>
        <Glyph name="search" />
      </Sigil>
    </span>

    {#if $shell.drawers}
      <span class="dnd-shell-handle">
        <Sigil title="Toggle the chat" active={$chatOpen && !docked} onclick={toggleChat}>
          <Glyph name="chat" />
        </Sigil>
      </span>
    {/if}
  </header>

  <div
    class="dnd-shell-tip"
    class:dnd-shell-tip-below={tipBelow}
    role="tooltip"
    popover="manual"
    bind:this={tipEl}
    style:--tip-x="{tipX}px"
    style:--tip-y="{tipY}px"
    style:--tip-shift="{tipShift}px"
  >{tipText}</div>

  {#if toolsOpen && $shell.tools}
    <div class="dnd-shell-drop" role="group" aria-label="The sheet's tools" style:--shell-drop-left="{dropLeft}px">{@render $shell.tools()}</div>
  {/if}

  {#if $track}
    <div class="dnd-shell-player" aria-label="Now playing">
      <span class="dnd-shell-player-acts">
        <IconBtn title="Previous" onclick={() => void playPrev()}>
          <Glyph name="prev" />
        </IconBtn>
        <IconBtn title={$playing ? 'Pause' : 'Play'} tone="ember" onclick={toggleSong}>
          <Glyph name={$playing ? 'pause' : 'play'} />
        </IconBtn>
        <IconBtn title="Next" onclick={() => void playNext()}>
          <Glyph name="next" />
        </IconBtn>
      </span>
      <span class="dnd-shell-player-lines">
        <span class="dnd-shell-player-name">{$track.title}</span>
        <input
          class="dnd-shell-player-seek"
          type="range"
          min="0"
          max={$progress.length || 0}
          step="0.5"
          value={$progress.at}
          aria-label="Seek"
          oninput={(event) => seekSong(Number(event.currentTarget.value))}
        />
        <span class="dnd-shell-player-time">{getClock($progress.at)} / {getClock($progress.length)}</span>
      </span>
      {#if $shell.drawers}
        <span class="dnd-shell-player-acts">
          <IconBtn title="Open the playlist" active={$menuOpen && $menuView === 'music'} onclick={uiStore.openMusic}>
            <Glyph name="music" />
          </IconBtn>
        </span>
      {/if}
    </div>
  {/if}

  <Sidebar side="start" open={$shell.drawers && $menuOpen} run="var(--size-menu-max)"><MenuPanel onimport={openImport} /></Sidebar>

  <div class="dnd-shell-content">
    {#if $shell.backdrop}
      <span class="dnd-shell-ground" aria-hidden="true">{@render $shell.backdrop()}</span>
    {/if}

    {#if $shell.loading}
      <div class="dnd-shell-loader"><Loader /></div>
    {/if}

    <div class="dnd-scroll dnd-shell-scroll dnd-shell-scroll-{$shell.width}" class:dnd-shell-scroll-flush={$shell.flush} class:dnd-shell-loading={$shell.loading} class:dnd-shell-arrived={arrived && !$shell.loading} inert={$shell.loading} bind:this={scroller}>
      {#if $shell.crown}
        <div class="dnd-shell-crown">{@render $shell.crown()}</div>
      {/if}

      {#if $shell.band}
        <div class="dnd-shell-band">{@render $shell.band()}</div>
      {/if}

      <div class="dnd-shell-hold" class:dnd-shell-hold-flush={$shell.flush}>
        {@render children?.()}
      </div>
    </div>
  </div>

  <Sidebar side="end" open={$shell.drawers && ($chatOpen || docked)} run="var(--size-chat-max)">{#if docked && $shell.side}{@render $shell.side()}{:else}<Chat />{/if}</Sidebar>
  <Toast />
  {#if importOpen}
    <SongImportDialog bind:isOpen={importOpen} campaignId={importTo} files={dropped} />
  {/if}
</main>

<style>
  .dnd-shell {
    position: relative;
    width: 100%;
    height: 100%;
    display: grid;
    grid-template-columns: var(--shell-menu) 1fr var(--shell-chat);
    grid-template-rows: var(--size-bar) 1fr;
    grid-template-areas:
      'topbar topbar topbar'
      'menu content chat';
    overflow: hidden;
    transition: grid-template-columns 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    background: var(--ground);
    --shell-menu: 0rem;
    --shell-chat: 0rem;
  }

  .dnd-shell-menu-open {
    --shell-menu: var(--size-menu-max);
  }

  .dnd-shell-chat-open {
    --shell-chat: var(--size-chat-max);
  }

  .dnd-shell-bar {
    position: relative;
    grid-area: topbar;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--size-bar);
    padding: 0 var(--space-4);
    background: var(--ground-raised);
    z-index: 20;
  }

  .dnd-shell-bar > :global(.dnd-presence) :global(.dnd-presence-item) {
    --presence-ring: var(--ground-raised);
  }

  .dnd-shell-handle {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: inherit;
  }

  .dnd-shell-handle-start {
    gap: var(--space-1);
  }

  .dnd-shell-handle-start > :global(.dnd-sigil),
  .dnd-shell-bar > .dnd-shell-handle > :global(.dnd-sigil) {
    --sigil-d: calc(var(--size-bar) * 0.75);
    background: none;
  }

  .dnd-shell-handle-start > :global(.dnd-sigil:hover:not(:disabled)),
  .dnd-shell-bar > .dnd-shell-handle > :global(.dnd-sigil:hover:not(:disabled)) {
    background: var(--ground-veil);
  }

  .dnd-shell-handle-start > :global(.dnd-sigil:not(.dnd-sigil-active)),
  .dnd-shell-bar > .dnd-shell-handle > :global(.dnd-sigil:not(.dnd-sigil-active)) {
    color: var(--ink-dim);
  }

  .dnd-shell-handle-start > :global(.dnd-sigil:not(.dnd-sigil-active):hover:not(:disabled)),
  .dnd-shell-bar > .dnd-shell-handle > :global(.dnd-sigil:not(.dnd-sigil-active):hover:not(:disabled)) {
    color: var(--ink);
  }

  button.dnd-shell-handle {
    justify-content: center;
    inline-size: 2.25rem;
    block-size: 2.25rem;
    margin-inline: var(--space-1);
    cursor: pointer;
    transition: transform var(--speed) var(--ease);
  }

  button.dnd-shell-handle:active {
    transform: scale(0.98);
  }

  button.dnd-shell-handle:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-shell-handle > :global(.dnd-crest) {
    block-size: 1.6rem;
  }

  .dnd-shell-player {
    --player-seek: calc(var(--space-8) * 2);
    --player-name: calc(var(--space-8) * 2.5);
    grid-area: topbar;
    justify-self: end;
    align-self: center;
    z-index: 21;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    height: calc(var(--size-bar) - var(--space-4));
    margin-inline-end: calc(50% + var(--size-bar) * 0.75);
    padding: 0 var(--space-3);
    background: none;
  }

  .dnd-shell-player-acts {
    display: flex;
    flex: none;
    align-items: center;
    height: var(--space-6);
  }

  .dnd-shell-player-lines {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      'name time'
      'seek seek';
    align-items: center;
    column-gap: var(--space-3);
    min-width: 0;
  }

  .dnd-shell-player-name {
    grid-area: name;
    max-width: var(--player-name);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-shell-player-time {
    grid-area: time;
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
    white-space: nowrap;
  }

  .dnd-shell-player-seek {
    grid-area: seek;
    width: 100%;
    min-width: var(--player-seek);
    height: var(--space-2);
    margin: 0;
    accent-color: var(--metal);
    cursor: pointer;
  }

  .dnd-shell-drop {
    position: absolute;
    inset-block-start: var(--size-bar);
    inset-inline-start: var(--shell-drop-left);
    z-index: 19;
    transform-origin: top center;
    animation: drop-roll 180ms var(--ease);
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: var(--space-1);
    min-inline-size: calc(var(--space-8) * 3);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    box-shadow: var(--shadow-float);
  }

  @keyframes drop-roll {
    from {
      opacity: 0;
      translate: 0 calc(var(--space-1) * -1);
    }
  }

  .dnd-shell-drop > :global(*) {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding-block: var(--space-1);
  }

  .dnd-shell-trail {
    display: flex;
    flex: 0 1 auto;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    overflow: hidden;
    padding-inline-start: var(--space-2);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    white-space: nowrap;
  }

  .dnd-shell-crumb {
    flex: 0 1000 auto;
    min-width: 1.5em;
    overflow: hidden;
    text-overflow: ellipsis;
    padding: 0;
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font: inherit;
    color: var(--ink-faint);
  }

  .dnd-shell-crumb:first-child,
  .dnd-shell-crumb-here {
    flex-shrink: 1;
    min-width: 3em;
  }

  button.dnd-shell-crumb {
    cursor: pointer;
    color: var(--ink-dim);
    transition: color var(--speed) var(--ease);
  }

  button.dnd-shell-crumb:hover {
    color: var(--metal-bright);
  }

  button.dnd-shell-crumb:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-shell-crumb-here {
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-shell-crumb-mark {
    flex: none;
    color: var(--ink-faint);
  }

  .dnd-shell-nav {
    display: flex;
    flex: 20 1 0;
    min-width: 0;
    height: 100%;
    align-items: center;
    gap: var(--space-2);
    padding-inline-start: var(--space-3);
  }

  .dnd-shell-crest {
    position: relative;
    isolation: isolate;
  }

  .dnd-shell-crest > :global(.dnd-crest) {
    transition: filter var(--speed) var(--ease);
  }

  .dnd-shell-crest:hover > :global(.dnd-crest),
  .dnd-shell-crest-on > :global(.dnd-crest) {
    filter: drop-shadow(0 0 var(--space-1) color-mix(in srgb, var(--metal) 70%, transparent)) drop-shadow(0 0 var(--space-2) color-mix(in srgb, var(--metal) 35%, transparent));
  }

  .dnd-shell-run {
    flex: 1 1 0;
    min-width: var(--space-4);
  }

  .dnd-shell-stack {
    display: flex;
    flex: none;
    align-items: center;
    min-width: 0;
  }

  .dnd-shell-stack > .dnd-shell-chip-round {
    z-index: 0;
    margin-inline-end: calc((var(--chip-tail) + var(--space-4)) * -1);
    padding-inline-end: calc(var(--chip-tail) + var(--space-6));
  }

  .dnd-shell-stack > .dnd-shell-chip:last-child {
    z-index: 1;
    filter: drop-shadow(calc(var(--space-1) * -1) 0 var(--space-2) var(--shade));
  }

  .dnd-shell-chip {
    --chip-tail: 0.9em;
    --chip-plate: var(--ground-lift);
    --chip-face: calc(var(--size-face) + var(--space-2));
    --chip-line: color-mix(in srgb, var(--metal) 45%, transparent);
    --chip-cut: polygon(0 0, 100% 0, calc(100% - var(--chip-tail)) 50%, 100% 100%, 0 100%);
    position: relative;
    isolation: isolate;
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    max-width: var(--size-chip-max);
    padding: 0 calc(var(--chip-tail) + var(--space-3)) 0 0;
    border: none;
    background: none;
    color: inherit;
    cursor: pointer;
    text-align: start;
    transition: transform var(--speed) var(--ease);
  }

  .dnd-shell-chip::before {
    content: '';
    position: absolute;
    inset: 0 0 0 calc(var(--chip-face) / 2);
    z-index: -1;
    background: var(--chip-plate);
    clip-path: var(--chip-cut);
    transition: background-color var(--speed) var(--ease);
    pointer-events: none;
  }

  .dnd-shell-chip::after {
    content: '';
    position: absolute;
    inset: 0 0 0 calc(var(--chip-face) / 2);
    z-index: -1;
    background: var(--chip-line);
    clip-path: var(--chip-cut);
    -webkit-mask:
      var(--frame-notch) right center / var(--chip-tail) 100% no-repeat,
      linear-gradient(var(--ink), var(--ink)) left top / 100% var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left bottom / 100% var(--border-hair) no-repeat,
      linear-gradient(90deg, transparent, var(--ink) calc(var(--chip-face) / 2 + var(--space-2)) 70%, transparent) left 0 top calc(var(--border-hair) * 3) / calc(100% - var(--chip-tail)) var(--border-hair) no-repeat,
      linear-gradient(90deg, transparent, var(--ink) calc(var(--chip-face) / 2 + var(--space-2)) 70%, transparent) left 0 bottom calc(var(--border-hair) * 3) / calc(100% - var(--chip-tail)) var(--border-hair) no-repeat;
    mask:
      var(--frame-notch) right center / var(--chip-tail) 100% no-repeat,
      linear-gradient(var(--ink), var(--ink)) left top / 100% var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left bottom / 100% var(--border-hair) no-repeat,
      linear-gradient(90deg, transparent, var(--ink) calc(var(--chip-face) / 2 + var(--space-2)) 70%, transparent) left 0 top calc(var(--border-hair) * 3) / calc(100% - var(--chip-tail)) var(--border-hair) no-repeat,
      linear-gradient(90deg, transparent, var(--ink) calc(var(--chip-face) / 2 + var(--space-2)) 70%, transparent) left 0 bottom calc(var(--border-hair) * 3) / calc(100% - var(--chip-tail)) var(--border-hair) no-repeat;
    pointer-events: none;
  }

  .dnd-shell-chip:hover {
    --chip-plate: color-mix(in srgb, var(--ink) 9%, var(--ground-lift));
  }

  .dnd-shell-chip:active {
    transform: scale(0.98);
  }

  .dnd-shell-chip[aria-expanded='true'] {
    --chip-plate: color-mix(in srgb, var(--metal) 13%, var(--ground-lift));
  }

  .dnd-shell-chip:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .dnd-shell-chip-face {
    position: relative;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--chip-face);
    height: var(--chip-face);
    overflow: hidden;
    border-radius: var(--radius-pill);
    background: var(--ground-lift);
  }

  .dnd-shell-chip-face::after {
    content: '';
    position: absolute;
    inset: 0;
    border: var(--border-hair) solid var(--chip-line);
    border-radius: inherit;
    outline: var(--border-hair) solid color-mix(in srgb, var(--metal) 22%, transparent);
    outline-offset: calc(var(--border-hair) * -4);
    pointer-events: none;
  }

  .dnd-shell-chip-face :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-shell-chip-initial {
    display: flex;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    line-height: 1;
    color: var(--metal-bright);
  }

  .dnd-shell-chip-lines {
    display: flex;
    flex-direction: column;
    min-width: 0;
    line-height: 1.2;
  }

  .dnd-shell-chip-head {
    display: flex;
    align-items: baseline;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-shell-chip-level {
    flex: none;
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink-faint);
    white-space: nowrap;
  }

  .dnd-shell-chip-name {
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-shell-chip-mail {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    color: var(--ink-faint);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-shell-content {
    grid-area: content;
    position: relative;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    z-index: 11;
    container: shell / inline-size;
    background: var(--ground);
  }

  .dnd-shell-ground {
    position: absolute;
    inset: 0;
    z-index: 0;
    overflow: hidden;
    pointer-events: none;
  }

  .dnd-shell-crown {
    position: relative;
    width: 100%;
  }

  .dnd-shell-band {
    position: sticky;
    top: 0;
    z-index: 3;
    width: 100%;
    background: var(--ground);
  }

  .dnd-shell-scroll {
    --shell-hold-max: var(--size-page-max);
    --shell-hold-pad: clamp(var(--space-4), 3cqi, var(--space-7));
    position: relative;
    z-index: 2;
    flex: 1;
    min-height: 0;
    overflow-x: hidden;
    overscroll-behavior-x: none;
  }

  .dnd-shell-scroll-narrow {
    --shell-hold-max: 1040px;
  }

  .dnd-shell-scroll-wide {
    --shell-hold-max: 1200px;
  }

  .dnd-shell-hold {
    container: page / inline-size;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
    padding: clamp(var(--space-3), 3cqi, var(--space-4)) var(--shell-hold-pad) var(--space-8);
    max-width: min(100%, var(--shell-hold-max));
    margin: 0 auto;
  }

  .dnd-shell-crown ~ .dnd-shell-hold:not(.dnd-shell-hold-flush) {
    padding-block-start: var(--space-3);
  }

  .dnd-shell-loading {
    visibility: hidden;
  }

  .dnd-shell-loader {
    position: absolute;
    inset: 0;
    z-index: 1;
  }

  .dnd-shell-arrived {
    animation: dnd-shell-arrive 180ms ease-out backwards;
  }

  @keyframes dnd-shell-arrive {
    from {
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-shell-arrived,
    .dnd-shell-drop {
      animation: none;
    }

    .dnd-shell {
      transition: none;
    }
  }

  .dnd-shell-scroll-flush {
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .dnd-shell-hold-flush {
    flex: 1;
    min-height: 0;
    max-width: none;
    margin: 0;
    gap: 0;
    padding: 0;
  }

  .dnd-shell > :global(.dnd-sidebar-start) {
    grid-area: menu;
  }

  .dnd-shell > :global(.dnd-sidebar-end) {
    grid-area: chat;
  }

  .dnd-shell > :global(.dnd-sidebar) {
    border-block-start: var(--border-hair) solid color-mix(in srgb, var(--metal) 45%, transparent);
  }

  .dnd-shell-tip {
    position: fixed;
    inset: var(--tip-y) auto auto calc(var(--tip-x) + var(--tip-shift));
    margin: 0;
    width: max-content;
    padding: var(--space-1) var(--space-2);
    border: none;
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    box-shadow: var(--shadow-float);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 500;
    letter-spacing: normal;
    text-transform: none;
    white-space: nowrap;
    color: var(--ink);
    translate: -50% calc(-100% - var(--space-1));
    overflow: visible;
    pointer-events: none;
  }

  .dnd-shell-tip-below {
    translate: -50% var(--space-1);
  }

  @media (max-width: 1100px) {
    .dnd-shell-chip-lines {
      display: none;
    }

    .dnd-shell-chip {
      padding: 0 calc(var(--chip-tail) + var(--space-1)) 0 0;
    }
  }

  @media (max-width: 860px) {
    .dnd-shell-crumb:not(.dnd-shell-crumb-here),
    .dnd-shell-crumb-mark {
      display: none;
    }

    .dnd-shell-player-lines {
      display: none;
    }

    .dnd-shell-player {
      justify-self: center;
      margin-inline-end: 0;
    }

    .dnd-shell-nav {
      padding-inline-start: 0;
    }

    .dnd-shell-scroll {
      padding: var(--space-4) var(--space-4) var(--space-7);
    }

    .dnd-shell-menu-open,
    .dnd-shell-chat-open {
      --shell-menu: 0rem;
      --shell-chat: 0rem;
    }

    .dnd-shell > :global(.dnd-sidebar-start),
    .dnd-shell > :global(.dnd-sidebar-end) {
      position: fixed;
      inset-block: 0;
      z-index: 40;
      box-shadow: var(--shadow-lg);
      transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    }

    .dnd-shell > :global(.dnd-sidebar-start) {
      inset-inline-start: 0;
      width: min(var(--size-menu-max), 88vw);
    }

    .dnd-shell > :global(.dnd-sidebar-end) {
      inset-inline-end: 0;
      width: min(var(--size-chat-max), 92vw);
    }

    .dnd-shell > :global(.dnd-sidebar:not(.dnd-sidebar-open)) {
      box-shadow: none;
    }

    .dnd-shell > :global(.dnd-sidebar-start:not(.dnd-sidebar-open)) {
      transform: translateX(-100%);
    }

    .dnd-shell > :global(.dnd-sidebar-end:not(.dnd-sidebar-open)) {
      transform: translateX(100%);
    }
  }

  @media (max-width: 560px) {
    .dnd-shell-trail {
      display: none;
    }
  }

  @media (max-width: 560px) {
    .dnd-shell-bar {
      gap: var(--space-1);
      padding: 0 var(--space-2);
    }

    .dnd-shell-stack {
      gap: var(--space-1);
    }

    .dnd-shell-run {
      display: none;
    }

    .dnd-shell-chip {
      --chip-face: var(--size-face);
      --chip-tail: 0.7em;
    }

    .dnd-shell-handle > :global(.dnd-crest) {
      block-size: 1.35rem;
    }

    button.dnd-shell-handle {
      inline-size: 2rem;
      block-size: 2rem;
      margin-inline: 0;
    }

    .dnd-shell-bar > :global(.dnd-presence) :global(.dnd-presence-item) {
      inline-size: 1.75rem;
      block-size: 1.75rem;
    }
  }

  @media (max-width: 400px) {
    .dnd-shell-bar > :global(.dnd-presence) {
      display: none;
    }
  }

  @media (max-width: 560px) {
    .dnd-shell-nav {
      overflow: hidden;
    }
  }
</style>
