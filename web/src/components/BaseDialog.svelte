<script lang="ts">
  import { getContext, type Snippet } from 'svelte';
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Glyph from '$components/ui/Glyph.svelte';

  let {
    isOpen = $bindable(false),
    onClose,
    title = '',
    description = '',
    width = '600px',
    maxWidth = '90vw',
    maxHeight = '80vh',
    showCloseButton = true,
    backdrop = true,
    closeOnBackdropClick = true,
    closeOnEscape = true,
    place = 'center',
    padded = true,
    actions,
    head,
    children
  }: {
    isOpen: boolean;
    onClose?: () => void;
    title?: string;
    /** A line under the title saying what the dialog is for. */
    description?: string;
    width?: string;
    maxWidth?: string;
    maxHeight?: string;
    showCloseButton?: boolean;
    backdrop?: boolean;
    closeOnBackdropClick?: boolean;
    closeOnEscape?: boolean;
    place?: 'center' | 'top';
    /** Keeps the body inset with the head; false lets a body of full width bands pad itself. */
    padded?: boolean;
    /** The dialog's actions, drawn in the one foot under the body, aligned right with the confirming action last. */
    actions?: Snippet;
    /** Drawn in place of the title, such as an item's tile, name and actions; the title still names the dialog for a reader. */
    head?: Snippet;
    children?: Snippet;
  } = $props();

  let dialogElement = $state<HTMLDivElement>();

  const dialogContext = getContext('dialogState') as {
    setDialogState: (isOpen: boolean) => void;
  } | undefined;

  function closeDialog() {
    if (onClose) {
      onClose();
    } else {
      isOpen = false;
    }
  }

  function handleBackdropClick(event: MouseEvent) {
    if (closeOnBackdropClick && event.target === event.currentTarget) {
      closeDialog();
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (closeOnEscape && event.key === 'Escape') {
      event.preventDefault();
      closeDialog();
    }
  }

  $effect(() => {
    if (dialogContext) {
      dialogContext.setDialogState(isOpen);
    }
  });

  $effect(() => {
    if (isOpen && dialogElement && !dialogElement.contains(document.activeElement)) {
      dialogElement.focus();
    }
  });

  function raise(node: HTMLElement) {
    node.showPopover();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOpen}
  {#if backdrop}
    <button
      type="button"
      class="backdrop"
      aria-label="Close dialog"
      popover="manual"
      onclick={handleBackdropClick}
      {@attach raise}
    ></button>
  {/if}

  <div
    bind:this={dialogElement}
    class="dialog"
    class:dialog-top={place === 'top'}
    style="width: {width}; max-width: {maxWidth}; max-height: {maxHeight};"
    tabindex="-1"
    role="dialog"
    popover="manual"
    {@attach raise}
    aria-modal="true"
    aria-labelledby={title && !head ? 'dialog-title' : undefined}
    aria-label={head ? title || undefined : undefined}
    aria-describedby={description ? 'dialog-description' : undefined}
  >
    {#if title || head || showCloseButton}
      <div class="dialog-header">
        {#if head}
          {@render head()}
        {:else if title}
          <h2 id="dialog-title" class="dialog-title">{title}</h2>
        {/if}
        {#if showCloseButton}
          <IconBtn title="Close dialog" tone="bane" onclick={closeDialog}>
            <Glyph name="close" />
          </IconBtn>
        {/if}
      </div>
    {/if}

    {#if description}
      <p id="dialog-description" class="dialog-description">{description}</p>
    {/if}

    {#if children}
      <div class="dialog-content dnd-scroll" class:dialog-padded={padded}>
        {@render children()}
      </div>
    {/if}

    {#if actions}
      <footer class="dialog-foot">{@render actions()}</footer>
    {/if}
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    border: none;
    padding: 0;
    background: var(--shade);
    -webkit-backdrop-filter: blur(var(--space-1));
    backdrop-filter: blur(var(--space-1));
    cursor: default;
    animation: dialog-veil var(--speed) var(--ease);
  }

  .dialog {
    --dialog-shift: -50%;
    --dialog-arm: calc(var(--radius-md) * 4);
    position: fixed;
    inset: 50% auto auto 50%;
    height: auto;
    margin: 0;
    padding: 0;
    overflow: hidden;
    transform: translate(-50%, var(--dialog-shift));
    display: flex;
    flex-direction: column;
    color: inherit;
    background: var(--ground-raised);
    border: none;
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-lg);
    outline: none;
    animation: dialog-enter 0.22s var(--ease);
  }

  .dialog::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 1;
    border-radius: inherit;
    background: color-mix(in srgb, var(--metal) 55%, transparent);
    -webkit-mask:
      var(--frame-seal-tl) left top / var(--dialog-arm) no-repeat,
      var(--frame-seal-tr) right top / var(--dialog-arm) no-repeat,
      var(--frame-seal-br) right bottom / var(--dialog-arm) no-repeat,
      var(--frame-seal-bl) left bottom / var(--dialog-arm) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center top / calc(100% - 2 * var(--dialog-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center bottom / calc(100% - 2 * var(--dialog-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left center / var(--border-hair) calc(100% - 2 * var(--dialog-arm)) no-repeat,
      linear-gradient(var(--ink), var(--ink)) right center / var(--border-hair) calc(100% - 2 * var(--dialog-arm)) no-repeat;
    mask:
      var(--frame-seal-tl) left top / var(--dialog-arm) no-repeat,
      var(--frame-seal-tr) right top / var(--dialog-arm) no-repeat,
      var(--frame-seal-br) right bottom / var(--dialog-arm) no-repeat,
      var(--frame-seal-bl) left bottom / var(--dialog-arm) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center top / calc(100% - 2 * var(--dialog-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) center bottom / calc(100% - 2 * var(--dialog-arm)) var(--border-hair) no-repeat,
      linear-gradient(var(--ink), var(--ink)) left center / var(--border-hair) calc(100% - 2 * var(--dialog-arm)) no-repeat,
      linear-gradient(var(--ink), var(--ink)) right center / var(--border-hair) calc(100% - 2 * var(--dialog-arm)) no-repeat;
    pointer-events: none;
  }

  :global(:root[data-flourish='off']) .dialog {
    border: var(--border-hair) solid color-mix(in srgb, var(--metal) 30%, transparent);
  }

  :global(:root[data-flourish='off']) .dialog::after {
    display: none;
  }

  .dialog-top {
    top: 10vh;
    --dialog-shift: 0%;
  }

  .dialog-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-4) var(--space-3) var(--space-1) var(--space-5);
  }

  .dialog-header:has(+ .dialog-description) {
    padding-bottom: 0;
  }

  .dialog-header:has(> .dialog-title):has(+ .dialog-description) {
    align-items: flex-end;
  }

  .dialog-title {
    margin: 0;
    flex: 1;
    min-width: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    line-height: 1.2;
    color: var(--ink);
  }

  .dialog-description {
    margin: 0;
    padding: 0 var(--space-5) var(--space-2);
    font-size: var(--text-sm);
    line-height: 1.4;
    text-wrap: pretty;
    color: var(--ink-dim);
  }

  .dialog-header > :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-faint);
  }

  .dialog-header > :global(.dnd-iconbtn:hover:not(:disabled)) {
    --icon-tone: var(--ink);
  }

  .dialog-content {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .dialog-padded {
    padding: var(--space-2) var(--space-5) var(--space-4);
  }

  .dialog-foot {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    align-items: stretch;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-5) var(--space-4);
  }

  @media (max-width: 40rem) {
    .dialog-header {
      padding-inline-start: var(--space-4);
    }

    .dialog-description,
    .dialog-padded,
    .dialog-foot {
      padding-inline: var(--space-4);
    }
  }

  @keyframes dialog-veil {
    from {
      opacity: 0;
    }
  }

  @keyframes dialog-enter {
    from {
      opacity: 0;
      transform: translate(-50%, calc(var(--dialog-shift) + 2%)) scale(0.97);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .backdrop,
    .dialog {
      animation: none;
    }
  }
</style>
