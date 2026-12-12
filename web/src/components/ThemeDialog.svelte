<script lang="ts">
  import { onMount } from 'svelte';
  import BaseDialog from './BaseDialog.svelte';
  import { availableThemes, getTheme, setTheme } from '$lib/dialogs/theme';

  let { isOpen = $bindable(false) } = $props();

  let currentTheme = $state(getTheme());

  const themes = availableThemes;

  onMount(() => {
    applyTheme(getTheme());
  });

  function applyTheme(themeId: string) {
    setTheme(themeId);
    currentTheme = getTheme();
  }
</script>

<BaseDialog bind:isOpen title="Theme" width="40rem">
  <div class="content">
    <p class="description">Choose how the table looks. The choice is kept on this device.</p>

    <div class="realms">
      {#each themes as theme}
        <button
          type="button"
          class="realm"
          class:realm-lit={currentTheme === theme.id}
          aria-pressed={currentTheme === theme.id}
          onclick={() => applyTheme(theme.id)}
        >
          <span class="realm-glass" style:--realm-ground={theme.colors[2]}>
            {#each theme.colors.slice(0, 2) as color}
              <span class="realm-hue" style:--realm-hue={color}></span>
            {/each}
          </span>

          <span class="realm-text">
            <span class="realm-name">
              {theme.name}
              {#if currentTheme === theme.id}<span class="realm-mark" aria-hidden="true"></span>{/if}
            </span>
            <span class="realm-note">{theme.description}</span>
          </span>
        </button>
      {/each}
    </div>
  </div>
</BaseDialog>

<style>
  .content {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    padding: var(--space-5);
  }

  .description {
    margin: 0;
    color: var(--ink-dim);
    font-size: var(--text-sm);
  }

  .realms {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(9rem, 100%), 1fr));
    gap: var(--space-3);
  }

  .realm {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-2) var(--space-3);
    background: var(--ground-veil);
    border: none;
    border-radius: var(--radius-lg);
    color: var(--ink);
    font: inherit;
    text-align: start;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .realm:hover {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .realm:active {
    transform: scale(0.98);
  }

  .realm:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .realm-lit,
  .realm-lit:hover {
    background: var(--metal-wash);
  }

  .realm-glass {
    display: flex;
    align-items: flex-end;
    gap: var(--space-2);
    block-size: clamp(3rem, 8vw, 4.5rem);
    padding: var(--space-3);
    border-radius: var(--radius-md);
    background: var(--realm-ground);
  }

  .realm-hue {
    inline-size: var(--space-5);
    block-size: var(--space-5);
    border-radius: var(--radius-pill);
    background: var(--realm-hue);
  }

  .realm-text {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding-inline: var(--space-2);
  }

  .realm-name {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .realm-lit .realm-name {
    color: var(--metal-bright);
  }

  .realm-mark {
    inline-size: var(--space-2);
    block-size: var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--metal);
  }

  .realm-note {
    color: var(--ink-dim);
    font-size: var(--text-xs);
    line-height: 1.4;
  }
</style>
