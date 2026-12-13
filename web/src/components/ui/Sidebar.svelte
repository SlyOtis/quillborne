<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    side = 'start',
    open = false,
    run = '400px',
    children
  }: {
    /** Which edge the drawer slides in from. */
    side?: 'start' | 'end'
    /** Whether the drawer is showing. */
    open?: boolean
    /** The width the content is laid out at, whatever the drawer is squeezed to. */
    run?: string
    /** What the drawer holds. */
    children?: Snippet
  } = $props()
</script>

<aside
  class="dnd-sidebar dnd-sidebar-{side}"
  class:dnd-sidebar-open={open}
  style:--sidebar-run={run}
  aria-hidden={!open}
  inert={!open}
>
  <div class="dnd-sidebar-inner">{@render children?.()}</div>
</aside>

<style>
  .dnd-sidebar {
    position: relative;
    overflow: hidden;
    z-index: 10;
    background: var(--ground-raised);
    transform: translateX(var(--translate-x, 0));
    transition: transform 250ms var(--ease);
  }

  .dnd-sidebar-inner {
    position: absolute;
    inset-block: 0;
    width: min(var(--sidebar-run), 100vw);
  }

  .dnd-sidebar-start {
    --translate-x: -100%;
  }

  .dnd-sidebar-start > .dnd-sidebar-inner {
    inset-inline-end: 0;
  }

  .dnd-sidebar-end {
    --translate-x: 100%;
  }

  .dnd-sidebar-end > .dnd-sidebar-inner {
    inset-inline-start: 0;
  }

  .dnd-sidebar-open {
    --translate-x: 0;
    transform: none;
  }
</style>
