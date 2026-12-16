<script lang="ts">
  import { getCampaign, getCampaignEncountersStream, getCsrfHeaders, putProfilePreferences } from '$lib/api'
  import type { Encounter, UserPreferences } from '$lib/api/types'
  import { getCombatantOrder, getRunningEncounter } from "$lib/rules/monster";
  import {onDestroy, getContext} from "svelte";
  import {type ChatLog, deleteChatLog, detectAction, getChatLog, getRollGroups, getRollStats, isOwnRoll, postUIAction, rollFormula} from "$lib/chat";
  import ChatItem from "./ChatItem.svelte";
  import { user, userDetails, userProfile } from "$lib/stores/auth.store";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Sigil from "$components/ui/Sigil.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Stat from "$components/ui/Stat.svelte";
  import Field from "$components/ui/Field.svelte";
  import PillTabs, { type PillTab } from "$components/ui/PillTabs.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";
  import { DICE_STYLES, deleteRollView, getAuthor, rollMode, rollHidden, rollView, type RollMode } from "$lib/engine";
  import { chatOpen, chatView, uiStore } from "$lib/stores/ui.store";
  import { currentCampaignId } from "$lib/stores/campaign.store";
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
  let encounters = $state<Encounter[]>([])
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
    { label: 'Healed', value: stats.healed }
  ])

  $effect(() => {
    const campaignId = $currentCampaignId
    encounters = []
    if (pane !== 'order' || !campaignId) return
    return getCampaignEncountersStream(campaignId, (found) => (encounters = found))
  })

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
    { id: "advantage", title: "Roll the next d20 with advantage", glyph: "arrowup" },
    { id: "disadvantage", title: "Roll the next d20 with disadvantage", glyph: "arrowdown" }
  ]

  const NEXT: { id: RollMode, title: string, glyph: 'minus' | 'arrowup' | 'arrowdown' }[] = [
    { id: "normal", title: "Straight", glyph: "minus" },
    { id: "advantage", title: "With advantage", glyph: "arrowup" },
    { id: "disadvantage", title: "With disadvantage", glyph: "arrowdown" }
  ]

  const themeName = $derived.by(() => {
    if (pane !== 'rolls' || isDialogOpen) return ''
    return availableThemes.find((one) => one.id === getTheme())?.name ?? ''
  })

  $effect(() => {
    const campaignId = $currentCampaignId
    dmOf = null
    rollHidden.set(false)
    if (!campaignId) return
    getCampaign(campaignId).then((campaign) => {
      if ($currentCampaignId === campaignId) dmOf = campaign?.dm_id ?? null
    })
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

  let seen = Date.now()

  $effect(() => {
    const latest = chatLog.reduce((last, item) => Math.max(last, item.createdAt.getTime()), 0)
    if (latest <= seen) return
    seen = latest
    if ($rollView.follow && !($chatOpen && $chatView === 'chat')) uiStore.openChat()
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
        <div class="head">
            <PillTabs value={pane === 'rolls' ? '' : pane} options={tabs} name="chat" onchange={(next) => openPane(next as 'stats' | 'order')} />
            <span class="head-acts">
                <IconBtn title="How rolls are shown" tone="ink" active={pane === 'rolls'} expanded={pane === 'rolls'} onclick={() => openPane('rolls')}>
                    <Glyph name="settings" size="sm" />
                </IconBtn>
            </span>
        </div>
        {#if pane === 'stats'}
            <div class="pane pane-stats" role="tabpanel" id="chat-panel-stats" aria-labelledby="chat-tab-stats">
                {#each figures as figure (figure.label)}
                    <Stat label={figure.label} value={figure.value} size="sm" />
                {/each}
            </div>
        {:else if pane === 'order'}
            <div class="pane pane-order" role="tabpanel" id="chat-panel-order" aria-labelledby="chat-tab-order">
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
                    <p class="order-none">{$currentCampaignId ? 'No fight is running at this table.' : 'Open a campaign to follow its fight.'}</p>
                {/if}
            </div>
        {:else if pane === 'rolls'}
            <div class="pane pane-rolls" role="group" aria-label="How rolls are shown">
                <section class="set-part" aria-labelledby="chat-set-rolls">
                    <h3 class="pane-head" id="chat-set-rolls">Rolls</h3>
                    {@render switchRow('Formula and dice', 'The formula and each die under a roll', $rollView.detail === 'full', (next) => rollView.update((view) => ({ ...view, detail: next ? 'full' : 'compact' })))}
                    {@render switchRow('Group actions', 'A run of rolls folds behind its latest', $rollView.grouped, (next) => rollView.update((view) => ({ ...view, grouped: next })))}
                    {@render switchRow('Dice from others', 'The rolls of the rest of the table', $rollView.others, (next) => rollView.update((view) => ({ ...view, others: next })))}
                    {@render switchRow('Labels', 'Damage and roll words over the page', $rollView.labels, (next) => rollView.update((view) => ({ ...view, labels: next })))}
                    {@render switchRow('Times', 'When each roll and message came', $rollView.times, (next) => rollView.update((view) => ({ ...view, times: next })))}
                    {@render switchRow('Open on a new entry', 'The drawer opens when a roll or message arrives', $rollView.follow, (next) => rollView.update((view) => ({ ...view, follow: next })))}
                </section>
                <section class="set-part" aria-labelledby="chat-set-throw">
                    <h3 class="pane-head" id="chat-set-throw">Rolling</h3>
                    <div class="set-row">
                        <span class="set-words"><span class="set-label">Every d20</span><span class="set-hint">The way a d20 rolls unless the tray says otherwise</span></span>
                        <ToggleGroup label="Every d20">
                            {#each NEXT as one (one.id)}
                                <IconBtn title={one.title} active={$rollView.mode === one.id} onclick={() => { rollView.update((view) => ({ ...view, mode: one.id })); rollMode.set(one.id) }}>
                                    <Glyph name={one.glyph} size="sm" />
                                </IconBtn>
                            {/each}
                        </ToggleGroup>
                    </div>
                    {#if isDm}
                        <div class="set-row">
                            <span class="set-words"><span class="set-label">Who sees your rolls</span><span class="set-hint">{$rollHidden ? 'Hidden: they reach only you' : 'Open: the whole table sees them'}</span></span>
                            <ToggleGroup label="Who sees your rolls">
                                <IconBtn title="Open to the table" active={!$rollHidden} onclick={() => rollHidden.set(false)}>
                                    <Glyph name="reveal" size="sm" />
                                </IconBtn>
                                <IconBtn title="Hidden from the table" active={$rollHidden} onclick={() => rollHidden.set(true)}>
                                    <Glyph name="conceal" size="sm" />
                                </IconBtn>
                            </ToggleGroup>
                        </div>
                    {/if}
                </section>
                <section class="set-part" aria-labelledby="chat-set-dice">
                    <h3 class="pane-head" id="chat-set-dice">Dice</h3>
                    <div class="set-row">
                        <span class="set-words"><span class="set-label">Dice style</span><span class="set-hint">{DICE_STYLES.find((one) => one.id === $rollView.dice)?.title}</span></span>
                        <ToggleGroup label="Dice style">
                            {#each DICE_STYLES as one (one.id)}
                                <IconBtn title={one.title} active={$rollView.dice === one.id} onclick={() => rollView.update((view) => ({ ...view, dice: one.id }))}>
                                    <svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6" stroke-width="2" style:fill="var(--dice-{one.id}-body)" style:stroke="var(--dice-{one.id}-trim)" /></svg>
                                </IconBtn>
                            {/each}
                        </ToggleGroup>
                    </div>
                    {@render switchRow('Animations', 'Dice and effects move on a roll', $userProfile?.preferences?.animations_enabled !== false, (next) => putPreferences({ animations_enabled: next }))}
                </section>
                <section class="set-part" aria-labelledby="chat-set-table">
                    <h3 class="pane-head" id="chat-set-table">Table</h3>
                    {@render switchRow('Sound', 'Sounds on a roll and a hit', $userProfile?.preferences?.sound_enabled !== false, (next) => putPreferences({ sound_enabled: next }))}
                    <button type="button" class="set-row set-open" onclick={() => postUIAction('openThemeDialog')}>
                        <span class="set-words"><span class="set-label">Theme</span><span class="set-hint">The colours of the whole app</span></span>
                        <span class="set-value">{themeName}<Glyph name="chevronright" size="sm" /></span>
                    </button>
                </section>
                <section class="set-part" aria-labelledby="chat-set-keep">
                    <h3 class="pane-head" id="chat-set-keep">On this device</h3>
                    <div class="set-row">
                        <span class="set-words"><span class="set-label">Your history</span><span class="set-hint">The rolls and messages kept here, outside a campaign</span></span>
                        <Button variant="danger" size="sm" onclick={deleteChatLog}>Clear</Button>
                    </div>
                    <div class="set-row">
                        <span class="set-words"><span class="set-label">These settings</span><span class="set-hint">Back to how the drawer started</span></span>
                        <Button variant="ghost" size="sm" onclick={deleteRollView}>Reset</Button>
                    </div>
                </section>
            </div>
        {/if}
        <div class="scroll" bind:this={scroller}>
            <ul>
                {#each groups as group (group.key)}
                    {@const open = !$rollView.grouped || opened.includes(group.key)}
                    <li class="run" class:run-own={group.author === getAuthor().author_name}>
                        {#if group.author}
                            <span class="run-author">{group.author}</span>
                        {/if}
                        <ul class="run-items">
                            {#if $rollView.grouped && group.items.length > 1}
                                <li class="earlier" data-earlier={open ? 0 : group.items.length - 1}>
                                    <Button variant="plain" size="sm" onclick={() => putOpened(group.key)}>{open ? 'Show the latest only' : `${group.items.length - 1} earlier`}</Button>
                                </li>
                            {/if}
                            {#each open ? group.items : group.items.slice(-1) as logItem}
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
        <div class="compose dnd-grain" class:disabled={Boolean(stateThinking?.length || stateError?.length || isDialogOpen)}>
            <textarea bind:value={chatInput} onkeydown={onKeyDown} rows="1" placeholder="Message or /roll 2d6+3" aria-label="Message or command"></textarea>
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
            <IconBtn title="Pick dice" tone="ink" expanded={trayOpen} onclick={() => trayOpen = true}>
                <Glyph name="dice" size="sm" />
            </IconBtn>
            <Sigil title="Send" tone="metal" size="sm" disabled={!chatInput.length} onclick={onSend}>
                <Glyph name="send" size="md" />
            </Sigil>
        </div>
    </div>
</div>

{#snippet switchRow(label: string, hint: string, on: boolean, change: (next: boolean) => void)}
    <div class="set-row">
        <span class="set-words"><span class="set-label">{label}</span><span class="set-hint">{hint}</span></span>
        <Switch {label} {on} onchange={change} />
    </div>
{/snippet}

<BaseDialog bind:isOpen={trayOpen} title="Pick dice" width="min(24rem, 92vw)">
    <div class="tray">
        <div class="tray-dice" role="group" aria-label="Roll a die">
            {#each DICE as die (die)}
                <Stat value="d{die}" label="" size="sm" title="Roll a d{die}" onclick={() => rollDie(die)} />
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
        <div class="tray-foot">
            <ToggleGroup label="Roll your own dice">
                {#snippet actions()}
                    <IconBtn title="Roll {ownAmount || 1}d{ownDie}{ownBonus > 0 ? `+${ownBonus}` : ownBonus < 0 ? ownBonus : ''}" tone="metal" onclick={() => rollDie(ownDie, Math.min(20, Math.max(1, ownAmount || 1)), ownBonus || 0)}>
                        <Glyph name="dice" size="sm" />
                    </IconBtn>
                {/snippet}
                {#each MODES as mode (mode.id)}
                    <IconBtn title={mode.title} tone="ink" active={$rollMode === mode.id} onclick={() => rollMode.set($rollMode === mode.id ? 'normal' : mode.id)}>
                        <Glyph name={mode.glyph} size="sm" />
                    </IconBtn>
                {/each}
            </ToggleGroup>
            {#if isDm}
                <Chip on={$rollHidden} glyph={$rollHidden ? 'conceal' : 'reveal'} onclick={() => rollHidden.update((hidden) => !hidden)}>{$rollHidden ? 'Hidden' : 'Open'}</Chip>
            {/if}
        </div>
    </div>
</BaseDialog>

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
        align-items: flex-end;
        gap: calc(var(--space-1) + var(--space-0));
        padding: var(--space-4) var(--space-3) var(--space-4) var(--space-4);
        background: var(--ground-veil);
    }

    .compose > textarea {
        flex: 1;
        align-self: stretch;
        min-width: 0;
        min-height: 2.125rem;
        max-height: 30vh;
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
        line-height: 1.4;
    }

    .compose > textarea::placeholder {
        color: var(--ink-faint);
    }

    .compose > textarea:focus {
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
        border-block-end: var(--border-hair) solid color-mix(in srgb, var(--metal) 45%, transparent);
    }

    .pane-stats {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(2.75rem, 100%), 1fr));
        gap: var(--space-1);
    }

    .pane-rolls {
        flex-direction: column;
        flex-wrap: nowrap;
        gap: 0;
        max-height: 55%;
        padding-block: 0;
    }

    .set-part {
        display: flex;
        flex-direction: column;
        min-width: 0;
        padding-block: var(--space-2);
    }

    .set-part + .set-part {
        border-block-start: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
    }

    .pane-head {
        margin: 0 0 var(--space-1);
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-xs);
        font-weight: 500;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .set-row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
        min-width: 0;
        padding-block: var(--space-1);
    }

    .set-words {
        display: flex;
        flex-direction: column;
        min-width: 0;
    }

    .set-label {
        font-size: var(--text-sm);
        color: var(--ink);
    }

    .set-hint {
        overflow: hidden;
        font-size: var(--text-xs);
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink-faint);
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

    .set-open:hover .set-label {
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

    .earlier {
        display: flex;
        justify-content: center;
        list-style: none;
    }

    .tray {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-2) var(--space-5) var(--space-5);
    }

    .tray-dice {
        display: grid;
        grid-template-columns: repeat(4, minmax(0, 1fr));
        gap: var(--space-1);
    }

    .tray-own {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr) minmax(0, 1fr);
        align-items: end;
        gap: var(--space-2);
    }

    .tray-foot {
        display: flex;
        flex-direction: row-reverse;
        align-items: center;
        justify-content: space-between;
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
