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
          <span class="dnd-toast-mark"><Ornament name="skull" size="sm" tone="ember" /></span>
        {:else}
          <span class="dnd-toast-mark"><Ornament name="rosette" size="sm" tone="verdigris" /></span>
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
    gap: var(--space-3);
    width: min(28rem, calc(100vw - var(--space-5) * 2));
  }

  .dnd-toast {
    --toast-ink: var(--state-bad);
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border: var(--border-hair) solid color-mix(in srgb, var(--toast-ink) 55%, transparent);
    border-radius: var(--radius-sm);
    background:
      linear-gradient(180deg, color-mix(in srgb, var(--toast-ink) 22%, transparent), color-mix(in srgb, var(--toast-ink) 6%, transparent)),
      var(--texture-noise),
      var(--ground-deep);
    box-shadow: var(--bevel-down), var(--shadow-lg);
    animation: dnd-toast-in 0.2s ease-out;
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
    display: flex;
    flex: none;
  }

  .dnd-toast-text {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  :global(:root[data-design='plain']) .dnd-toast {
    border: none;
    border-radius: var(--radius-md);
    background: var(--ground);
    box-shadow: var(--shadow-lg);
  }

  :global(:root[data-design='plain']) .dnd-toast-mark :global(.dnd-ornament) {
    color: var(--toast-ink);
    filter: none;
  }
</style>
