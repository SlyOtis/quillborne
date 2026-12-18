<script lang="ts">
  import { setContext, type Snippet } from 'svelte'

  const {
    side = 'start',
    open = false,
    float = false,
    run = '400px',
    children
  }: {
    /** Which edge the drawer slides in from. */
    side?: 'start' | 'end'
    /** Whether the drawer is showing. */
    open?: boolean
    /** Slides in over what lies under it, for a drawer that floats; without it the drawer is revealed by its column growing. */
    float?: boolean
    /** The width the content is laid out at, whatever the drawer is squeezed to. */
    run?: string
    /** What the drawer holds. */
    children?: Snippet
  } = $props()

  // What a drawer holds is not a page, so a Section in it sets no anchor a hash reaches.
  setContext('drawer', true)
</script>

<aside
  class="dnd-sidebar dnd-sidebar-{side}"
  class:dnd-sidebar-open={open}
  class:dnd-sidebar-float={float}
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
  }

  .dnd-sidebar-inner {
    position: absolute;
    inset-block: 0;
    width: min(var(--sidebar-run), 100vw);
  }

  .dnd-sidebar-start > .dnd-sidebar-inner {
    inset-inline-end: 0;
  }

  .dnd-sidebar-end > .dnd-sidebar-inner {
    inset-inline-start: 0;
  }

  .dnd-sidebar-float {
    transform: translateX(var(--sidebar-shift, 0));
    transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-sidebar-float.dnd-sidebar-start {
    --sidebar-shift: -100%;
  }

  .dnd-sidebar-float.dnd-sidebar-end {
    --sidebar-shift: 100%;
  }

  .dnd-sidebar-float.dnd-sidebar-open {
    --sidebar-shift: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-sidebar-float {
      transition: none;
    }
  }
</style>
