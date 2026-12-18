<script lang="ts" module>
  export type Crumb = {
    id: string
    title: string
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { shell } from '$lib/stores/ui.store'

  const {
    title,
    width = 'wide',
    flush = false,
    drawers = false,
    backdrop,
    nav,
    crown,
    band,
    tools,
    side,
    crumbs = [],
    oncrumb,
    onshare,
    loading = false,
    children
  }: {
    /** The name written on the bar beside the crest. */
    title: string
    /** Sets how far the content is allowed to run before it is held in the middle. */
    width?: 'narrow' | 'wide' | 'full'
    /** Drops the padding and the hold so the body fills the content edge to edge. */
    flush?: boolean
    /** Offers the navigator drawer at the start edge and the chat drawer at the end edge. */
    drawers?: boolean
    /** Painted across the content ground, under the page. */
    backdrop?: Snippet
    /** Controls placed on the bar after the name. */
    nav?: Snippet
    /** A full width head that scrolls away, drawn above the band. */
    crown?: Snippet
    /** A full width band that sticks once the crown has scrolled past. */
    band?: Snippet
    /** Screen actions placed on the bar before the profile chip. */
    tools?: Snippet
    /** What the page docks in the end drawer in place of the chat while the address holds `side`. */
    side?: Snippet
    /** The way to this page, drawn on the bar after back and forward; the page itself, its title, ends the trail and is never a crumb. */
    crumbs?: Crumb[]
    /** Runs with the id of the crumb pressed. Without it the crumbs are plain words. */
    oncrumb?: (id: string) => void
    /** Opens the sharing of the thing the page shows, from a share button after the trail; a page with nothing to share leaves it out. */
    onshare?: () => void
    /** Holds the page behind the frame's one page loader until the page's own data has loaded, then shows it whole. */
    loading?: boolean
    /** The scrolling body of the page. */
    children?: Snippet
  } = $props()

  $effect.pre(() => {
    const mine = { title, width, flush, drawers, backdrop, nav, crown, band, tools, side, crumbs, oncrumb, onshare, loading }
    shell.set(mine)
    return () =>
      shell.update((now) =>
        now === mine ? { ...now, backdrop: undefined, nav: undefined, crown: undefined, band: undefined, tools: undefined, side: undefined, crumbs: [], oncrumb: undefined, onshare: undefined, loading: false } : now
      )
  })
</script>

{@render children?.()}
