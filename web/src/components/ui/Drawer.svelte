<script lang="ts">
  import type { Snippet } from 'svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Sidebar from './Sidebar.svelte'

  let {
    open = $bindable(false),
    title = '',
    children
  }: {
    /** Whether the drawer is showing; a press outside it or Escape closes it, and the press still reaches the page. */
    open?: boolean
    /** The name written at the head of the drawer. */
    title?: string
    /** What the drawer shows. */
    children?: Snippet
  } = $props()

  let panel = $state<HTMLDivElement>()
  let shown = $state(false)

  function close() {
    open = false
  }

  function shut(event: PointerEvent) {
    if (open && !(event.target instanceof Element && event.target.closest('[popover]'))) close()
  }

  function press(event: KeyboardEvent) {
    if (open && event.key === 'Escape') {
      event.preventDefault()
      close()
    }
  }

  function raise(node: HTMLElement) {
    node.showPopover()
  }

  $effect(() => {
    if (!open) {
      shown = false
      return
    }
    const frame = requestAnimationFrame(() => (shown = true))
    return () => cancelAnimationFrame(frame)
  })

  $effect(() => {
    if (open && panel && !panel.contains(document.activeElement)) panel.focus()
  })
</script>

<svelte:window onkeydown={press} onpointerdown={shut} />

{#if open}
  <div bind:this={panel} class="dnd-drawer" role="dialog" aria-label={title || undefined} tabindex="-1" popover="manual" {@attach raise}>
    <Sidebar side="end" open={shown} float run="var(--size-chat-max)">
      <div class="dnd-drawer-hold">
        <header class="dnd-drawer-head">
          {#if title}<h2 class="dnd-drawer-title">{title}</h2>{/if}
          <IconBtn title="Close {title || 'the drawer'}" tone="bane" onclick={close}>
            <Glyph name="close" size="sm" />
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
    box-shadow: var(--shadow-lg);
    outline: none;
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
