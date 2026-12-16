<script lang="ts">
  import { deleteSession, postFile, putProfileDetails, putProfilePreferences } from '$lib/api'
  import * as api from '$lib/api'
  import { onMount } from 'svelte'
  import { availableThemes, getDefaultTheme, getTheme, setTheme, sheetLayout, SHEET_LAYOUTS } from '$lib/dialogs/theme'
  import type { SheetLayout } from '$lib/api/types'
  import { userDetails, userProfile } from '$lib/stores/auth.store'
  import { INTEGRATIONS, type Integration } from '$lib/integrations'
  import { DATE_FORMATS, getDateText, getTimeText, TIME_FORMATS, type DateFormat, type TimeFormat } from '$lib/dates'
  import { getAction, putShortcuts, shortcuts } from '$lib/actions'
  import Button from '$components/ui/Button.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Panel from '$components/ui/Panel.svelte'
  import Portrait from '$components/ui/Portrait.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Ornament from '$components/ui/Ornament.svelte'
  import ShortcutDialog from '$components/ShortcutDialog.svelte'

  let displayName = $state('')
  let theme = $state('')
  let shortcutOpen = $state(false)
  let keys = $state<Record<string, string>>({})
  let busy = $state(false)
  let error = $state<string | null>(null)
  let saved = $state<string | null>(null)
  let dragging = $state(false)
  const TOGGLES: DropdownOption[] = [
    { value: 'on', label: 'On' },
    { value: 'off', label: 'Off' }
  ]
  let soundOn = $state('on')
  let volume = $state(0.7)
  let animationsOn = $state('on')
  let dateFormat = $state<DateFormat>('nb')
  let timeFormat = $state<TimeFormat>('24')
  const SAMPLE = new Date(2026, 11, 16, 14, 5)
  const DATE_OPTIONS: DropdownOption[] = DATE_FORMATS.map((one) => ({ value: one.value, label: `${one.label} (${getDateText(SAMPLE, one.value)})` }))
  const TIME_OPTIONS: DropdownOption[] = TIME_FORMATS.map((one) => ({ value: one.value, label: `${one.label} (${getTimeText(SAMPLE, one.value)})` }))

  onMount(() => {
    setTheme(getTheme())
    displayName = $userProfile?.display_name ?? ''
    theme = getDefaultTheme()
    soundOn = $userProfile?.preferences?.sound_enabled === false ? 'off' : 'on'
    volume = $userProfile?.preferences?.sound_volume ?? 0.7
    animationsOn = $userProfile?.preferences?.animations_enabled === false ? 'off' : 'on'
    dateFormat = $userProfile?.preferences?.date_format ?? 'nb'
    timeFormat = $userProfile?.preferences?.time_format ?? '24'
    for (const entry of INTEGRATIONS) {
      if (entry.keyField) keys[entry.keyField] = ''
    }
  })

  function keyHeld(field: string): boolean {
    return Boolean(($userDetails as Record<string, boolean> | null)?.[field])
  }

  async function deleteKey(field: string) {
    busy = true
    error = null
    saved = null
    try {
      await putProfileDetails({ [field]: '' })
      userDetails.update((details) => ({ ...(details ?? {}), [field]: false }))
      keys[field] = ''
      saved = 'Key removed.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function statusState(entry: Integration): 'live' | 'planned' | 'blocked' | 'waiting' {
    if (entry.status !== 'live') return entry.status
    if (entry.keyField && !keyHeld(entry.keyField) && !(keys[entry.keyField] ?? '').trim()) return 'waiting'
    return 'live'
  }

  function statusLabel(entry: Integration): string {
    const state = statusState(entry)
    if (state === 'live') return 'Connected'
    if (state === 'waiting') return 'Needs a key'
    if (state === 'planned') return 'Planned'
    return 'Unavailable'
  }

  async function signOut() {
    await deleteSession()
  }

  async function unpin(action: string) {
    error = null
    try {
      await putShortcuts($shortcuts.filter((one) => one.action !== action))
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    }
  }

  async function putProfile() {
    busy = true
    error = null
    saved = null

    const secrets: Record<string, string> = {}
    for (const entry of INTEGRATIONS) {
      if (!entry.keyField || entry.status !== 'live') continue
      const value = (keys[entry.keyField] ?? '').trim()
      if (!value) continue
      if (entry.keyPrefix && !value.startsWith(entry.keyPrefix)) {
        error = `${entry.title} keys start with ${entry.keyPrefix}.`
        busy = false
        return
      }
      secrets[entry.keyField] = value
    }

    try {
      await api.putProfile({ display_name: displayName.trim() })
      await putProfilePreferences({ ...$userProfile?.preferences, theme })
      userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, theme } } : profile))
      setTheme(theme)
      if (Object.keys(secrets).length) {
        await putProfileDetails(secrets)
        userDetails.update((details) => ({ ...(details ?? {}), ...Object.fromEntries(Object.keys(secrets).map((field) => [field, true])) }))
        for (const field of Object.keys(secrets)) keys[field] = ''
      }
      saved = 'Saved.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function putLayout(layout: SheetLayout) {
    error = null
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, sheet_layout: layout } } : profile))
    try {
      await putProfilePreferences({ ...$userProfile?.preferences, sheet_layout: layout })
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    }
  }

  async function putPreferences() {
    busy = true
    error = null
    saved = null
    try {
      await putProfilePreferences({
        ...$userProfile?.preferences,
        sound_enabled: soundOn === 'on',
        sound_volume: volume,
        animations_enabled: animationsOn === 'on',
        date_format: dateFormat,
        time_format: timeFormat
      })
      saved = 'Preferences saved.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function dropAvatar(event: DragEvent) {
    event.preventDefault()
    dragging = false
    const file = event.dataTransfer?.files?.[0]
    if (file) await postAvatar(file)
  }

  async function putAvatar(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (file) await postAvatar(file)
  }

  async function postAvatar(file: File) {

    busy = true
    error = null
    try {
      const { url } = await postFile(file, { kind: 'user' })
      await api.putProfile({ photo_url: url })

      saved = 'Picture updated.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }
</script>

<Shell title="Profile" width="narrow">
  <header class="user-crown">
    <span class="user-face">
      {#if $userProfile?.photo_url}
        <Portrait src={$userProfile.photo_url} alt={displayName || $userProfile?.email || 'Adventurer'} frame="square" size="fill" />
      {:else}
        <span class="user-initial" aria-hidden="true">{(displayName || 'A').charAt(0).toUpperCase()}</span>
      {/if}
    </span>
    <span class="user-lines">
      <p class="dnd-label">Settings</p>
      <h1 class="user-name">{displayName || 'Adventurer'}</h1>
      <p class="user-mail">{$userProfile?.email ?? ''}</p>
    </span>
    <span class="user-mark">
      <span class="user-plate dnd-shield"></span>
      <Ornament name="rosette" tone="metal" />
    </span>
  </header>

  {#if error}
    <p class="user-alarm" role="alert">{error}</p>
  {:else if saved}
    <p class="user-word" role="status">{saved}</p>
  {/if}

  <Panel title="Profile">
    <Field label="Display name" id="user-name">
      <input id="user-name" bind:value={displayName} />
    </Field>

    <fieldset class="user-themes">
      <legend class="user-label">Theme</legend>
      <p class="user-note">The realm every sheet opens in until you pick another</p>
      <div class="user-theme-grid">
        {#each availableThemes as one (one.id)}
          <label class="user-theme" class:user-theme-on={theme === one.id}>
            <input type="radio" name="user-theme" value={one.id} bind:group={theme} onchange={() => setTheme(theme)} />
            <span class="user-theme-glass" style:--user-theme-ground={one.colors[2]}>
              <span class="user-theme-dot" style:--user-theme-dot={one.colors[0]}></span>
              <span class="user-theme-dot" style:--user-theme-dot={one.colors[1]}></span>
            </span>
            <span class="user-theme-name">{one.name}</span>
            <span class="user-theme-note">{one.description}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <p class="user-label">Picture</p>
    <div
      class="user-drop"
      class:user-drop-live={dragging}
      role="region"
      aria-label="Profile picture drop zone"
      ondragover={(event) => {
        event.preventDefault()
        dragging = true
      }}
      ondragleave={() => (dragging = false)}
      ondrop={dropAvatar}
    >
      {#if $userProfile?.photo_url}
        <Portrait src={$userProfile.photo_url} alt="Your picture" frame="arch" size="md" />
      {:else}
        <span class="dnd-empty-mark"><Ornament name="quatrefoil" tone="metal" /></span>
      {/if}
      <p class="user-drop-note">Drop a picture, or pick one</p>
      <input
        class="user-drop-input"
        type="file"
        accept="image/*"
        aria-label="Profile picture"
        disabled={busy}
        onchange={putAvatar}
      />
    </div>
  </Panel>

  <Panel title="Preferences">
    <fieldset class="user-themes">
      <legend class="user-label">Character sheet</legend>
      <p class="user-note">How a sheet lays itself out; the sheet's own band switches it too</p>
      <div class="user-theme-grid">
        {#each SHEET_LAYOUTS as one (one.id)}
          <label class="user-theme" class:user-theme-on={$sheetLayout === one.id}>
            <input type="radio" name="user-sheet" value={one.id} checked={$sheetLayout === one.id} onchange={() => putLayout(one.id)} />
            <span class="user-theme-glass user-layout-glass user-layout-{one.id}" aria-hidden="true">
              <span></span><span></span><span></span>
            </span>
            <span class="user-theme-name">{one.title}</span>
            <span class="user-theme-note">{one.note}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <Field label="Sound" id="user-sound" help="Dice, crits, spells and the rest of the table noise">
      <Dropdown id="user-sound" label="Sound" bind:value={soundOn} options={TOGGLES} />
    </Field>

    <Field label="Volume {Math.round(volume * 100)}%" id="user-volume">
      <input id="user-volume" type="range" min="0" max="1" step="0.05" bind:value={volume} disabled={soundOn === 'off'} />
    </Field>

    <Field label="Animations" id="user-animations" help="Off keeps the dice from tumbling across the screen">
      <Dropdown id="user-animations" label="Animations" bind:value={animationsOn} options={TOGGLES} />
    </Field>

    <Field label="Dates" id="user-dates" help="How every date in Quillborne is written">
      <Dropdown
        id="user-dates"
        label="Dates"
        value={dateFormat}
        options={DATE_OPTIONS}
        onchange={(next) => (dateFormat = DATE_FORMATS.find((one) => one.value === next)?.value ?? 'nb')}
      />
    </Field>

    <Field label="Time" id="user-time">
      <Dropdown
        id="user-time"
        label="Time"
        value={timeFormat}
        options={TIME_OPTIONS}
        onchange={(next) => (timeFormat = TIME_FORMATS.find((one) => one.value === next)?.value ?? '24')}
      />
    </Field>

    {#snippet actions()}
      <Button size="sm" onclick={putPreferences} loading={busy}>Save</Button>
    {/snippet}
  </Panel>

  <Panel title="Shortcuts">
    <p class="user-note">The actions pinned to the navigator, and the key that fires each one.</p>

    {#if $shortcuts.length === 0}
      <p class="user-note">Nothing is pinned.</p>
    {:else}
      <ul class="user-list">
        {#each $shortcuts as pin (pin.action)}
          {@const action = getAction(pin.action)}
          {#if action}
            <li class="user-key">
              <span class="user-key-mark"><Glyph name={action.glyph} /></span>
              <span class="user-key-name">{action.title}</span>
              <span class="user-key-code">{pin.key || 'No key'}</span>
              <span class="user-key-acts">
                <IconBtn title="Unpin {action.title}" tone="ink" onclick={() => unpin(pin.action)}>
                  <Glyph name="close" />
                </IconBtn>
              </span>
            </li>
          {/if}
        {/each}
      </ul>
    {/if}

    {#snippet actions()}
      <Button size="sm" variant="secondary" onclick={() => (shortcutOpen = true)}>Pin an action</Button>
    {/snippet}
  </Panel>

  <Panel title="Integrations">
    <p class="user-note">Every service this app talks to. A key you enter is written to your own private user record, which nobody else can read.</p>

    <ul class="user-list">
      {#each INTEGRATIONS as entry (entry.id)}
        <li class="user-service">
          <div class="user-service-head">
            <h3 class="user-service-name">{entry.title}</h3>
            <span class="user-state user-state-{statusState(entry)}">{statusLabel(entry)}</span>
          </div>

          <p class="user-purpose">{entry.purpose}</p>
          <p class="user-note">{entry.note}</p>

          {#if entry.keyField && entry.status === 'live'}
            <Field label="{entry.title} key" id="key-{entry.id}" help={keyHeld(entry.keyField) ? 'A key is held. Type a new one to replace it.' : entry.keyPrefix ? `Starts with ${entry.keyPrefix}` : undefined}>
              <input id="key-{entry.id}" type="password" autocomplete="off" bind:value={keys[entry.keyField]} />
            </Field>
            {#if keyHeld(entry.keyField)}
              <Button size="sm" variant="ghost" onclick={() => entry.keyField && deleteKey(entry.keyField)} loading={busy}>Remove key</Button>
            {/if}
          {/if}

          <div class="user-links">
            <a href={entry.siteUrl} target="_blank" rel="noopener noreferrer">Open {entry.title}</a>
            {#if entry.keyUrl}
              <a href={entry.keyUrl} target="_blank" rel="noopener noreferrer">Get a key</a>
            {/if}
          </div>
        </li>
      {/each}
    </ul>

    {#snippet actions()}
      <Button size="sm" onclick={putProfile} loading={busy}>Save</Button>
    {/snippet}
  </Panel>
  <div class="user-leave">
    <Button variant="danger" onclick={signOut}>Sign out</Button>
  </div>

  {#if shortcutOpen}
    <ShortcutDialog bind:isOpen={shortcutOpen} />
  {/if}
</Shell>

<style>
  .user-crown {
    --user-face: calc(var(--space-7) + var(--space-4));
    --user-mark-w: calc(var(--space-5) + var(--space-3));
    --user-mark-h: calc(var(--space-6) + var(--space-2));
    display: flex;
    align-items: center;
    gap: var(--space-4);
    min-width: 0;
    padding-block: var(--space-4) var(--space-2);
  }

  .user-face {
    display: flex;
    flex: none;
    width: var(--user-face);
    height: var(--user-face);
    overflow: hidden;
    border-radius: var(--radius-pill);
  }

  .user-initial {
    display: flex;
    flex: 1;
    min-width: 0;
    align-items: center;
    justify-content: center;
    background: var(--metal-wash);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    color: var(--metal-bright);
  }

  .user-lines {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
  }

  .user-lines > p {
    margin: 0;
  }

  .user-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.15;
    color: var(--ink);
    overflow-wrap: break-word;
  }

  .user-lines > .user-mail {
    font-size: var(--text-sm);
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .user-mark {
    font-size: var(--text-lg);
    position: relative;
    isolation: isolate;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--user-mark-w);
    height: var(--user-mark-h);
    opacity: 0.8;
  }

  .user-plate {
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(--ground-raised);
  }

  .user-label {
    margin: 0;
    padding: 0;
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink);
  }

  .user-themes {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
    margin: 0;
    padding: 0;
    border: none;
  }

  .user-theme-grid {
    --user-theme-seat: calc(var(--space-8) * 1.75);
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--user-theme-seat), 100%), 1fr));
    gap: var(--space-3);
    margin-block-start: var(--space-1);
  }

  .user-theme {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-2) var(--space-2) var(--space-3);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    cursor: pointer;
    transition: background var(--speed) var(--ease), box-shadow var(--speed) var(--ease);
  }

  .user-theme:hover {
    background: color-mix(in srgb, var(--ink) 9%, transparent);
  }

  .user-theme:has(input:focus-visible) {
    box-shadow: var(--focus-ring);
  }

  .user-theme-on,
  .user-theme-on:hover {
    background: var(--metal-wash);
    box-shadow: inset 0 0 0 var(--border-width) var(--metal);
  }

  .user-theme input {
    position: absolute;
    opacity: 0;
    pointer-events: none;
  }

  .user-theme-glass {
    display: flex;
    align-items: flex-end;
    gap: var(--space-1);
    aspect-ratio: 16 / 9;
    margin-block-end: var(--space-1);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--user-theme-ground);
  }

  .user-theme-dot {
    width: var(--space-4);
    height: var(--space-4);
    border-radius: var(--radius-pill);
    background: var(--user-theme-dot);
  }

  .user-layout-glass {
    flex-direction: column;
    align-items: stretch;
    background: var(--ground);
  }

  .user-layout-glass > span {
    flex: 1;
    min-width: 0;
    border-radius: var(--radius-sm);
    background: var(--ground-lift);
  }

  .user-layout-sheet {
    display: grid;
    grid-template-columns: 2fr 5fr;
    grid-template-rows: 1fr 3fr;
  }

  .user-layout-sheet > span:first-child {
    grid-column: 1 / -1;
  }

  .user-layout-sheet > span:last-child {
    background: linear-gradient(var(--metal-wash) 0 22%, var(--ground-lift) 22%);
  }

  .user-layout-tabs {
    flex-direction: row;
    flex-wrap: wrap;
    align-content: flex-start;
  }

  .user-layout-tabs > span {
    flex: 0 0 calc(30% - var(--space-1));
    height: 18%;
  }

  .user-layout-tabs > span:first-child {
    background: var(--metal-wash);
    box-shadow: inset 0 0 0 var(--border-hair) var(--metal);
  }

  .user-layout-tabs::after {
    content: '';
    flex: 1 1 100%;
    height: 62%;
    border-radius: var(--radius-sm);
    background: var(--ground-lift);
  }

  .user-theme-name {
    padding-inline: var(--space-1);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink);
  }

  .user-theme-on .user-theme-name {
    color: var(--metal-bright);
  }

  .user-theme-note {
    padding-inline: var(--space-1);
    font-size: var(--text-xs);
    line-height: 1.4;
    color: var(--ink-faint);
  }

  .user-drop {
    --user-drop-h: calc(var(--space-8) * 2);
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-height: var(--user-drop-h);
    padding: var(--space-4);
    overflow: hidden;
    border: var(--border-hair) dashed color-mix(in srgb, var(--ink) 18%, transparent);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    text-align: center;
    transition: border-color var(--speed) var(--ease), background var(--speed) var(--ease);
  }

  .user-drop:hover,
  .user-drop-live,
  .user-drop:focus-within {
    border-color: var(--metal);
    background: var(--metal-wash);
  }

  .user-drop:focus-within {
    box-shadow: var(--focus-ring);
  }

  .user-drop-live .user-drop-note,
  .user-drop:focus-within .user-drop-note {
    color: var(--metal-bright);
  }

  .user-drop-note {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .user-drop-input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: pointer;
  }

  .user-leave {
    display: flex;
    justify-content: flex-end;
    padding-block-end: var(--space-6);
  }

  .user-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .user-key {
    --user-key-row: var(--space-7);
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--user-key-row);
    padding: 0 var(--space-1);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .user-key:last-child {
    border-bottom: none;
  }

  .user-key-mark {
    display: flex;
    flex: none;
    color: var(--metal);
  }

  .user-key-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .user-key-code {
    flex: none;
    padding: var(--space-0) var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--ground-veil);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .user-key-acts {
    display: flex;
    flex: none;
  }

  .user-service {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-4) 0;
    border-top: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .user-service:last-child {
    padding-bottom: 0;
  }

  .user-service-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-width: 0;
  }

  .user-service-name {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .user-state {
    flex: none;
    padding: var(--space-0) var(--space-3);
    border-radius: var(--radius-pill);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink);
  }

  .user-state-live {
    background: color-mix(in srgb, var(--state-good) 18%, transparent);
  }

  .user-state-waiting {
    background: var(--metal-wash);
  }

  .user-state-planned {
    background: color-mix(in srgb, var(--state-warn) 18%, transparent);
  }

  .user-state-blocked {
    background: color-mix(in srgb, var(--state-bad) 18%, transparent);
  }

  .user-purpose {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .user-note {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .user-links {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4);
    font-size: var(--text-sm);
  }

  .user-word,
  .user-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .user-alarm {
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
  }

  .user-word {
    background: color-mix(in srgb, var(--state-good) 14%, transparent);
  }
</style>
