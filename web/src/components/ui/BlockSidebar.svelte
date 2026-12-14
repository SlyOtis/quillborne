<script lang="ts">
  import type { SlashCommand } from '@nimling/marblocks/svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    commands,
    onadd,
    ondrag,
    onclose
  }: {
    /** The blocks on offer, the slash commands of the editor they are put into. */
    commands: SlashCommand[]
    /** Runs with the command when an item is pressed without travelling. */
    onadd?: (command: SlashCommand) => void
    /** Runs with the pointer and the command once a press travels, so the host may begin a drag. */
    ondrag?: (event: PointerEvent, command: SlashCommand) => void
    /** Runs when the collapse action is pressed. */
    onclose?: () => void
  } = $props()

  const THRESHOLD = 4

  let start: { x: number; y: number; command: SlashCommand } | null = null
  let moved = false

  function press(event: PointerEvent, command: SlashCommand) {
    start = { x: event.clientX, y: event.clientY, command }
    moved = false
    document.addEventListener('pointermove', travel)
    document.addEventListener('pointerup', lift, { once: true })
  }

  function travel(event: PointerEvent) {
    if (!start || moved) return
    if (Math.hypot(event.clientX - start.x, event.clientY - start.y) <= THRESHOLD) return
    moved = true
    ondrag?.(event, start.command)
  }

  function lift() {
    document.removeEventListener('pointermove', travel)
    start = null
  }

  function choose(command: SlashCommand) {
    if (moved) {
      moved = false
      return
    }
    onadd?.(command)
  }
</script>

<div class="dnd-blocks">
  <header class="dnd-blocks-head">
    <span class="dnd-label dnd-blocks-name">Blocks</span>
    <IconBtn title="Collapse" onclick={() => onclose?.()}>
      <Glyph name="forward" size="sm" />
    </IconBtn>
  </header>

  <div class="dnd-blocks-groups">
      <section class="dnd-blocks-group">
        {#each commands as command (command.title)}
          <button
            type="button"
            class="dnd-blocks-item"
            onpointerdown={(event) => press(event, command)}
            onclick={() => choose(command)}
          >
            <span class="dnd-blocks-item-text">
              <span class="dnd-blocks-item-title">{command.title}</span>
              {#if command.description}
                <span class="dnd-blocks-item-desc">{command.description}</span>
              {/if}
            </span>
          </button>
        {/each}
      </section>
  </div>
</div>

<style>
  .dnd-blocks {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-width: 0;
    overflow: hidden;
    background: var(--ground-raised);
  }

  .dnd-blocks-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-blocks-name {
    color: var(--ink-dim);
  }

  .dnd-blocks-groups {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    flex: 1;
    min-height: 0;
    padding: var(--space-3) var(--space-2);
    overflow-y: auto;
    scrollbar-width: thin;
  }

  .dnd-blocks-group {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
  }

  .dnd-blocks-item {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-2);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    text-align: start;
    color: var(--ink-dim);
    cursor: grab;
    touch-action: none;
    transition: background var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-blocks-item:hover {
    background: var(--ground-veil);
    color: var(--ink);
  }

  .dnd-blocks-item:active {
    cursor: grabbing;
    transform: scale(0.98);
  }

  .dnd-blocks-item:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-blocks-item-text {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .dnd-blocks-item-title {
    font-size: var(--text-sm);
    color: inherit;
  }

  .dnd-blocks-item-desc {
    font-size: var(--text-xs);
    color: var(--ink-faint);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
