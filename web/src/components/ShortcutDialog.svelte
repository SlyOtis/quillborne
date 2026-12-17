<script lang="ts">
  import BaseDialog from '$components/BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import { ACTIONS, getShortcutKey, putShortcuts, shortcuts } from '$lib/actions'

  let { isOpen = $bindable(false) }: {
    /** Whether the dialog is showing. */
    isOpen: boolean
  } = $props()

  let picked = $state('')
  let key = $state('')
  let listening = $state(false)
  let busy = $state(false)
  let error = $state<string | null>(null)

  const pinned = $derived(new Map($shortcuts.map((one) => [one.action, one.key])))
  const taken = $derived(
    key ? $shortcuts.find((one) => one.key === key && one.action !== picked) : undefined
  )
  const takenBy = $derived(taken ? ACTIONS.find((one) => one.id === taken.action)?.title ?? taken.action : '')
  const pickedTitle = $derived(ACTIONS.find((one) => one.id === picked)?.title ?? '')

  function pick(id: string) {
    picked = id
    key = pinned.get(id) ?? ''
    listening = false
  }

  function listen(event: KeyboardEvent) {
    if (!listening) return
    event.preventDefault()
    event.stopPropagation()

    if (event.key === 'Escape') {
      listening = false
      return
    }

    const pressed = getShortcutKey(event)
    if (!pressed) return
    key = pressed
    listening = false
  }

  async function keep(list: { action: string; key: string }[]) {
    busy = true
    error = null
    try {
      await putShortcuts(list)
      picked = ''
      key = ''
      isOpen = false
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  function pin() {
    if (!picked || taken) return
    void keep([...$shortcuts.filter((one) => one.action !== picked), { action: picked, key }])
  }

  function unpin() {
    if (!picked) return
    void keep($shortcuts.filter((one) => one.action !== picked))
  }
</script>

<svelte:window onkeydowncapture={listen} />

<BaseDialog bind:isOpen title="Pin an action" width="34rem">
  <div class="dnd-shortcut">
    <p class="dnd-shortcut-note">
      Pick an action to pin to the navigator, then press the keyboard key that should fire it. The shortcut is saved on your profile and only applies to you.
    </p>

    <div class="dnd-shortcut-roll" role="listbox" aria-label="Actions">
      {#each ACTIONS as action (action.id)}
        <button
          type="button"
          class="dnd-shortcut-row"
          class:dnd-shortcut-row-on={picked === action.id}
          role="option"
          aria-selected={picked === action.id}
          onclick={() => pick(action.id)}
        >
          <span class="dnd-shortcut-mark"><Glyph name={action.glyph} /></span>
          <span class="dnd-shortcut-name">{action.title}</span>
          {#if pinned.has(action.id)}
            <kbd class="dnd-shortcut-key">{pinned.get(action.id) || 'Pinned'}</kbd>
          {/if}
        </button>
      {/each}
    </div>

    <div class="dnd-shortcut-bind">
      <span class="dnd-label dnd-shortcut-label">{pickedTitle ? `Key for ${pickedTitle}` : 'Keyboard key'}</span>
      <button
        type="button"
        class="dnd-shortcut-catch"
        class:dnd-shortcut-catch-live={listening}
        disabled={!picked}
        onclick={() => (listening = !listening)}
      >
        {!picked ? 'Pick an action first' : listening ? 'Press a key' : key || 'No key yet'}
      </button>
      {#if key}
        <IconBtn title="Clear the key" onclick={() => (key = '')}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
      {/if}
    </div>

    {#if taken}
      <p class="dnd-shortcut-alarm" role="alert">{key} already fires {takenBy}.</p>
    {:else if error}
      <p class="dnd-shortcut-alarm" role="alert">{error}</p>
    {/if}

    <div class="dnd-shortcut-acts">
      {#if picked && pinned.has(picked)}
        <IconBtn title="Unpin this action" tone="bane" disabled={busy} onclick={unpin}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
      {/if}
      <Button variant="primary" size="sm" loading={busy} disabled={!picked || Boolean(taken)} onclick={pin}>
        {picked && pinned.has(picked) ? 'Save' : 'Pin'}
      </Button>
    </div>
  </div>
</BaseDialog>

<style>
  .dnd-shortcut {
    --shortcut-rows: 7;
    --shortcut-row: 2.75rem;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .dnd-shortcut-note {
    margin: 0;
    font-size: var(--text-sm);
    line-height: 1.5;
    color: var(--ink-dim);
  }

  .dnd-shortcut-roll {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    max-height: calc(var(--shortcut-row) * var(--shortcut-rows));
    overflow-y: auto;
    padding: var(--space-1);
    border-radius: var(--radius-lg);
    background: var(--ground-veil);
  }

  .dnd-shortcut-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--shortcut-row);
    padding: var(--space-1) var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-shortcut-row:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
  }

  .dnd-shortcut-row-on,
  .dnd-shortcut-row-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-shortcut-row:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-shortcut-mark {
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-faint);
    transition: color var(--speed) var(--ease);
  }

  .dnd-shortcut-row:hover .dnd-shortcut-mark,
  .dnd-shortcut-row-on .dnd-shortcut-mark {
    color: var(--metal);
  }

  .dnd-shortcut-name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-shortcut-key {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: var(--space-6);
    padding: 0 var(--space-2);
    line-height: var(--space-5);
    border-radius: var(--radius-sm);
    background: var(--ground-lift);
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .dnd-shortcut-row-on .dnd-shortcut-key {
    color: var(--metal-bright);
  }

  .dnd-shortcut-bind {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-3);
  }

  .dnd-shortcut-label {
    flex-basis: 100%;
    margin: 0;
  }

  .dnd-shortcut-catch {
    flex: 1;
    min-width: 0;
    min-height: var(--shortcut-row);
    padding: 0 var(--space-4);
    border: none;
    border-radius: var(--radius-md);
    background: var(--ground-veil);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
    text-align: center;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-shortcut-catch:hover:not(:disabled) {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .dnd-shortcut-catch-live,
  .dnd-shortcut-catch-live:hover:not(:disabled) {
    background: var(--metal-wash);
    color: var(--metal-bright);
    animation: dnd-shortcut-pulse 1.2s ease-in-out infinite alternate;
  }

  @keyframes dnd-shortcut-pulse {
    from {
      opacity: 1;
    }
    to {
      opacity: 0.7;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-shortcut-catch-live,
    .dnd-shortcut-catch-live:hover:not(:disabled) {
      animation: none;
    }
  }

  .dnd-shortcut-catch:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  .dnd-shortcut-catch:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-shortcut-alarm {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--state-bad);
  }

  .dnd-shortcut-acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--space-3);
  }
</style>
