<script lang="ts">
  import type { Snippet } from 'svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import { detailView } from '$lib/dialogs/theme'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Sidebar from './Sidebar.svelte'

  let {
    open = $bindable(false),
    title = '',
    description = '',
    head,
    actions,
    children
  }: {
    /** Whether the detail is showing; a press outside it or Escape closes it, and the press still reaches the page. */
    open?: boolean
    /** The name written at the head of the detail, and its name for a reader when a head is drawn in its place. */
    title?: string
    description?: string
    /** Drawn in place of the title, such as an item's tile, name and actions, in the panel and the dialog alike. */
    head?: Snippet
    /** Buttons beside the title, before the close, in the panel and the dialog alike. */
    actions?: Snippet
    /** What the detail shows, the same in the panel and the dialog. */
    children?: Snippet
  } = $props()

  let panel = $state<HTMLDivElement>()
  const dialog = $derived($detailView === 'dialog')

  function close() {
    open = false
  }

  function shut(event: PointerEvent) {
    if (open && !dialog && !(event.target instanceof Element && event.target.closest('[popover]'))) close()
  }

  function press(event: KeyboardEvent) {
    if (open && !dialog && event.key === 'Escape') {
      event.preventDefault()
      close()
    }
  }

  function raise(node: HTMLElement) {
    node.showPopover()
  }

  $effect(() => {
    if (open && !dialog && panel && !panel.contains(document.activeElement)) panel.focus()
  })
</script>

<svelte:window onkeydown={press} onpointerdown={shut} />

{#snippet titled()}
  <span class="dnd-drawer-titled">
    <h2 class="dnd-drawer-title">{title}</h2>
    {@render actions?.()}
  </span>
{/snippet}

{#if dialog}
  <BaseDialog bind:isOpen={open} {title} {description} head={head ?? (actions ? titled : undefined)} width="min(var(--size-chat-max), 94vw)">
    {@render children?.()}
  </BaseDialog>
{:else}
  <div bind:this={panel} class="dnd-drawer" class:dnd-drawer-open={open} role="dialog" aria-label={title || undefined} tabindex="-1" popover="manual" {@attach raise}>
    <Sidebar side="end" {open} float run="var(--size-chat-max)">
      <div class="dnd-drawer-hold">
        <header class="dnd-drawer-head">
          {#if head}
            {@render head()}
          {:else if actions}
            {@render titled()}
          {:else if title}
            <h2 class="dnd-drawer-title">{title}</h2>
          {/if}
          <IconBtn title="Close {title || 'the drawer'}" tone="bane" onclick={close}>
            <Glyph name="close" />
          </IconBtn>
        </header>
        <div class="dnd-drawer-body dnd-scroll">
          {@render children?.()}
        </div>
      </div>
    </Sidebar>
  </div>
{/if}

<style>
  .dnd-drawer::backdrop {
    background: transparent;
  }

  .dnd-drawer {
    position: fixed;
    inset: 0 0 0 auto;
    display: grid;
    width: min(var(--size-chat-max), 100vw);
    height: 100%;
    margin: 0;
    padding: 0;
    border: none;
    background: transparent;
    overflow: hidden;
    outline: none;
    pointer-events: none;
  }

  .dnd-drawer-open {
    pointer-events: auto;
  }

  .dnd-drawer-hold {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }

  .dnd-drawer-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-drawer-titled {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-drawer-titled .dnd-drawer-title {
    flex: 1;
  }

  .dnd-drawer-title {
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-drawer-body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: var(--space-4);
  }
</style>
