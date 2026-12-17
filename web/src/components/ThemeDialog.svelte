<script lang="ts">
  import { onMount } from 'svelte';
  import BaseDialog from './BaseDialog.svelte';
  import Dropdown from '$components/ui/Dropdown.svelte';
  import Glyph from '$components/ui/Glyph.svelte';
  import IconBtn from '$components/ui/IconBtn.svelte';
  import Switch from '$components/ui/Switch.svelte';
  import ToggleGroup from '$components/ui/ToggleGroup.svelte';
  import { putProfilePreferences } from '$lib/api';
  import type { SheetLayout } from '$lib/api/types';
  import { userProfile } from '$lib/stores/auth.store';
  import { postNotice } from '$lib/stores/ui.store';
  import { SHEET_LAYOUTS, TEXT_SIZES, availableThemes, getDisplay, getTheme, setDisplay, setTheme, sheetLayout, type Display } from '$lib/dialogs/theme';

  let { isOpen = $bindable(false) } = $props();

  let currentTheme = $state(getTheme());
  let display = $state<Display>(getDisplay());

  const themes = availableThemes;
  const chosen = $derived(themes.find((theme) => theme.id === currentTheme));

  onMount(() => {
    applyTheme(getTheme());
  });

  function applyTheme(themeId: string) {
    setTheme(themeId);
    currentTheme = getTheme();
  }

  function putDisplay(next: Partial<Display>) {
    display = { ...display, ...next };
    setDisplay(display);
  }

  async function putLayout(layout: SheetLayout) {
    userProfile.update((profile) => (profile ? { ...profile, preferences: { ...profile.preferences, sheet_layout: layout } } : profile));
    await putProfilePreferences({ ...$userProfile?.preferences, sheet_layout: layout }).catch((reason) => postNotice(reason instanceof Error ? reason.message : String(reason)));
  }
</script>

{#snippet row(label: string, hints: string[], chosen = 0)}
  <span class="set-words"><span class="set-label">{label}</span><span class="set-hint">{#each hints as hint, at (at)}<span aria-hidden={at !== chosen}>{hint}</span>{/each}</span></span>
{/snippet}

<BaseDialog bind:isOpen title="Appearance" description="Choose how Quillborne looks and reads; each choice takes hold the moment you make it." width="min(30rem, 94vw)">
  <div class="content">
    <section class="set-part" aria-labelledby="look-theme">
      <h3 class="set-head" id="look-theme">Theme</h3>
      <div class="realms" role="group" aria-label="Theme">
        {#each themes as theme (theme.id)}
          <button
            type="button"
            class="realm"
            class:realm-lit={currentTheme === theme.id}
            aria-pressed={currentTheme === theme.id}
            title={theme.description}
            onclick={() => applyTheme(theme.id)}
          >
            <span class="realm-glass" style:--realm-ground={theme.colors[2]} style:--realm-one={theme.colors[0]} style:--realm-two={theme.colors[1]} aria-hidden="true"></span>
            <span class="realm-name">{theme.name}</span>
          </button>
        {/each}
      </div>
      <p class="set-hint">{chosen?.description}. Kept on this device.</p>
    </section>

    <section class="set-part" aria-labelledby="look-reading">
      <h3 class="set-head" id="look-reading">Reading</h3>
      <div class="set-row">
        {@render row('Text size', ['Every word and figure in the app'])}
        <Dropdown
          id="look-text"
          label="Text size"
          value={display.text}
          options={TEXT_SIZES.map((one) => ({ value: one.id, label: one.title }))}
          onchange={(next) => putDisplay({ text: next as Display['text'] })}
        />
      </div>
    </section>

    <section class="set-part" aria-labelledby="look-marks">
      <h3 class="set-head" id="look-marks">Marks and motion</h3>
      <div class="set-row">
        {@render row('Flourishes', ['The leaf corners and the vine rails'])}
        <Switch label="Flourishes" on={display.flourish} onchange={(next) => putDisplay({ flourish: next })} />
      </div>
      <div class="set-row">
        {@render row('Motion', ['Fades, slides and hover changes'])}
        <Switch label="Motion" on={display.motion} onchange={(next) => putDisplay({ motion: next })} />
      </div>
      <div class="set-row">
        {@render row('Layout', SHEET_LAYOUTS.map((one) => one.note), SHEET_LAYOUTS.findIndex((one) => one.id === $sheetLayout))}
        <ToggleGroup label="Sheet layout">
          {#each SHEET_LAYOUTS as one (one.id)}
            <IconBtn title={one.title} active={$sheetLayout === one.id} onclick={() => putLayout(one.id)}>
              <Glyph name={one.id === 'sheet' ? 'alignjustify' : 'blocks'} />
            </IconBtn>
          {/each}
        </ToggleGroup>
      </div>
    </section>
  </div>
</BaseDialog>

<style>
  .content {
    display: flex;
    flex-direction: column;
  }

  .set-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding-block: var(--space-3);
  }

  .set-part + .set-part {
    border-block-start: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .set-head {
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
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-rows: auto auto;
    align-items: center;
    column-gap: var(--space-3);
    min-width: 0;
    padding-block: var(--space-1);
  }

  .set-words {
    display: contents;
  }

  .set-row > .set-words > .set-label {
    grid-column: 1;
    grid-row: 1;
  }

  .set-row > .set-words > .set-hint {
    display: grid;
    grid-column: 1;
    grid-row: 2;
  }

  .set-row > .set-words > .set-hint > * {
    grid-area: 1 / 1;
  }

  .set-row > .set-words > .set-hint > [aria-hidden='true'] {
    visibility: hidden;
  }

  .set-row > :global(:not(.set-words)) {
    grid-column: 2;
    grid-row: 1;
  }

  .set-label {
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .set-hint {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .realms {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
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
</style>
