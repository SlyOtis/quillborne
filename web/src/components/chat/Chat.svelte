<script lang="ts">
  import { getCampaign, getCampaignEncountersStream, getCsrfHeaders, getProfiles } from '$lib/api'
  import type { Encounter, Profile } from '$lib/api/types'
  import { getCombatantOrder, getRunningEncounter } from "$lib/rules/monster";
  import {onDestroy, getContext} from "svelte";
  import {type ChatLog, detectAction, getChatLog, getRollGroups, getRollStats, isOwnRoll, rollFormula} from "$lib/chat";
  import ChatItem from "./ChatItem.svelte";
  import { user, userDetails, userProfile } from "$lib/stores/auth.store";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Sigil from "$components/ui/Sigil.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Stat from "$components/ui/Stat.svelte";
  import FriendsPanel from "$pages/main/FriendsPanel.svelte";
  import { DICE_STYLES, getAuthor, rollMode, rollHidden, rollView, type RollMode } from "$lib/engine";
  import { currentCampaignId } from "$lib/stores/campaign.store";

  const {unsubscribeChat, chatStore} = getChatLog()

  const dialogState = getContext<{isAnyDialogOpen: boolean, setDialogState: (isOpen: boolean) => void}>('dialogState');
  let isDialogOpen = $derived(dialogState?.isAnyDialogOpen || false);

  onDestroy(() => {
    unsubscribeChat()
  })

  let chatLog: ChatLog = $derived($chatStore)

  const DICE = [4, 6, 8, 10, 12, 20, 100]

  let pane = $state<'' | 'stats' | 'order' | 'view'>('')
  let encounters = $state<Encounter[]>([])
  const fight = $derived(getRunningEncounter(encounters))
  const order = $derived(fight ? getCombatantOrder(fight.combatants) : [])
  const turn = $derived(fight?.is_active && order.length > 0 ? fight.turn % order.length : -1)
  let opened = $state<string[]>([])
  const shown = $derived($rollView.others ? chatLog : chatLog.filter((item) => item.type !== 'roll' || isOwnRoll(item.data, getAuthor().author_name)))
  const groups = $derived(getRollGroups(shown, $rollView.grouped))
  const stats = $derived(getRollStats(chatLog, getAuthor().author_name))
  const figures = $derived([
    { label: 'Entries', value: stats.entries },
    { label: 'd20s', value: stats.d20s },
    { label: 'Average', value: stats.average },
    { label: 'Natural 20', value: stats.crits },
    { label: 'Natural 1', value: stats.fails },
    { label: 'Dealt', value: stats.dealt },
    { label: 'Healed', value: stats.healed }
  ])

  $effect(() => {
    const campaignId = $currentCampaignId
    encounters = []
    if (pane !== 'order' || !campaignId) return
    return getCampaignEncountersStream(campaignId, (found) => (encounters = found))
  })

  function openPane(next: 'stats' | 'order' | 'view') {
    pane = pane === next ? '' : next
  }

  function putOpened(key: string) {
    opened = opened.includes(key) ? opened.filter((one) => one !== key) : [...opened, key]
  }

  function rollDie(die: number) {
    const mode = die === 20 ? $rollMode : 'normal'
    if (die === 20) rollMode.set('normal')
    rollFormula(`1d${die}${mode === 'advantage' ? 'adv' : mode === 'disadvantage' ? 'dis' : ''}`)
      .catch((err: unknown) => (stateError = err instanceof Error ? err.message : String(err)))
  }

  let chatInput: string = $state("")
  let stateThinking = $state<string | undefined>(undefined)
  let stateError = $state<string | undefined>(undefined)
  let showHidden = $state<boolean>(false)
  let dmOf = $state<string | null>(null)

  const MODES: { id: RollMode, title: string, mark: string }[] = [
    { id: "disadvantage", title: "Roll the next d20 with disadvantage", mark: "Dis" },
    { id: "normal", title: "Roll the next d20 straight", mark: "—" },
    { id: "advantage", title: "Roll the next d20 with advantage", mark: "Adv" }
  ]

  $effect(() => {
    const campaignId = $currentCampaignId
    dmOf = null
    rollHidden.set(false)
    if (!campaignId) return
    getCampaign(campaignId).then((campaign) => {
      if ($currentCampaignId === campaignId) dmOf = campaign?.dm_id ?? null
    })
  })

  let friends = $state<Profile[]>([])
  let friendsLoading = $state(true)
  let view = $state<'chat' | 'party'>('chat')

  $effect(() => {
    const ids = $userProfile?.friends ?? []
    friendsLoading = true
    getProfiles(ids)
      .then((known) => friends = known)
      .finally(() => friendsLoading = false)
  })

  const isDm = $derived(Boolean($user?.user_id) && dmOf === $user?.user_id)
  let scroller = $state<HTMLElement | null>(null)
  
  let isRecording = $state(false)
  let mediaRecorder: MediaRecorder | null = null
  let audioChunks: Blob[] = []
  

  $effect(() => {
    chatLog.length || stateThinking?.length || stateError?.length || showHidden;
    scroller?.scrollTo(0, scroller.scrollHeight)
  })

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      onSend(e)
    }
  }

  function onSend(e: Event) {
    e.preventDefault()
    e.stopPropagation()

    if (!chatInput.length) {
      return
    }

    stateThinking = "Thinking about it"
    detectAction(chatInput).then(() => stateThinking = undefined).catch((err: any) => {
      stateThinking = undefined
      stateError = err.message || 'An error occurred'
    })
    if (document.activeElement && 'blur' in document.activeElement) {
      (document.activeElement as HTMLElement).blur();
    }
    chatInput = ''
  }

  async function startRecording() {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      mediaRecorder = new MediaRecorder(stream)
      audioChunks = []

      mediaRecorder.ondataavailable = (event) => {
        audioChunks.push(event.data)
      }

      mediaRecorder.onstop = async () => {
        const audioBlob = new Blob(audioChunks, { type: 'audio/webm' })
        await transcribeAudio(audioBlob)
        stream.getTracks().forEach(track => track.stop())
      }

      mediaRecorder.start()
      isRecording = true
    } catch (error) {
      console.error('Error starting recording:', error)
      stateError = 'Could not access microphone'
    }
  }

  function stopRecording() {
    if (mediaRecorder && isRecording) {
      mediaRecorder.stop()
      isRecording = false
    }
  }

  async function transcribeAudio(audioBlob: Blob) {
    try {
      stateThinking = "Converting speech to text..."
      
      const apiKey = $userDetails?.replicate_api_key
      if (!apiKey) {
        throw new Error("Replicate API key is missing")
      }
      
      const audioDataUrl = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(reader.result as string)
        reader.onerror = reject
        reader.readAsDataURL(audioBlob)
      })

      console.log('Attempting transcription with audio data length:', audioDataUrl.length)
      
      const requestBody = {
        stream: false,
        input: {
          audio: audioDataUrl
        }
      }
      
      
      const response = await fetch('/api/ai/models/thomasmol/whisper-diarization/predictions', {
        method: 'POST',
        headers: {
          ...getCsrfHeaders(), 'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
      })
      
      console.log('Response status:', response.status, response.statusText)

      if (!response.ok) {
        const errorText = await response.text()
        console.error('API Error Details:', {
          status: response.status,
          statusText: response.statusText,
          errorBody: errorText,
          url: response.url
        })
        throw new Error(`Transcription failed: ${response.status} - ${errorText}`)
      }

      const resp = await response.json()
      let getUrl: string | undefined = resp?.urls?.get?.replace("https://api.replicate.com/v1", "/api/ai")
      
      if (!getUrl) {
        throw new Error(`Invalid response - no polling URL provided`)
      }
      
      const result = await pollWhisperResult(getUrl)
      if (result && typeof result === 'string' && result.trim()) {
        chatInput = result.trim()
        stateThinking = undefined
        setTimeout(() => {
          if (chatInput.trim()) {
            onSend(new Event('submit'))
          }
        }, 100)
      } else {
        stateError = 'No transcription text received'
        stateThinking = undefined
      }
      
    } catch (error) {
      console.error('Error transcribing audio:', error)
      stateError = `Failed to transcribe audio: ${error instanceof Error ? error.message : String(error)}`
      stateThinking = undefined
    }
  }

  const pollWhisperResult = (getUrl: string): Promise<string> => new Promise((resolve, reject) => {
    let retries = 1;
    const maxRetries = 15;
    
    const poll = () => {
      if (retries > maxRetries) {
        reject(new Error('Transcription timeout after 15 retries'));
        return;
      }
      
      setTimeout(async () => {
        try {
          console.log(`Polling Whisper result, attempt ${retries}`);
          stateThinking = `Converting speech to text... (${retries}/${maxRetries})`
          
          const res = await fetch(getUrl, {
            method: "GET",
            headers: {
              "Content-Type": "application/json"
            },
          })

          const response = await res.json()

          if (response.status === 'succeeded') {
            let transcription = ''
            if (typeof response.output === 'string') {
              transcription = response.output
            } else if (response.output?.transcription) {
              transcription = response.output.transcription
            } else if (response.output?.text) {
              transcription = response.output.text
            } else if (Array.isArray(response.output)) {
              transcription = response.output.join(' ')
            }
            
            if (transcription && transcription.trim()) {
              resolve(transcription.trim())
            } else {
              reject(new Error('No transcription text in response'))
            }
          } else if (response.status === 'failed') {
            reject(new Error(`Transcription failed: ${response.error || 'Unknown error'}`))
          } else if (response.status === 'canceled') {
            reject(new Error('Transcription was canceled'))
          } else {
            retries++;
            poll()
          }
        } catch (error) {
          console.error('Error in Whisper polling:', error)
          reject(error)
        }
      }, 2000)
    }
    
    poll()
  })

  function blobToBase64(blob: Blob): Promise<string> {
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => {
        const result = reader.result as string
        resolve(result.split(',')[1])
      }
      reader.onerror = reject
      reader.readAsDataURL(blob)
    })
  }

  function toggleRecording() {
    if (isRecording) {
      stopRecording()
    } else {
      startRecording()
    }
  }

</script>

<div class="root" class:disabled={isDialogOpen}>
    <div class="inner">
        <div class="tabs" role="tablist" aria-label="The drawer">
            <button type="button" class="tab" class:tab-on={view === 'chat'} role="tab" aria-selected={view === 'chat'} onclick={() => view = 'chat'}>Chat</button>
            <button type="button" class="tab" class:tab-on={view === 'party'} role="tab" aria-selected={view === 'party'} onclick={() => view = 'party'}>Party <span class="tab-count">{friends.length}</span></button>
        </div>
        {#if view === 'party'}
        <div class="party"><FriendsPanel loading={friendsLoading} bind:friends /></div>
        {:else}
        <div class="heads">
            <IconBtn title="Your roll statistics" tone="ink" active={pane === 'stats'} expanded={pane === 'stats'} onclick={() => openPane('stats')}>
                <Glyph name="chartbar" size="sm" />
            </IconBtn>
            {#if $currentCampaignId}
                <IconBtn title="The order of the fight" tone="ink" active={pane === 'order'} expanded={pane === 'order'} onclick={() => openPane('order')}>
                    <Glyph name="sort" size="sm" />
                </IconBtn>
            {/if}
            <IconBtn title="How rolls are shown" tone="ink" active={pane === 'view'} expanded={pane === 'view'} onclick={() => openPane('view')}>
                <Glyph name="settings" size="sm" />
            </IconBtn>
        </div>
        {#if pane === 'stats'}
            <div class="pane pane-stats" aria-label="Your roll statistics">
                {#each figures as figure (figure.label)}
                    <Stat label={figure.label} value={figure.value} />
                {/each}
            </div>
        {:else if pane === 'order'}
            <div class="pane pane-order" role="group" aria-label="The order of the fight">
                {#if fight}
                    <p class="order-head"><b>{fight.title}</b> <span>Round {fight.round}</span></p>
                    <ol class="order">
                        {#each order as one, at (one.id)}
                            <li class="order-row" class:order-row-on={at === turn} aria-current={at === turn ? 'step' : undefined}>
                                <b class="order-figure">{one.initiative}</b>
                                <span class="order-name">{one.name}</span>
                            </li>
                        {/each}
                    </ol>
                {:else}
                    <p class="order-none">No fight is running at this table.</p>
                {/if}
            </div>
        {:else if pane === 'view'}
            <div class="pane" role="group" aria-label="How rolls are shown">
                <Chip on={$rollView.detail === 'compact'} onclick={() => rollView.update((view) => ({ ...view, detail: view.detail === 'compact' ? 'full' : 'compact' }))}>Compact</Chip>
                <Chip on={$rollView.grouped} onclick={() => rollView.update((view) => ({ ...view, grouped: !view.grouped }))}>Group actions</Chip>
                <Chip on={$rollView.others} onclick={() => rollView.update((view) => ({ ...view, others: !view.others }))}>Dice from others</Chip>
            </div>
            <div class="pane" role="group" aria-label="The dice you throw">
                {#each DICE_STYLES as one (one.id)}
                    <Chip on={$rollView.dice === one.id} onclick={() => rollView.update((view) => ({ ...view, dice: one.id }))}>{one.title}</Chip>
                {/each}
            </div>
        {/if}
        <div class="scroll" bind:this={scroller}>
            <ul>
                {#each groups as group (group.key)}
                    {@const open = opened.includes(group.key)}
                    {#if group.items.length > 1}
                        <li class="earlier" data-earlier={open ? 0 : group.items.length - 1}>
                            <Button variant="plain" size="sm" onclick={() => putOpened(group.key)}>{open ? 'Show the latest only' : `${group.items.length - 1} earlier`}</Button>
                        </li>
                    {/if}
                    {#each open ? group.items : group.items.slice(-1) as logItem}
                        <ChatItem {logItem} {showHidden} />
                    {/each}
                {/each}
            </ul>
        </div>
        {#if stateThinking || stateError}
            <div class="status" class:error={stateError?.length}>
                <span class="thinking">{stateThinking || stateError}</span>
            </div>
        {/if}
        <div class="modes" role="group" aria-label="The next d20">
            {#each MODES as mode (mode.id)}
                <button
                    type="button"
                    class="mode"
                    class:mode-on={$rollMode === mode.id}
                    title={mode.title}
                    aria-pressed={$rollMode === mode.id}
                    onclick={() => rollMode.set(mode.id)}
                >{mode.mark}</button>
            {/each}
            {#if isDm}
                <button
                    type="button"
                    class="mode mode-hidden"
                    class:mode-on={$rollHidden}
                    title={$rollHidden ? 'Your rolls reach only you' : 'Your rolls reach the whole table'}
                    aria-pressed={$rollHidden}
                    onclick={() => rollHidden.update((hidden) => !hidden)}
                >{$rollHidden ? 'Hidden' : 'Open'}</button>
            {/if}
        </div>
        <div class="dice dnd-rail" role="group" aria-label="Roll a die">
            {#each DICE as die (die)}
                <Button variant="secondary" size="sm" title="Roll a d{die}" onclick={() => rollDie(die)}>d{die}</Button>
            {/each}
        </div>
        <div class="input dnd-grain" class:disabled={Boolean(stateThinking?.length || stateError?.length || isDialogOpen)}>
            <textarea bind:value={chatInput} onkeydown={onKeyDown} placeholder="Ask, roll or say something" aria-label="Message"></textarea>
            <div class="actions">
                <IconBtn
                    title={showHidden ? 'Hide hidden entries' : 'Show hidden entries'}
                    tone="ink"
                    active={showHidden}
                    onclick={() => showHidden = !showHidden}
                >
                    <Glyph name={showHidden ? 'conceal' : 'reveal'} size="sm" />
                </IconBtn>

                <IconBtn
                    title={isRecording ? 'Stop recording' : 'Start voice recording'}
                    tone={isRecording ? 'bane' : 'ink'}
                    active={isRecording}
                    disabled={Boolean(stateThinking?.length || stateError?.length || isDialogOpen)}
                    onclick={toggleRecording}
                >
                    <Glyph name={isRecording ? 'stop' : 'record'} size="sm" />
                </IconBtn>

                <Sigil title="Send" tone="metal" size="sm" disabled={!chatInput.length} onclick={onSend}>
                    <Glyph name="send" size="sm" />
                </Sigil>
            </div>
        </div>
        {/if}
    </div>
</div>

<style>
    .root {
        position: relative;
        width: 100%;
        height: 100%;
        overflow: hidden;
        background: var(--ground);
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

    .input {
        position: relative;
        display: flex;
        align-items: flex-end;
        gap: var(--space-1);
        margin: 0 var(--space-3) var(--space-3);
        padding: var(--space-1) var(--space-1) var(--space-1) var(--space-4);
        border-radius: var(--radius-xl);
        background: var(--ground-veil);
        transition: box-shadow var(--speed) var(--ease);
    }

    .input:focus-within {
        box-shadow: var(--focus-ring);
    }

    .input > textarea {
        flex: 1;
        min-width: 0;
        min-height: 2.25rem;
        max-height: 40vh;
        field-sizing: content;
        overflow-y: auto;
        resize: none;
        margin: 0;
        padding: var(--space-2) 0;
        border: none;
        background: transparent;
        color: var(--ink);
        outline: none;
        font-family: var(--font-body);
        font-size: var(--text-sm);
        line-height: 1.45;
    }

    .input > textarea:focus {
        box-shadow: none;
    }

    .actions {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-0);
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

    .modes,
    .tabs {
        display: flex;
        align-self: stretch;
        gap: var(--space-1);
        margin: 0 var(--space-3) var(--space-2);
        padding: var(--space-1);
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
    }

    .mode,
    .tab {
        position: relative;
        flex: 1;
        min-height: 2rem;
        padding: var(--space-1) var(--space-2);
        border: none;
        border-radius: var(--radius-pill);
        background: transparent;
        color: var(--ink-dim);
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 600;
        cursor: pointer;
        transition: background var(--speed) var(--ease), color var(--speed) var(--ease);
    }

    .mode:hover,
    .tab:hover {
        color: var(--ink);
    }

    .mode:active,
    .tab:active {
        transform: scale(0.98);
    }

    .mode:focus-visible,
    .tab:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
        z-index: 1;
    }

    .mode-on,
    .tab-on {
        background: var(--metal-wash);
        color: var(--metal-bright);
    }

    .mode-hidden {
        flex: 1.4;
    }

    .tabs {
        flex: none;
        margin: var(--space-3) var(--space-3) var(--space-1);
    }

    .tabs > .tab {
        font-size: var(--text-sm);
    }

    .tab-count {
        margin-inline-start: var(--space-1);
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--ink-faint);
    }

    .heads {
        display: flex;
        flex: none;
        justify-content: flex-end;
        gap: var(--space-0);
        margin: 0 var(--space-3);
    }

    .pane {
        display: flex;
        flex: none;
        flex-wrap: wrap;
        gap: var(--space-2);
        max-height: 40%;
        margin: 0 var(--space-3) var(--space-2);
        overflow-y: auto;
    }

    .pane-stats {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(4.5rem, 100%), 1fr));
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
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-sm);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .earlier {
        display: flex;
        justify-content: center;
        list-style: none;
    }

    .dice {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        gap: var(--space-1);
        flex: none;
        margin: 0 var(--space-3) var(--space-2);
    }

    .party {
        flex: 1;
        min-height: 0;
        padding: var(--space-3);
        overflow-y: auto;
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
