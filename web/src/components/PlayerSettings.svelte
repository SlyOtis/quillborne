<script lang="ts">
  import { deleteSession, getProfiles, putProfileDetails, putProfilePreferences } from '$lib/api'
  import type { DetailView, Profile, SheetLayout, UserPreferences } from '$lib/api/types'
  import { userDetails, userProfile } from '$lib/stores/auth.store'
  import { INTEGRATIONS, type Integration } from '$lib/integrations'
  import { DATE_FORMATS, getDateText, getTimeText, TIME_FORMATS, type DateFormat, type TimeFormat } from '$lib/dates'
  import { getAction, putShortcuts, shortcuts } from '$lib/actions'
  import { availableThemes, DETAIL_VIEWS, detailView, getDisplay, getTheme, setDisplay, setTheme, sheetLayout, SHEET_LAYOUTS, TEXT_SIZES, type Display } from '$lib/dialogs/theme'
  import { DICE_STYLES, DICE_THROWS, postTestThrow, putRollMode, ROLL_MODES, rollView } from '$lib/engine'
  import FriendsPanel from '../pages/main/FriendsPanel.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Field from '$components/ui/Field.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import Section from '$components/ui/Section.svelte'
  import Switch from '$components/ui/Switch.svelte'
  import ToggleGroup from '$components/ui/ToggleGroup.svelte'
  import ShortcutDialog from '$components/ShortcutDialog.svelte'

  const SAMPLE = new Date(2026, 11, 16, 14, 5)
  const STATE_GLYPHS = { live: 'circlecheck', waiting: 'key', planned: 'clock', blocked: 'circleerror' } as const
  const DATE_OPTIONS = DATE_FORMATS.map((one) => ({ value: one.value, label: `${one.label} (${getDateText(SAMPLE, one.value)})` }))
  const TIME_OPTIONS = TIME_FORMATS.map((one) => ({ value: one.value, label: `${one.label} (${getTimeText(SAMPLE, one.value)})` }))

  let currentTheme = $state(getTheme())
  let display = $state<Display>(getDisplay())
  let shortcutOpen = $state(false)
  let keys = $state<Record<string, string>>(Object.fromEntries(INTEGRATIONS.flatMap((entry) => (entry.keyField ? [[entry.keyField, '']] : []))))
  let busy = $state(false)
  let error = $state<string | null>(null)
  let saved = $state<string | null>(null)
  let friends = $state<Profile[]>([])

  const preferences = $derived<Partial<UserPreferences>>($userProfile?.preferences ?? {})

  $effect(() => {
    const ids = $userProfile?.friends ?? []
    void getProfiles(ids)
      .then((found) => (friends = found))
      .catch(() => (friends = []))
  })

  async function putPreferences(next: Partial<UserPreferences>) {
    error = null
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, ...next } } : profile))
    try {
      await putProfilePreferences({ ...$userProfile?.preferences, ...next })
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    }
  }

  function putTheme(id: string) {
    setTheme(id)
    currentTheme = getTheme()
    void putPreferences({ theme: currentTheme })
  }

  function putDisplay(next: Partial<Display>) {
    display = { ...display, ...next }
    setDisplay(display)
  }

  function putLayout(layout: SheetLayout) {
    void putPreferences({ sheet_layout: layout })
  }

  function putDetailView(view: DetailView) {
    void putPreferences({ detail_view: view })
  }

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

  async function putKeys() {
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
      if (Object.keys(secrets).length) {
        await putProfileDetails(secrets)
        userDetails.update((details) => ({ ...(details ?? {}), ...Object.fromEntries(Object.keys(secrets).map((field) => [field, true])) }))
        for (const field of Object.keys(secrets)) keys[field] = ''
      }
      saved = 'Keys saved.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }
</script>

{#snippet words(label: string, hints: string[], chosen = 0)}
  <span class="dnd-setting-title">{label}</span><span class="dnd-setting-hint">{#each hints as hint, at (at)}<span aria-hidden={at !== chosen}>{hint}</span>{/each}</span>
{/snippet}

{#snippet switchRow(label: string, hint: string, on: boolean, change: (next: boolean) => void)}
  <div class="dnd-setting">
    {@render words(label, [hint])}
    <div class="dnd-setting-control">
      <Switch {label} {on} onchange={change} />
    </div>
  </div>
{/snippet}

<div class="user-settings">
  {#if error}
    <p class="user-alarm" role="alert">{error}</p>
  {:else if saved}
    <p class="user-word" role="status">{saved}</p>
  {/if}

  <Section title="Appearance">
    <div class="set-part">
    <div class="realms" role="group" aria-label="Theme">
      {#each availableThemes as theme (theme.id)}
        <button
          type="button"
          class="realm"
          class:realm-lit={currentTheme === theme.id}
          aria-pressed={currentTheme === theme.id}
          title={theme.description}
          onclick={() => putTheme(theme.id)}
        >
          <span class="realm-glass" style:--realm-ground={theme.colors[2]} style:--realm-one={theme.colors[0]} style:--realm-two={theme.colors[1]} aria-hidden="true"></span>
          <span class="realm-name">{theme.name}</span>
        </button>
      {/each}
    </div>
    <div class="dnd-setting">
      {@render words('Text size', ['Every word and figure in the app'])}
      <div class="dnd-setting-control">
        <Dropdown
          label="Text size"
          value={display.text}
          options={TEXT_SIZES.map((one) => ({ value: one.id, label: one.title }))}
          onchange={(next) => putDisplay({ text: TEXT_SIZES.find((one) => one.id === next)?.id ?? display.text })}
        />
      </div>
    </div>
    {@render switchRow('Flourishes', 'The leaf corners and the vine rails', display.flourish, (next) => putDisplay({ flourish: next }))}
    {@render switchRow('Motion', 'Fades, slides and hover changes', display.motion, (next) => putDisplay({ motion: next }))}
    <div class="dnd-setting">
      {@render words('Layout', SHEET_LAYOUTS.map((one) => one.note), SHEET_LAYOUTS.findIndex((one) => one.id === $sheetLayout))}
      <div class="dnd-setting-control">
        <ToggleGroup label="Sheet layout">
          {#each SHEET_LAYOUTS as one (one.id)}
            <IconBtn title={one.title} active={$sheetLayout === one.id} onclick={() => putLayout(one.id)}>
              <Glyph name={one.id === 'sheet' ? 'alignjustify' : 'blocks'} />
            </IconBtn>
          {/each}
        </ToggleGroup>
      </div>
    </div>
    <div class="dnd-setting">
      {@render words('Details', DETAIL_VIEWS.map((one) => one.note), DETAIL_VIEWS.findIndex((one) => one.id === $detailView))}
      <div class="dnd-setting-control">
        <ToggleGroup label="How details open">
          {#each DETAIL_VIEWS as one (one.id)}
            <IconBtn title={one.title} active={$detailView === one.id} onclick={() => putDetailView(one.id)}>
              <Glyph name={one.id === 'panel' ? 'sidebar' : one.id === 'dialog' ? 'windowmaximize' : 'arrowdown'} />
            </IconBtn>
          {/each}
        </ToggleGroup>
      </div>
    </div>
    </div>
  </Section>

  <Section title="Dates and times">
    <div class="set-part">
    <div class="dnd-setting">
      {@render words('Dates', ['How every date in Quillborne is written'])}
      <div class="dnd-setting-control">
        <Dropdown
          label="Dates"
          value={preferences.date_format ?? 'nb'}
          options={DATE_OPTIONS}
          onchange={(next) => putPreferences({ date_format: DATE_FORMATS.find((one) => one.value === next)?.value ?? 'nb' })}
        />
      </div>
    </div>
    <div class="dnd-setting">
      {@render words('Time', ['The clock every time is written on'])}
      <div class="dnd-setting-control">
        <Dropdown
          label="Time"
          value={preferences.time_format ?? '24'}
          options={TIME_OPTIONS}
          onchange={(next) => putPreferences({ time_format: TIME_FORMATS.find((one) => one.value === next)?.value ?? '24' })}
        />
      </div>
    </div>
    {@render switchRow('Relative times', '"2 minutes ago" until a week old, then the date', preferences.time_style === 'relative', (next) => putPreferences({ time_style: next ? 'relative' : 'date' }))}
    </div>
  </Section>

  <Section title="Sheet">
    <div class="set-part">
    {@render switchRow('Sound', 'Dice, crits, spells and the rest of the table noise', preferences.sound_enabled !== false, (next) => putPreferences({ sound_enabled: next }))}
    <div class="dnd-setting">
      {@render words(`Volume ${Math.round((preferences.sound_volume ?? 0.7) * 100)}%`, ['How loud the table plays'])}
      <div class="dnd-setting-control">
        <input
          class="set-range"
          type="range"
          min="0"
          max="1"
          step="0.05"
          aria-label="Volume"
          value={preferences.sound_volume ?? 0.7}
          disabled={preferences.sound_enabled === false}
          onchange={(event) => putPreferences({ sound_volume: Number(event.currentTarget.value) })}
        />
      </div>
    </div>
    {@render switchRow('Animations', 'Dice and effects move on a roll', preferences.animations_enabled !== false, (next) => putPreferences({ animations_enabled: next }))}
    {@render switchRow('Close other groups', 'Opening a group in the menu closes the others beside it', preferences.fold_others === true, (next) => putPreferences({ fold_others: next }))}
    {@render switchRow('Labels', 'Damage and roll words over the page', $rollView.labels, (next) => rollView.update((view) => ({ ...view, labels: next })))}
    </div>
  </Section>

  <Section title="Chat and rolls">
    <div class="set-part">
    {@render switchRow('Formula and dice', 'The formula and each die under a roll', $rollView.detail === 'full', (next) => rollView.update((view) => ({ ...view, detail: next ? 'full' : 'compact' })))}
    {@render switchRow('Group actions', 'A run of rolls folds behind its latest', $rollView.grouped, (next) => rollView.update((view) => ({ ...view, grouped: next })))}
    {@render switchRow('Dice from others', 'The rolls of the rest of the table', $rollView.others, (next) => rollView.update((view) => ({ ...view, others: next })))}
    {@render switchRow('Times', 'When each roll and message came', $rollView.times, (next) => rollView.update((view) => ({ ...view, times: next })))}
    {@render switchRow('Open on a new entry', 'The drawer opens when a roll or message arrives', $rollView.follow, (next) => rollView.update((view) => ({ ...view, follow: next })))}
    <div class="dnd-setting">
      {@render words('Every d20', ['The way a d20 rolls unless the tray says otherwise'])}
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
    <div class="dnd-setting">
      {@render words('Dice style', DICE_STYLES.map((one) => one.title), DICE_STYLES.findIndex((one) => one.id === $rollView.dice))}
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
    <div class="dnd-setting">
      {@render words('Dice throw', DICE_THROWS.map((one) => one.title), DICE_THROWS.findIndex((one) => one.id === $rollView.throwing))}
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
      {@render words('Test die', ['Throw a d20 in your style, kept out of the log'])}
      <div class="dnd-setting-control">
        <IconBtn title="Throw a test die" tone="ink" onclick={postTestThrow}><Glyph name="dice" /></IconBtn>
      </div>
    </div>
    </div>
  </Section>

  <Section title="Shortcuts">
    {#snippet actions()}
      <IconBtn title="Pin an action" onclick={() => (shortcutOpen = true)}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
    {/snippet}
    <div class="set-part">
    <p class="set-hint">The actions pinned to the navigator, and the key that fires each one.</p>
    {#if $shortcuts.length === 0}
      <p class="set-hint">Nothing is pinned.</p>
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
                <Menu label="Actions for {action.title}" glyph="morevert" groups={[{ title: action.title, items: [{ value: 'unpin', label: 'Unpin' }] }]} onpick={() => unpin(pin.action)} />
              </span>
            </li>
          {/if}
        {/each}
      </ul>
    {/if}
    </div>
  </Section>

  <Section title="Keys and integrations">
    {#snippet actions()}
      <IconBtn title="Save the keys" disabled={busy} onclick={putKeys}><Glyph name={ACTION_GLYPHS.save} /></IconBtn>
    {/snippet}
    <div class="set-part">
    <p class="set-hint">Every service this app talks to. A key you enter is written to your own private user record, which nobody else can read.</p>
    <ul class="user-list">
      {#each INTEGRATIONS as entry (entry.id)}
        <li class="user-service">
          <div class="user-service-head">
            <span class="user-state user-state-{statusState(entry)}" role="img" aria-label={statusLabel(entry)} title={statusLabel(entry)}><Glyph name={STATE_GLYPHS[statusState(entry)]} /></span>
            <h4 class="user-service-name">{entry.title}</h4>
            <a class="user-link" href={entry.siteUrl} target="_blank" rel="noopener noreferrer" aria-label="Open {entry.title}" title="Open {entry.title}"><Glyph name="opennew" /></a>
            {#if entry.keyUrl}
              <a class="user-link" href={entry.keyUrl} target="_blank" rel="noopener noreferrer" aria-label="Get a {entry.title} key" title="Get a {entry.title} key"><Glyph name="key" /></a>
            {/if}
            {#if entry.keyField && entry.status === 'live' && keyHeld(entry.keyField)}
              <IconBtn title="Remove the {entry.title} key" disabled={busy} onclick={() => entry.keyField && deleteKey(entry.keyField)}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
            {/if}
          </div>
          <p class="user-purpose">{entry.purpose}</p>
          <p class="user-note">{entry.note}</p>
          {#if entry.keyField && entry.status === 'live'}
            <Field label="{entry.title} key" id="key-{entry.id}" help={keyHeld(entry.keyField) ? 'A key is held. Type a new one to replace it.' : entry.keyPrefix ? `Starts with ${entry.keyPrefix}` : undefined}>
              <input id="key-{entry.id}" type="password" autocomplete="off" bind:value={keys[entry.keyField]} />
            </Field>
          {/if}
        </li>
      {/each}
    </ul>
    </div>
  </Section>

  <Section title="Friends">
    <div class="set-part">
    <FriendsPanel bind:friends />
    </div>
  </Section>

  <Section title="Account">
    <div class="set-part">
    <div class="dnd-setting">
      {@render words('Sign out', [$userProfile?.email ?? ''])}
      <div class="dnd-setting-control">
        <IconBtn title="Sign out" tone="bane" onclick={signOut}><Glyph name={ACTION_GLYPHS.signout} /></IconBtn>
      </div>
    </div>
    </div>
  </Section>

  {#if shortcutOpen}
    <ShortcutDialog bind:isOpen={shortcutOpen} />
  {/if}
</div>

<style>
  .user-settings {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(24rem, 100%), 1fr));
    align-items: start;
    gap: var(--space-5) var(--space-6);
    min-width: 0;
  }

  .user-alarm,
  .user-word {
    grid-column: 1 / -1;
  }

  .set-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .set-hint {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .set-range {
    flex: 0 1 40%;
    min-width: 0;
    accent-color: var(--metal);
  }

  .realms {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(5rem, 100%), 1fr));
    gap: var(--space-1);
  }

  .realm {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-2) var(--space-1);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--ink-dim);
    font: inherit;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .realm:hover {
    background: var(--ground-veil);
    color: var(--ink);
  }

  .realm:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .realm-lit,
  .realm-lit:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .realm-glass {
    inline-size: 2rem;
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: conic-gradient(var(--realm-one) 0 33%, var(--realm-two) 0 66%, var(--realm-ground) 0);
  }

  .realm-name {
    max-width: 100%;
    overflow: hidden;
    font-size: var(--text-xs);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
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
    gap: var(--space-2);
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
    display: flex;
    flex: none;
    font-size: var(--text-md);
  }

  .user-state-live {
    color: var(--state-good);
  }

  .user-state-waiting {
    color: var(--state-warn);
  }

  .user-state-planned {
    color: var(--metal);
  }

  .user-state-blocked {
    color: var(--state-bad);
  }

  .user-link {
    display: flex;
    padding: var(--space-0);
    border-radius: var(--radius-sm);
    color: var(--ink-faint);
    transition: color var(--speed) var(--ease);
  }

  .user-link:hover {
    color: var(--metal-bright);
  }

  .user-link:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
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
