<script lang="ts">
  import BaseDialog from './BaseDialog.svelte';
  import Portrait, { PORTRAIT_FRAMES, type PortraitFrame } from '$components/ui/Portrait.svelte';

  let {
    isOpen = $bindable(false),
    frame = $bindable(),
    src,
    alt
  }: {
    /** Whether the dialog is showing. */
    isOpen: boolean;
    /** The frame the portrait is traced in. */
    frame?: string;
    /** The picture to preview in every frame. */
    src?: string;
    /** Alternative text for the picture. */
    alt: string;
  } = $props();

  const taken = $derived<PortraitFrame>(PORTRAIT_FRAMES.find((choice) => choice.id === frame)?.id ?? 'arch');
</script>

<BaseDialog bind:isOpen title="Portrait frame" width="40rem">
  <div class="content">
    <p class="description">Choose the shape your portrait is shown in.</p>

    <div class="traces">
      {#each PORTRAIT_FRAMES as choice (choice.id)}
        <button
          type="button"
          class="trace"
          class:trace-lit={taken === choice.id}
          aria-pressed={taken === choice.id}
          onclick={() => (frame = choice.id)}
        >
          <Portrait {src} {alt} frame={choice.id} size="sm" />
          <span class="trace-name">
            {choice.title}
            {#if taken === choice.id}<span class="trace-mark" aria-hidden="true"></span>{/if}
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

  .traces {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(7.5rem, 100%), 1fr));
    gap: var(--space-3);
  }

  .trace {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-4) var(--space-3) var(--space-3);
    background: var(--ground-veil);
    border: none;
    border-radius: var(--radius-lg);
    color: var(--ink);
    font: inherit;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .trace:hover {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .trace:active {
    transform: scale(0.98);
  }

  .trace:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .trace-lit,
  .trace-lit:hover {
    background: var(--metal-wash);
  }

  .trace-name {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .trace-lit .trace-name {
    color: var(--metal-bright);
  }

  .trace-mark {
    inline-size: var(--space-2);
    block-size: var(--space-2);
    border-radius: var(--radius-pill);
    background: var(--metal);
  }
</style>
