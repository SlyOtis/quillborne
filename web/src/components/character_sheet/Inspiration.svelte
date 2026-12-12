<script lang="ts">
  import {getContext} from "svelte";
  import type {CharacterContext} from "$lib/types";

  const {info} = getContext<CharacterContext>('character')

  const spark = $derived(Number($info.inspiration))

  function toggle() {
    const wasInspired = $info.inspiration;

    info.update(state => ({
      ...state,
      inspiration: !state.inspiration
    }))

    window.dispatchEvent(new CustomEvent('playButtonClick'));

    if (!wasInspired) {
      window.dispatchEvent(new CustomEvent('playInspiration'));
      window.dispatchEvent(new CustomEvent('showFunnyText', {
        detail: { text: 'MEGA INSPIRED!!!', category: 'inspiration' }
      }));
    }
  }
</script>

<button
  type="button"
  class="spark"
  class:spark-lit={spark > 0}
  aria-pressed={spark > 0}
  title={spark > 0 ? 'Inspired. Press to spend it' : 'Not inspired. Press to grant inspiration'}
  onclick={toggle}
>
  <span class="spark-figure">{spark}</span>
  <span class="spark-word">Inspiration</span>
</button>

<style>
  .spark {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-block-size: 2.25rem;
    padding: var(--space-1) var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    color: var(--ink-dim);
    font: inherit;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .spark:hover {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
    color: var(--ink);
  }

  .spark:active {
    transform: scale(0.98);
  }

  .spark:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .spark-lit,
  .spark-lit:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .spark-figure {
    font-family: var(--font-figures);
    font-size: var(--text-md);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    line-height: 1;
  }

  .spark-word {
    font-size: var(--text-sm);
    font-weight: 600;
  }
</style>
