<script lang="ts">
  import { getAssetTab, getCampaign, getCampaignEncountersQuery, getCampaignEncountersQueryStream, getCampaignMaps, getProfiles, postFile, putCampaignEncounter, putProfilePreferences } from '$lib/api'
  import type { CampaignMap, Encounter, EncounterCombatant, MapMarker, UserPreferences } from '$lib/api/types'
  import { getCombatantOrder, getRunningEncounter } from "$lib/rules/monster";
  import {onDestroy, getContext} from "svelte";
  import {type ChatLog, type InputEdits, type LogItem, deleteChatLog, detectAction, getChatLog, getInputEdit, getRecallAt, getRollGroups, getRollMark, getRollStats, getSentLines, isOwnRoll, postChatMessage, postUIAction, putInputEdit, putSentLine, rollFormula} from "$lib/chat";
  import ChatItem from "./ChatItem.svelte";
  import { user, userProfile } from "$lib/stores/auth.store";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Glyph, { ACTION_GLYPHS, type GlyphName } from "$components/ui/Glyph.svelte";
  import { collapse } from "$lib/collapse";
  import { getAll, type Resource } from "$lib/resources";
  import { getMentionLink, getMentionTargets, getShownMaps, type MentionKind } from "$lib/blocks";
  import { MarBlockReader } from "@nimling/marblocks/svelte";
  import { navigate } from "sly-svelte-location-router";
  import Drawer from "$components/ui/Drawer.svelte";
  import StoredImage from "$components/ui/StoredImage.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Stat from "$components/ui/Stat.svelte";
  import Field from "$components/ui/Field.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import PillTabs, { type PillTab } from "$components/ui/PillTabs.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import { DICE_STYLES, DICE_THROWS, deleteRollView, getAuthor, getFormula, postTestThrow, putRollMode, ROLL_MODES, rollMode, rollHidden, rollTally, rollView, type DiceThrow, type RollMode } from "$lib/engine";
  import { chatOpen, uiStore } from "$lib/stores/ui.store";
  import { chatCampaignId } from "$lib/stores/campaign.store";
  import { putQuery, query } from "$lib/navigation";
  import Switch from "$components/ui/Switch.svelte";
  import { availableThemes, getTheme } from "$lib/dialogs/theme";

  const {unsubscribeChat, chatStore} = getChatLog()

  const dialogState = getContext<{isAnyDialogOpen: boolean, setDialogState: (isOpen: boolean) => void}>('dialogState');
  let isDialogOpen = $derived(dialogState?.isAnyDialogOpen || false);

  onDestroy(() => {
    unsubscribeChat()
  })

  let chatLog: ChatLog = $derived($chatStore)

  const DICE = [4, 6, 8, 10, 12, 20, 100]

  const PANES = ['stats', 'order', 'rolls'] as const
  const pane = $derived(PANES.find((one) => one === $query.get('chatPane')) ?? '')
  const tabs: PillTab[] = [
    { value: "stats", label: "Stats", glyph: "chartbar" },
    { value: "order", label: "Initiative", glyph: "sort" }
  ]
  const encounterRead = getCampaignEncountersQuery(() => (pane === 'order' ? ($chatCampaignId ?? '') : ''))
  const encounters = $derived<Encounter[]>(pane === 'order' && $chatCampaignId ? encounterRead.data.value : [])
  const fight = $derived(getRunningEncounter(encounters))
  const order = $derived(fight ? getCombatantOrder(fight.combatants) : [])
  const turn = $derived(fight?.is_active && order.length > 0 ? fight.turn % order.length : -1)
  let opened = $state<string[]>([])
  const shown = $derived($rollView.others ? chatLog : chatLog.filter((item) => item.type !== 'roll' || isOwnRoll(item.data, getAuthor().author_name)))
  const groups = $derived(getRollGroups(shown))
  const stats = $derived(getRollStats(chatLog, getAuthor().author_name))
  const figures = $derived([
    { label: 'Entries', value: stats.entries },
    { label: 'd20s', value: stats.d20s },
    { label: 'Average', value: stats.average },
    { label: 'Natural 20', value: stats.crits },
    { label: 'Natural 1', value: stats.fails },
    { label: 'Dealt', value: stats.dealt },
    { label: 'Healed', value: stats.healed },
    { label: 'Taken', value: $rollTally.taken },
    { label: 'Spells', value: $rollTally.spells },
    { label: 'Features', value: $rollTally.features }
  ])

  $effect(() => {
    const campaignId = $chatCampaignId
    if (pane === 'order' && campaignId) return getCampaignEncountersQueryStream(campaignId)
  })

  let joining = $state('')
  let joiningAt = $state(10)

  function putEncounter(held: Encounter, changes: Partial<Encounter>) {
    const campaignId = $chatCampaignId
    if (!campaignId) return
    putCampaignEncounter(campaignId, held.id, changes)
      .catch((err: unknown) => (stateError = err instanceof Error ? err.message : String(err)))
  }

  function putTurn(held: Encounter) {
    if (turn < 0) return putEncounter(held, { turn: 0, is_active: true })
    const next = turn + 1 >= order.length ? 0 : turn + 1
    putEncounter(held, next === 0 ? { turn: 0, round: held.round + 1, is_active: true } : { turn: next, is_active: true })
  }

  function deleteCombatant(held: Encounter, id: string) {
    const at = order.findIndex((one) => one.id === id)
    const left = order.filter((one) => one.id !== id)
    const moved = at < turn ? turn - 1 : turn
    putEncounter(held, { combatants: left, turn: left.length === 0 || moved >= left.length ? 0 : Math.max(0, moved) })
  }

  function postCombatant(held: Encounter) {
    const name = joining.trim()
    if (!name) return
    const one: EncounterCombatant = { id: crypto.randomUUID(), name, kind: 'npc', modifier: 0, initiative: Number(joiningAt) || 0, hit_points: 0, max_hit_points: 0, conditions: [], is_hit_points_known: false }
    putEncounter(held, { combatants: getCombatantOrder([...held.combatants, one]) })
    joining = ''
  }

  function openPane(next: (typeof PANES)[number]) {
    putQuery({ chatPane: pane === next ? null : next }, 'push')
  }

  function putOpened(key: string) {
    opened = opened.includes(key) ? opened.filter((one) => one !== key) : [...opened, key]
  }

  async function putPreferences(next: Partial<UserPreferences>) {
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, ...next } } : profile))
    await putProfilePreferences({ ...$userProfile?.preferences, ...next })
      .catch((err: unknown) => (stateError = err instanceof Error ? err.message : String(err)))
  }

  function rollDie(die: number, amount = 1, bonus = 0) {
    const mode = die === 20 && amount === 1 ? $rollMode : 'normal'
    if (die === 20 && amount === 1) rollMode.set($rollView.mode)
    rollFormula(`${amount}d${die}${bonus > 0 ? `+${bonus}` : bonus < 0 ? bonus : ''}${mode === 'advantage' ? 'adv' : mode === 'disadvantage' ? 'dis' : ''}`)
      .catch((err: unknown) => (stateError = err instanceof Error ? err.message : String(err)))
  }

  function rollTray(die: number, amount = 1, bonus = 0) {
    trayOpen = false
    rollDie(die, amount, bonus)
  }

  let trayOpen = $state(false)
  let ownAmount = $state(1)
  let ownDie = $state(20)
  let ownBonus = $state(0)

  let chatInput: string = $state("")
  let stateThinking = $state<string | undefined>(undefined)
  let stateError = $state<string | undefined>(undefined)
  let showHidden = $state<boolean>(false)
  let dmOf = $state<string | null>(null)

  const MODES: { id: RollMode, title: string, glyph: 'arrowup' | 'arrowdown' }[] = [
    { id: "advantage", title: "Every d20 with advantage, until changed", glyph: "arrowup" },
    { id: "disadvantage", title: "Every d20 with disadvantage, until changed", glyph: "arrowdown" }
  ]

  const themeName = $derived.by(() => {
    if (pane !== 'rolls' || isDialogOpen) return ''
    return availableThemes.find((one) => one.id === getTheme())?.name ?? ''
  })

  $effect(() => {
    const campaignId = $chatCampaignId
    dmOf = null
    members = []
    rollHidden.set(false)
    if (!campaignId) return
    getCampaign(campaignId).then(async (campaign) => {
      if ($chatCampaignId !== campaignId) return
      dmOf = campaign?.dm_id ?? null
      const found = campaign ? await getProfiles([campaign.dm_id, ...campaign.player_ids]) : []
      if ($chatCampaignId === campaignId) members = found.map((one) => ({ id: one.user_id, name: one.display_name || one.email || 'A player' }))
    })
  })

  let members = $state<{ id: string, name: string }[]>([])
  let composer = $state<HTMLTextAreaElement>()
  let caret = $state(0)
  let picking = $state(0)

  const asking = $derived(/(^|\s)([@#])([^@#\n]{0,30})$/.exec(chatInput.slice(0, caret)))

  let pages = $state<Resource[]>([])
  let maps = $state<CampaignMap[]>([])

  $effect(() => {
    const campaignId = $chatCampaignId
    pages = []
    maps = []
    if (!campaignId) return
    getAll({ at: 'campaign', id: campaignId }, 'entries').then((found) => {
      if ($chatCampaignId === campaignId) pages = found
    }, () => {})
    getCampaignMaps(campaignId).then((found) => {
      if ($chatCampaignId === campaignId) maps = found
    }, () => {})
  })

  const isDm = $derived(Boolean($user?.user_id) && dmOf === $user?.user_id)
  const shownMaps = $derived(getShownMaps(maps, isDm))
  const MENTION_GLYPHS: Record<MentionKind, GlyphName> = { page: 'scroll', map: 'map', pin: 'mappin' }

  const offers = $derived.by(() => {
    if (!asking) return []
    const words = asking[3].toLowerCase()
    if (asking[2] === '@') {
      return [
        ...members.filter((one) => one.name.toLowerCase().includes(words)).map((one) => ({ label: one.name, note: one.id === dmOf ? 'Dungeon master' : 'Player', glyph: 'user' as GlyphName, link: getMentionLink({ label: one.name, href: `#player:${one.id}` }) })),
        ...getMentionTargets(words, pages, shownMaps, ['page', 'pin']).map((one) => ({ label: one.label, note: one.note, glyph: MENTION_GLYPHS[one.kind], link: getMentionLink(one) }))
      ].slice(0, 10)
    }
    return [...chatLog].reverse().flatMap((item) => (item.type === 'roll' ? [item] : []))
      .filter((item) => item.data.text.toLowerCase().includes(words))
      .slice(0, 8)
      .map((item) => ({ label: item.data.text, note: `${item.data.author ?? ''} ${item.data.total}`.trim(), glyph: 'dice' as GlyphName, link: `[#${item.data.text}](#roll:${item.createdAt.getTime()})` }))
  })

  function readCaret() {
    caret = composer?.selectionStart ?? chatInput.length
    picking = 0
  }

  function putOffer(link: string) {
    if (!asking) return
    const start = caret - asking[0].length + asking[1].length
    edits = putInputEdit(edits, chatInput)
    chatInput = `${chatInput.slice(0, start)}${link} ${chatInput.slice(caret)}`
    typed = chatInput
    caret = start + link.length + 1
    requestAnimationFrame(() => composer?.setSelectionRange(caret, caret))
  }

  let detail = $state<{ kind: 'page'; page: Resource } | { kind: 'pin'; map: CampaignMap; pin: MapMarker } | null>(null)
  let detailOpen = $state(false)
  const detailName = $derived(detail?.kind === 'page' ? detail.page.title || 'Untitled' : detail?.kind === 'pin' ? detail.pin.title : '')

  function openDetail() {
    if (!detail) return
    detailOpen = false
    navigate(detail.kind === 'page' ? `/main/campaign/${$chatCampaignId}/entries/${detail.page.id}` : `/main/campaign/${$chatCampaignId}?tab=maps&map=${detail.map.id}&pin=${detail.pin.id}`)
  }

  function showReference(event: MouseEvent) {
    const link = (event.target as HTMLElement).closest<HTMLAnchorElement>('a[href^="#roll:"], a[href^="#player:"], a[href^="#page:"], a[href^="#pin:"]')
    if (!link) return
    event.preventDefault()
    const [kind, ...ids] = (link.getAttribute('href') ?? '').slice(1).split(':')
    if (kind === 'page') {
      const page = pages.find((one) => one.id === ids[0])
      if (!page) return
      detail = { kind: 'page', page }
      detailOpen = true
      return
    }
    if (kind === 'pin') {
      const map = shownMaps.find((one) => one.id === ids[0])
      const pin = map?.markers.find((one) => one.id === ids[1])
      if (!map || !pin) return
      detail = { kind: 'pin', map, pin }
      detailOpen = true
      return
    }
    if (kind !== 'roll' || !ids[0]) return
    const found = scroller?.querySelector<HTMLElement>(`[data-at="${ids[0]}"]`)
    if (!found) return
    found.scrollIntoView({ block: 'center', behavior: 'smooth' })
    found.classList.remove('dnd-flash')
    void found.offsetWidth
    found.classList.add('dnd-flash')
  }

  $effect(() => {
    const held = scroller
    held?.addEventListener('click', showReference)
    return () => held?.removeEventListener('click', showReference)
  })

  let scroller = $state<HTMLElement | null>(null)
  

  $effect(() => {
    chatLog.length || stateThinking?.length || stateError?.length || showHidden;
    scroller?.scrollTo(0, scroller.scrollHeight)
  })

  let seen = Date.now()

  $effect(() => {
    const fresh = chatLog.filter((item) => item.createdAt.getTime() > seen)
    if (!fresh.length) return
    seen = Math.max(...fresh.map((item) => item.createdAt.getTime()))
    if ($rollView.follow && !$chatOpen) uiStore.openChat()
    if (!$rollView.others) return
    const me = getAuthor().author_name
    fresh.forEach((item) => {
      if (item.type === 'roll' && !isOwnRoll(item.data, me)) postOtherThrow(item.data)
    })
  })

  function postOtherThrow(roll: Extract<LogItem, { type: 'roll' }>['data']) {
    const values = (roll.details ?? '').split(',').map(Number).filter((value) => Number.isFinite(value) && value > 0)
    const dice = getFormula(roll.formula ?? '')?.terms.flatMap((term) => ('die' in term ? [term] : [])) ?? []
    let at = 0
    const groups = dice.map((term) => {
      const rolls = values.slice(at, at + term.amount)
      at += term.amount
      return { die: term.die, rolls }
    })
    if (!groups.length) return
    void import('$lib/dice').then(({ postThrow }) => postThrow(groups, $rollView.dice, $rollView.throwing, `${roll.author}: ${roll.text}, ${roll.total}`))
  }

  const lastRoll = $derived([...chatLog].reverse().find((item) => item.type === 'roll' && isOwnRoll(item.data, getAuthor().author_name)))



  let sent = $state<string[]>([])
  let recallAt = $state(0)
  let draft = ''
  let edits = $state<InputEdits>({ past: [], future: [] })
  let typed = ''

  $effect(() => {
    const lines = getSentLines($user?.user_id ?? '')
    sent = lines
    recallAt = lines.length
  })

  function putTyped() {
    edits = putInputEdit(edits, typed)
    typed = chatInput
  }

  function putInput(text: string, recorded: boolean) {
    if (recorded) edits = putInputEdit(edits, chatInput)
    chatInput = text
    typed = text
    requestAnimationFrame(() => composer?.setSelectionRange(text.length, text.length))
  }

  function putRecall(by: -1 | 1): boolean {
    const next = getRecallAt(sent.length, recallAt, by)
    if (next === recallAt) return false
    if (recallAt === sent.length) draft = chatInput
    recallAt = next
    putInput(next === sent.length ? draft : sent[next], true)
    return true
  }

  function putEdit(back: boolean) {
    const stepped = getInputEdit(edits, chatInput, back)
    if (!stepped) return
    edits = stepped.edits
    putInput(stepped.text, false)
  }

  function onKeyDown(e: KeyboardEvent) {
    if (offers.length) {
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault()
        picking = (picking + (e.key === 'ArrowDown' ? 1 : -1) + offers.length) % offers.length
        return
      }
      if (e.key === 'Enter' || e.key === 'Tab') {
        e.preventDefault()
        putOffer(offers[picking].link)
        return
      }
      if (e.key === 'Escape') {
        e.preventDefault()
        caret = 0
        return
      }
    }
    const chord = e.metaKey || e.ctrlKey
    if (chord && (e.key === 'z' || e.key === 'Z' || e.key === 'y')) {
      e.preventDefault()
      putEdit(e.key === 'z' && !e.shiftKey)
      return
    }
    const start = composer?.selectionStart ?? 0
    const end = composer?.selectionEnd ?? 0
    if (e.key === 'ArrowUp' && !chatInput.slice(0, start).includes('\n') && putRecall(-1)) {
      e.preventDefault()
      return
    }
    if (e.key === 'ArrowDown' && !chatInput.slice(end).includes('\n') && putRecall(1)) {
      e.preventDefault()
      return
    }
    if (e.key === 'Enter' && !e.shiftKey) {
      onSend(e)
    }
  }

  function onSend(e: Event) {
    e.preventDefault()
    e.stopPropagation()

    if (!chatInput.trim().length) {
      return
    }

    sent = putSentLine($user?.user_id ?? '', chatInput)
    recallAt = sent.length
    draft = ''
    edits = { past: [], future: [] }
    stateError = undefined
    stateThinking = "Thinking about it"
    detectAction(chatInput).then(() => stateThinking = undefined).catch((err: any) => {
      stateThinking = undefined
      stateError = err.message || 'An error occurred'
    })
    chatInput = ''
    typed = ''
  }

  let picture = $state<HTMLInputElement>()

  async function postPicture(event: Event) {
    const target = event.currentTarget as HTMLInputElement
    const file = target.files?.[0]
    target.value = ''
    if (!file) return
    const caption = chatInput.trim()
    stateError = undefined
    stateThinking = "Sending the image"
    try {
      const campaignId = $chatCampaignId
      const asset = await postFile(file, campaignId ? { kind: 'campaignFile', campaignId } : { kind: 'user' })
      postChatMessage('', `![${caption || file.name}](${asset.url})${caption ? `\n\n${caption}` : ''}`)
      chatInput = ''
      typed = ''
    } catch (err) {
      stateError = err instanceof Error ? err.message : String(err)
    } finally {
      stateThinking = undefined
    }
  }

</script>

<div class="root" class:disabled={isDialogOpen}>
    <div class="inner">
        <div class="head">
            <PillTabs value={pane === 'rolls' ? '' : pane} options={tabs} name="chat" onchange={(next) => openPane(next as 'stats' | 'order')} />
            <span class="head-acts">
                <IconBtn title="How rolls are shown" tone="ink" active={pane === 'rolls'} expanded={pane === 'rolls'} onclick={() => openPane('rolls')}>
                    <Glyph name={ACTION_GLYPHS.settings} />
                </IconBtn>
                <span class="chat-close"><IconBtn title="Close the chat" onclick={uiStore.toggleChat}><Glyph name="close" /></IconBtn></span>
            </span>
        </div>
        {#if pane === 'stats'}
            <div class="pane pane-stats" role="tabpanel" id="chat-panel-stats" aria-labelledby="chat-tab-stats">
                {#each figures as figure (figure.label)}
                    <Stat label={figure.label} value={figure.value} />
                {/each}
            </div>
        {:else if pane === 'order'}
            <div class="pane pane-order" role="tabpanel" id="chat-panel-order" aria-labelledby="chat-tab-order">
                {#if fight}
                    <div class="order-head">
                        <b>{fight.title}</b>
                        <span>Round {fight.round}</span>
                        {#if isDm}
                            <span class="order-acts">
                                <IconBtn title="Next turn" tone="ink" disabled={order.length === 0} onclick={() => putTurn(fight)}>
                                    <Glyph name="next" />
                                </IconBtn>
                                <IconBtn title="Clear the order" tone="bane" disabled={order.length === 0} onclick={() => putEncounter(fight, { combatants: [], turn: 0, round: 1, is_active: false })}>
                                    <Glyph name={ACTION_GLYPHS.remove} />
                                </IconBtn>
                            </span>
                        {/if}
                    </div>
                    <ol class="order">
                        {#each order as one, at (one.id)}
                            <li class="order-row" class:order-row-on={at === turn} aria-current={at === turn ? 'step' : undefined}>
                                <b class="order-figure">{one.initiative}</b>
                                <span class="order-name">{one.name}</span>
                                {#if isDm}
                                    <Menu label="Actions for {one.name}" glyph="morevert" groups={[{ title: one.name, items: [{ value: 'remove', label: 'Take out of the order' }] }]} onpick={() => deleteCombatant(fight, one.id)} />
                                {/if}
                            </li>
                        {/each}
                    </ol>
                    {#if isDm}
                        <form class="order-add" onsubmit={(event) => { event.preventDefault(); postCombatant(fight) }}>
                            <Field label="Name" id="chat-order-name">
                                <input id="chat-order-name" type="text" maxlength="30" bind:value={joining} placeholder="Name" />
                            </Field>
                            <Field label="Initiative" id="chat-order-initiative">
                                <input id="chat-order-initiative" type="number" bind:value={joiningAt} />
                            </Field>
                            <IconBtn title="Add to the order" tone="ink" disabled={!joining.trim()} onclick={() => postCombatant(fight)}>
                                <Glyph name={ACTION_GLYPHS.add} />
                            </IconBtn>
                        </form>
                    {/if}
                {:else}
                    <p class="order-none">{$chatCampaignId ? 'No fight is running at this table.' : 'Open a campaign to follow its fight.'}</p>
                {/if}
            </div>
        {:else if pane === 'rolls'}
            <div class="pane pane-rolls" role="group" aria-label="How rolls are shown">
                <div class="set-part">
                <header class="set-head">
                    <h3 class="dnd-heading">Rolls</h3>
                </header>
                {@render switchRow('Formula and dice', 'The formula and each die under a roll', $rollView.detail === 'full', (next) => rollView.update((view) => ({ ...view, detail: next ? 'full' : 'compact' })))}
                {@render switchRow('Group actions', 'A run of rolls folds behind its latest', $rollView.grouped, (next) => rollView.update((view) => ({ ...view, grouped: next })))}
                {@render switchRow('Dice from others', 'The rolls of the rest of the table', $rollView.others, (next) => rollView.update((view) => ({ ...view, others: next })))}
                {@render switchRow('Labels', 'Damage and roll words over the page', $rollView.labels, (next) => rollView.update((view) => ({ ...view, labels: next })))}
                {@render switchRow('Times', 'When each roll and message came', $rollView.times, (next) => rollView.update((view) => ({ ...view, times: next })))}
                {@render switchRow('Open on a new entry', 'The drawer opens when a roll or message arrives', $rollView.follow, (next) => rollView.update((view) => ({ ...view, follow: next })))}
                {@render switchRow('Hidden entries', 'Show the entries kept hidden from the table', showHidden, (next) => (showHidden = next))}
                </div>
                <div class="set-part">
                <header class="set-head">
                    <h3 class="dnd-heading">Rolling</h3>
                </header>
                <div class="dnd-setting">
                    <span class="dnd-setting-title">Every d20</span><span class="dnd-setting-hint">The way a d20 rolls unless the tray says otherwise</span>
                    <div class="dnd-setting-control">
                        <ToggleGroup label="Every d20">
                            {#each ROLL_MODES as one (one.id)}
                                <IconBtn title={one.title} active={$rollView.mode === one.id} onclick={() => putRollMode(one.id)}>
                                    <Glyph name={one.glyph} />
                                </IconBtn>
                            {/each}
                        </ToggleGroup>
                    </div>
                </div>
                {#if isDm}
                    <div class="dnd-setting">
                        <span class="dnd-setting-title">Who sees your rolls</span><span class="dnd-setting-hint"><span aria-hidden={$rollHidden}>Open: the whole table sees them</span><span aria-hidden={!$rollHidden}>Hidden: they reach only you</span></span>
                        <div class="dnd-setting-control">
                            <ToggleGroup label="Who sees your rolls">
                                <IconBtn title="Open to the table" active={!$rollHidden} onclick={() => rollHidden.set(false)}>
                                    <Glyph name="reveal" />
                                </IconBtn>
                                <IconBtn title="Hidden from the table" active={$rollHidden} onclick={() => rollHidden.set(true)}>
                                    <Glyph name="conceal" />
                                </IconBtn>
                            </ToggleGroup>
                        </div>
                    </div>
                {/if}
                </div>
                <div class="set-part">
                <header class="set-head">
                    <h3 class="dnd-heading">Dice</h3>
                </header>
                <div class="dnd-setting">
                    <span class="dnd-setting-title">Dice style</span><span class="dnd-setting-hint">{#each DICE_STYLES as one (one.id)}<span aria-hidden={one.id !== $rollView.dice}>{one.title}</span>{/each}</span>
                    <div class="dnd-setting-control">
                        <ToggleGroup label="Dice style">
                            {#each DICE_STYLES as one (one.id)}
                                <IconBtn title={one.title} active={$rollView.dice === one.id} onclick={() => rollView.update((view) => ({ ...view, dice: one.id }))}>
                                    <svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6" stroke-width="2" style:fill="var(--dice-{one.id}-body)" style:stroke="var(--dice-{one.id}-trim)" /></svg>
                                </IconBtn>
                            {/each}
                        </ToggleGroup>
                    </div>
                </div>
                {@render switchRow('Animations', 'Dice and effects move on a roll', $userProfile?.preferences?.animations_enabled !== false, (next) => putPreferences({ animations_enabled: next }))}
                <div class="dnd-setting">
                    <span class="dnd-setting-title">Dice throw</span><span class="dnd-setting-hint">{#each DICE_THROWS as one (one.id)}<span aria-hidden={one.id !== $rollView.throwing}>{one.title}</span>{/each}</span>
                    <div class="dnd-setting-control">
                        <ToggleGroup label="Dice throw">
                            {#each DICE_THROWS as one (one.id)}
                                <IconBtn title={one.title} active={$rollView.throwing === one.id} onclick={() => rollView.update((view) => ({ ...view, throwing: one.id }))}>
                                    <Glyph name={one.glyph} />
                                </IconBtn>
                            {/each}
                        </ToggleGroup>
                    </div>
                </div>
                <div class="dnd-setting">
                    <span class="dnd-setting-title">Test die</span><span class="dnd-setting-hint">Throw a d20 in your style, kept out of the log</span>
                    <div class="dnd-setting-control">
                        <IconBtn title="Throw a test die" tone="ink" onclick={postTestThrow}>
                            <Glyph name="dice" />
                        </IconBtn>
                    </div>
                </div>
                </div>
                <div class="set-part">
                <header class="set-head">
                    <h3 class="dnd-heading">Table</h3>
                </header>
                {@render switchRow('Sound', 'Sounds on a roll and a hit', $userProfile?.preferences?.sound_enabled !== false, (next) => putPreferences({ sound_enabled: next }))}
                <button type="button" class="dnd-setting set-open" onclick={() => postUIAction('openThemeDialog')}>
                    <span class="dnd-setting-title">Theme</span><span class="dnd-setting-hint">The colours of the whole app</span>
                    <span class="dnd-setting-control set-value">{themeName}<Glyph name="chevronright" /></span>
                </button>
                </div>
                <div class="set-part">
                <header class="set-head">
                    <h3 class="dnd-heading">On this device</h3>
                </header>
                <div class="dnd-setting">
                    <span class="dnd-setting-title">Your history</span><span class="dnd-setting-hint">The rolls and messages you wrote, here and at this table</span>
                    <div class="dnd-setting-control">
                        <IconBtn title="Clear your history" tone="bane" onclick={() => deleteChatLog().catch((err: unknown) => (stateError = err instanceof Error ? err.message : String(err)))}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
                    </div>
                </div>
                <div class="dnd-setting">
                    <span class="dnd-setting-title">These settings</span><span class="dnd-setting-hint">Back to how the drawer started</span>
                    <div class="dnd-setting-control">
                        <IconBtn title="Reset these settings" onclick={deleteRollView}><Glyph name={ACTION_GLYPHS.revert} /></IconBtn>
                    </div>
                </div>
                </div>
            </div>
        {/if}
        <div class="scroll" bind:this={scroller}>
            <ul>
                {#each groups as group (group.key)}
                    {@const folds = $rollView.grouped && group.items.length > 1}
                    {@const open = !folds || opened.includes(group.key)}
                    <li class="run" class:run-own={group.author === getAuthor().author_name}>
                        {#if group.author}
                            <span class="run-author">{group.author}</span>
                        {/if}
                        {#if folds}
                            <Button variant="plain" tone="ink" size="sm" fill expanded={open} onclick={() => putOpened(group.key)}>{open ? 'Show fewer' : `Show all ${group.items.length}`}</Button>
                            <ul class="run-items run-earlier" inert={!open} use:collapse={{ open }}>
                                {#each group.items.slice(0, -1) as logItem}
                                    <ChatItem {logItem} {showHidden} />
                                {/each}
                            </ul>
                        {/if}
                        <ul class="run-items">
                            {#each folds ? group.items.slice(-1) : group.items as logItem}
                                <ChatItem {logItem} {showHidden} />
                            {/each}
                        </ul>
                    </li>
                {/each}
            </ul>
        </div>
        {#if stateThinking || stateError}
            <div class="status" class:error={stateError?.length}>
                <span class="thinking">{stateThinking || stateError}</span>
            </div>
        {/if}
        <div class="rail dnd-rail" aria-hidden="true"></div>
        <div class="compose dnd-grain" class:disabled={Boolean(stateThinking?.length || isDialogOpen)}>
            {#if offers.length}
                <div class="compose-offers" role="listbox" aria-label={asking?.[2] === '@' ? 'Players to mention' : 'Rolls to point at'}>
                    {#each offers as one, at (one.link)}
                        <button type="button" role="option" class="compose-offer" aria-selected={at === picking} onmousedown={(event) => { event.preventDefault(); putOffer(one.link) }}>
                            <Glyph name={one.glyph} /><span>{one.label}</span><small>{one.note}</small>
                        </button>
                    {/each}
                </div>
            {/if}
            <span class="compose-field" data-value={chatInput}>
                <textarea bind:this={composer} bind:value={chatInput} onkeydown={onKeyDown} oninput={() => { putTyped(); readCaret() }} onclick={readCaret} onkeyup={(event) => { if (!['ArrowDown', 'ArrowUp', 'Enter', 'Tab', 'Escape'].includes(event.key)) readCaret() }} rows="1" placeholder="Message or /roll 2d6+3" aria-label="Message or command"></textarea>
            </span>
            <IconBtn title="Add an image to the chat, its caption from the message" tone="ink" onclick={() => picture?.click()}>
                <Glyph name="image" />
            </IconBtn>
            <IconBtn title="Pick dice" tone="ink" expanded={trayOpen} onclick={() => trayOpen = true}>
                <Glyph name="dice" />
            </IconBtn>
            <span class="compose-send">
                <IconBtn title="Send" tone="metal" onclick={onSend}>
                    <Glyph name="send" />
                </IconBtn>
            </span>
            <input bind:this={picture} class="compose-pick" type="file" accept="image/*" aria-label="Choose an image for the chat" onchange={postPicture} />
        </div>
    </div>
</div>

{#snippet switchRow(label: string, hint: string, on: boolean, change: (next: boolean) => void)}
    <div class="dnd-setting">
        <span class="dnd-setting-title">{label}</span><span class="dnd-setting-hint">{hint}</span>
        <div class="dnd-setting-control">
            <Switch {label} {on} onchange={change} />
        </div>
    </div>
{/snippet}

<BaseDialog bind:isOpen={trayOpen} title="Pick dice" description="Tap a die to roll it, or build your own" width="min(24rem, 92vw)">
    <div class="tray">
        {#if lastRoll?.type === 'roll'}
            <p class="tray-last">
                <span>Your last roll, {lastRoll.data.text}</span>
                <b class:tray-crit={getRollMark(lastRoll.data) === 'crit'} class:tray-fail={getRollMark(lastRoll.data) === 'fail'}>{lastRoll.data.total}</b>
            </p>
        {/if}
        <div class="tray-dice" role="group" aria-label="Roll a die">
            {#each DICE as die (die)}
                <IconBtn title="Roll a d{die}" tone="ink" onclick={() => rollTray(die)}><Glyph name={`d${die}` as GlyphName} /></IconBtn>
            {/each}
        </div>
        <div class="tray-own" role="group" aria-label="Your own dice">
            <Field label="Dice" id="chat-own-amount">
                <input id="chat-own-amount" type="number" min="1" max="20" bind:value={ownAmount} />
            </Field>
            <Field label="Die" id="chat-own-die">
                <Dropdown
                    id="chat-own-die"
                    label="Die"
                    bind:value={() => String(ownDie), (value) => (ownDie = Number(value))}
                    options={DICE.map((die) => ({value: String(die), label: `d${die}`}))}
                />
            </Field>
            <Field label="Bonus" id="chat-own-bonus">
                <input id="chat-own-bonus" type="number" bind:value={ownBonus} />
            </Field>
        </div>
    </div>
    {#snippet actions()}
        <div class="tray-foot">
            {#if isDm}
                <Chip on={$rollHidden} glyph={$rollHidden ? 'conceal' : 'reveal'} title={$rollHidden ? 'Your rolls reach only you; press to show them to the table' : 'Your rolls reach the whole table; press to keep them to yourself'} onclick={() => rollHidden.update((hidden) => !hidden)}>{$rollHidden ? 'Hidden' : 'Open'}</Chip>
            {/if}
            <ToggleGroup label="Advantage or disadvantage, kept until changed">
                {#each MODES as mode (mode.id)}
                    <IconBtn title={mode.title} tone="ink" active={$rollView.mode === mode.id} onclick={() => putRollMode($rollView.mode === mode.id ? 'normal' : mode.id)}>
                        <Glyph name={mode.glyph} />
                    </IconBtn>
                {/each}
            </ToggleGroup>
            <Button variant="primary" onclick={() => rollTray(ownDie, Math.min(20, Math.max(1, ownAmount || 1)), ownBonus || 0)}>Roll {ownAmount || 1}d{ownDie}{ownBonus > 0 ? `+${ownBonus}` : ownBonus < 0 ? ownBonus : ''}</Button>
        </div>
    {/snippet}
</BaseDialog>

<Drawer bind:open={detailOpen} title={detailName}>
    {#snippet head()}
        <span class="detail-head">
            <h2 class="detail-name">{detailName}</h2>
            {#if detail}
                <IconBtn title={detail.kind === 'page' ? `Open ${detailName} in Scribe` : `Open ${detail.map.title} on ${detailName}`} tone="ink" onclick={openDetail}>
                    <Glyph name="opennew" />
                </IconBtn>
            {/if}
        </span>
    {/snippet}
    {#if detail?.kind === 'page'}
        <div class="detail">
            <MarBlockReader value={detail.page.content} readonlyDisplay="block" openAsset={getAssetTab} />
        </div>
    {:else if detail?.kind === 'pin'}
        {@const map = detail.map}
        {@const pin = detail.pin}
        <div class="detail">
            <figure class="detail-map">
                <StoredImage src={map.image_url} alt={map.title} />
                <span class="detail-pin" style:left="{pin.x * 100}%" style:top="{pin.y * 100}%" aria-hidden="true"></span>
            </figure>
            {#if pin.description}
                <p class="detail-note">{pin.description}</p>
            {/if}
        </div>
    {/if}
</Drawer>

<style>
    .root {
        position: relative;
        width: 100%;
        height: 100%;
        overflow: hidden;
        z-index: 100;
    }

    .inner {
        position: absolute;
        width: 100%;
        min-width: 0;
        left: 0;
        top: 0;
        bottom: 0;
        overflow: hidden;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: stretch;
    }

    .scroll {
        position: relative;
        width: 100%;
        height: 100%;
        flex: 1;
        display: flex;
        flex-direction: column-reverse;
        justify-content: end;
        align-items: start;
        overflow: hidden;
        overflow-y: auto;
        scrollbar-width: thin;
        scrollbar-color: var(--stone) transparent;
    }

    ul {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        width: 100%;
        height: auto;
        margin: 0;
        padding: var(--space-3) var(--space-4);
        list-style: none;
        color: var(--ink);
    }

    .rail {
        z-index: 1;
        flex: none;
    }

    .rail:has(+ .compose:focus-within) {
        --vine-tone: color-mix(in srgb, var(--metal) 75%, transparent);
    }

    .compose {
        display: flex;
        flex: none;
        position: relative;
        align-items: flex-end;
        gap: calc(var(--space-1) + var(--space-0));
        padding: var(--space-1) var(--space-2) var(--space-2) calc(var(--space-2) + var(--space-0));
        font-size: calc(2.125rem / 1.75);
        background: var(--ground-veil);
    }

    .compose-send {
        display: flex;
        font-size: calc(1em * 4 / 3);
    }

    .compose-offers {
        position: absolute;
        inset-inline: var(--space-2);
        inset-block-end: 100%;
        z-index: 3;
        display: flex;
        flex-direction: column;
        gap: var(--space-0);
        max-height: 14rem;
        overflow-y: auto;
        padding: var(--space-1);
        border-radius: var(--radius-sm);
        background: var(--ground-deep);
        box-shadow: var(--shadow-float);
    }

    .detail {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    .detail-head {
        display: flex;
        flex: 1;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
    }

    .detail-name {
        flex: 1;
        min-width: 0;
        margin: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-lg);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    .detail-map {
        position: relative;
        margin: 0;
        overflow: hidden;
        border-radius: var(--radius-sm);
    }

    .detail-map :global(img) {
        display: block;
        inline-size: 100%;
        block-size: auto;
    }

    .detail-pin {
        position: absolute;
        inline-size: 1em;
        aspect-ratio: 1;
        border-radius: var(--radius-pill);
        background: var(--metal);
        box-shadow: 0 0 0 var(--border-width) var(--ground-raised);
        translate: -50% -50%;
    }

    .detail-note {
        margin: 0;
        font-family: var(--font-prose);
        color: var(--ink-dim);
    }

    .compose-offer {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        padding: var(--space-1) var(--space-2);
        border: none;
        border-radius: var(--radius-sm);
        background: none;
        color: var(--ink);
        font: inherit;
        font-size: var(--text-sm);
        text-align: start;
        cursor: pointer;
    }

    .compose-offer span {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .compose-offer small {
        flex: none;
        margin-inline-start: auto;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .compose-offer:hover {
        background: var(--ground-veil);
    }

    .compose-offer[aria-selected='true'] {
        background: var(--metal-wash);
        color: var(--metal-bright);
    }

    .compose-pick {
        display: none;
    }

    .compose-field {
        display: grid;
        flex: 1;
        min-width: 0;
        max-height: 7.5rem;
    }

    .compose-field::after {
        content: attr(data-value) ' ';
        visibility: hidden;
        white-space: pre-wrap;
        overflow-wrap: anywhere;
        overflow: hidden;
    }

    .compose-field > textarea,
    .compose-field::after {
        grid-area: 1 / 1 / 2 / 2;
        box-sizing: border-box;
        min-width: 0;
        min-height: calc(2lh + var(--space-2) * 2);
        max-height: 7.5rem;
        margin: 0;
        padding: var(--space-2) 0;
        border: none;
        font-family: var(--font-body);
        font-size: var(--text-sm);
        line-height: 1.4;
    }

    .compose-field > textarea {
        overflow-y: auto;
        resize: none;
        background: transparent;
        color: var(--ink);
        outline: none;
    }

    .compose-field > textarea::placeholder {
        color: var(--ink-faint);
    }

    .compose-field > textarea:focus {
        box-shadow: none;
    }

    .disabled {
        user-select: none;
        pointer-events: none;
        cursor: default;
        opacity: 0.5;
    }

    .root.disabled {
        pointer-events: none;
        user-select: none;
    }

    .head {
        display: grid;
        flex: none;
        grid-template-columns: minmax(0, 1fr) auto;
        align-items: stretch;
        min-width: 0;
    }

    .chat-close {
        display: none;
    }

    @media (max-width: 860px) {
        .chat-close {
            display: flex;
        }
    }

    .head-acts {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        padding-inline-end: var(--space-3);
        border-block-end: var(--border-hair) solid color-mix(in srgb, var(--metal) 45%, transparent);
    }

    .pane {
        display: flex;
        flex: none;
        flex-wrap: wrap;
        gap: var(--space-2);
        max-height: 40%;
        margin: 0;
        padding: var(--space-2) var(--space-3);
        overflow-y: auto;
        position: relative;
        z-index: 1;
        border-end-start-radius: var(--radius-sm);
        border-end-end-radius: var(--radius-sm);
        background: var(--ground-raised);
        box-shadow: var(--shadow-md);
    }

    .pane-stats {
        display: grid;
        grid-template-columns: repeat(5, minmax(0, 1fr));
        font-size: var(--text-xs);
        gap: var(--space-1);
    }

    .pane-rolls {
        flex-direction: column;
        flex-wrap: nowrap;
        gap: var(--space-4);
        max-height: 55%;
    }

    .set-head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin-block-end: var(--space-2);
    }

    .set-part {
        display: flex;
        flex-direction: column;
        min-width: 0;
    }

    .set-open {
        width: 100%;
        margin: 0;
        padding-inline: 0;
        border: none;
        border-radius: var(--radius-sm);
        background: none;
        text-align: start;
        font: inherit;
        cursor: pointer;
    }

    .set-open:hover .dnd-setting-title {
        color: var(--metal-bright);
    }

    .set-open:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .set-value {
        display: inline-flex;
        flex: none;
        align-items: center;
        gap: var(--space-1);
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .pane-order {
        flex-direction: column;
        flex-wrap: nowrap;
    }

    .order-head,
    .order-none {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .order-head b {
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        color: var(--ink);
    }

    .order-head {
        align-items: center;
    }

    .order-acts {
        display: flex;
        gap: var(--space-0);
        margin-inline-start: auto;
    }

    .order-add {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 6rem) auto;
        align-items: end;
        gap: var(--space-2);
        margin: 0;
    }

    .order {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .order-row {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-1) var(--space-3);
        border-radius: var(--radius-md);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .order-row:last-child {
        background: none;
    }

    .order-row-on {
        background: var(--metal-wash);
    }

    .order-figure {
        min-width: 2ch;
        font-family: var(--font-figures);
        font-variant-numeric: tabular-nums lining-nums;
        text-align: center;
        color: var(--ink);
    }

    .order-name {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-sm);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .run {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
    }

    .run-author {
        padding-inline: var(--space-2);
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-wide);
        color: var(--ink);
    }

    .run-own .run-author {
        color: var(--metal);
    }

    .run-items {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .tray {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    .tray-last {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--space-3);
        margin: 0;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .tray-last span {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .tray-last b {
        font-family: var(--font-figures);
        font-size: var(--text-2xl);
        font-weight: 600;
        line-height: 1;
        color: var(--ink);
    }

    .tray-last b.tray-crit {
        color: var(--state-good);
    }

    .tray-last b.tray-fail {
        color: var(--state-bad);
    }

    .tray-foot {
        display: grid;
        flex: 1 1 100%;
        grid-template-columns: repeat(auto-fit, minmax(min(100%, 7rem), 1fr));
        gap: var(--space-2);
    }

    .tray-dice {
        display: grid;
        grid-template-columns: repeat(7, minmax(0, 1fr));
        justify-items: center;
        gap: var(--space-1);
        font-size: calc(2.75rem / 1.75);
    }

    .tray-own {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr) minmax(0, 1fr);
        align-items: end;
        gap: var(--space-2);
    }

    .status {
        display: flex;
        justify-content: center;
        align-items: center;
        margin: 0 var(--space-3) var(--space-2);
        padding: var(--space-1) var(--space-3);
        border-radius: var(--radius-pill);
        background: var(--metal-wash);
        font-size: var(--text-xs);
        font-weight: 600;
        color: var(--metal-bright);
    }

    .status.error {
        background: color-mix(in srgb, var(--state-bad) 14%, transparent);
        color: var(--state-bad);
    }
</style>
