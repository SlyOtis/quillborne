<script lang="ts">
  import { deleteNotice, notices } from '$lib/stores/ui.store'
  import Button from './Button.svelte'
  import Ornament from './Ornament.svelte'

  function raise(node: HTMLElement) {
    node.showPopover()
  }
</script>

{#if $notices.length}
  {#key $notices.at(-1)?.id}
  <div class="dnd-toasts" popover="manual" {@attach raise}>
    {#each $notices as notice (notice.id)}
      <div class="dnd-toast dnd-toast-{notice.tone}" role={notice.tone === 'bad' ? 'alert' : 'status'}>
        {#if notice.tone === 'bad'}
          <span class="dnd-toast-mark"><Ornament name="skull" tone="ember" /></span>
        {:else}
          <span class="dnd-toast-mark"><Ornament name="rosette" tone="verdigris" /></span>
        {/if}
        <p class="dnd-toast-text">{notice.text}</p>
        <Button variant="ghost" size="sm" onclick={() => deleteNotice(notice.id)}>Dismiss</Button>
      </div>
    {/each}
  </div>
  {/key}
{/if}

<style>
  .dnd-toasts {
    inset: auto;
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    overflow: visible;
    position: fixed;
    inset-inline-end: var(--space-5);
    inset-block-end: var(--space-5);
    z-index: 1000;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: var(--space-2);
    width: min(28rem, calc(100vw - var(--space-5) * 2));
  }

  .dnd-toast {
    --toast-ink: var(--state-bad);
    display: flex;
    align-items: center;
    gap: var(--space-3);
    max-width: 100%;
    padding: var(--space-1) var(--space-1) var(--space-1) var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--ground-lift);
    box-shadow: var(--shadow-lg);
    animation: dnd-toast-in var(--speed) var(--ease);
  }

  .dnd-toast-good {
    --toast-ink: var(--state-good);
  }

  @keyframes dnd-toast-in {
    from {
      opacity: 0;
      transform: translateY(var(--space-2));
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-toast {
      animation: none;
    }
  }

  .dnd-toast-mark {
    font-size: var(--text-lg);
    display: flex;
    flex: none;
    color: var(--toast-ink);
  }

  .dnd-toast-mark :global(.dnd-ornament) {
    color: var(--toast-ink);
  }

  .dnd-toast-text {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
    overflow-wrap: anywhere;
  }
</style>
