<script lang="ts" module>
  import type { GlyphName } from './Glyph.svelte'

  export type TreeRow = {
    id: string
    title: string
    /** Secondary text written after the name. */
    mark?: string
    /** The mark drawn before the name; a row with kids draws the folder, the rest the file. */
    glyph?: GlyphName
    /** Draws the name and its mark struck through, a row about to be taken away. */
    struck?: boolean
    kids?: TreeRow[]
    [key: string]: unknown
  }

  export type TreeColumn = {
    /** Row field the column reads, and what a sort is keyed on; the first column is the tree column and reads the title. */
    key: string
    /** Header text. */
    label: string
    /** Grid track of the column, such as `minmax(6em, 1fr)` or `max-content`. */
    width?: string
    /** Makes the header pressable to sort by this column. */
    sortable?: boolean
  }

  export type TreeSort = { key: string; asc: boolean }
</script>

<script lang="ts">
  import { untrack, type Snippet } from 'svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Menu, { type MenuGroup } from './Menu.svelte'

  const {
    rows,
    on = '',
    search = '',
    columns = [],
    manualSort = false,
    sortKey: sortKeyGiven = null,
    sortDir: sortDirGiven = 'asc',
    onopen,
    ontoggle,
    onsort,
    cell,
    acts,
    onact,
    single = false
  }: {
    /** The rows drawn, each carrying its own kids under it. */
    rows: TreeRow[]
    /** The row being read, drawn as the current one; its ancestors open so it shows. */
    on?: string
    /** Case insensitive substring filter on row titles; a match is drawn flat, wherever it sits in the tree. */
    search?: string
    /** The columns after the tree column; the header row is drawn when one of them has a label, and none draws the tree alone. */
    columns?: TreeColumn[]
    /** Hands sorting to the caller: siblings keep the given order and a header press only runs onsort. */
    manualSort?: boolean
    /** The sorted column while the caller sorts. */
    sortKey?: string | null
    /** The direction while the caller sorts. */
    sortDir?: 'asc' | 'desc'
    /** Runs with the id of the row the reader pressed. */
    onopen: (id: string) => void
    /** Runs with the id of a row the reader unfolded or folded. */
    ontoggle?: (id: string) => void
    /** Runs when a sortable header is pressed. */
    onsort?: (sort: TreeSort) => void
    /** Draws the cell of a column after the tree column in place of the row's raw field. */
    cell?: Snippet<[key: string, row: TreeRow]>
    /** The actions a row offers, kept behind three dots that show at the row's end on hover and focus, and opened by a right click on the row. */
    acts?: (row: TreeRow) => MenuGroup[]
    /** Runs with the value of the action picked and its row. */
    onact?: (value: string, row: TreeRow) => void
    /** Opening a group shuts the other open groups beside it. */
    single?: boolean
  } = $props()

  let open = $state(new Set<string>())
  let ownKey = $state<string | null>(null)
  let ownAsc = $state(true)

  const wanted = $derived(search.trim().toLowerCase())
  const sortKey = $derived(manualSort ? sortKeyGiven : ownKey)
  const ascending = $derived(manualSort ? sortDirGiven === 'asc' : ownAsc)
  const template = $derived(
    (columns.length > 0 ? columns.map((column, at) => column.width ?? (at === 0 ? 'minmax(0, 1fr)' : 'max-content')).join(' ') : 'minmax(0, 1fr)') + (acts ? ' max-content' : '')
  )
  const shown = $derived(order(wanted ? flatten(rows) : rows))
  const flat = $derived(shown.every((row) => (row.kids ?? []).length === 0))

  $effect(() => {
    const trail = trailOf(rows, on)
    if (trail.length === 0) return
    open = new Set([...untrack(() => open), ...trail])
  })

  function flatten(held: TreeRow[]): TreeRow[] {
    return held.flatMap((row) => [...(row.title.toLowerCase().includes(wanted) ? [{ ...row, kids: [] }] : []), ...flatten(row.kids ?? [])])
  }

  function trailOf(held: TreeRow[], id: string, above: string[] = []): string[] {
    if (!id) return []
    for (const row of held) {
      if (row.id === id) return above
      const found = trailOf(row.kids ?? [], id, [...above, row.id])
      if (found.length > 0 || (row.kids ?? []).some((kid) => kid.id === id)) return found.length > 0 ? found : [...above, row.id]
    }
    return []
  }

  function valueOf(row: TreeRow, key: string): string {
    if (key === columns[0]?.key || !columns.length) return row.title
    const value = row[key]
    return value == null ? '' : String(value)
  }

  function order(held: TreeRow[]): TreeRow[] {
    const branches = held.filter((row) => (row.kids ?? []).length > 0)
    const leaves = held.filter((row) => (row.kids ?? []).length === 0)
    if (sortKey && !manualSort) {
      const key = sortKey
      const by = (a: TreeRow, b: TreeRow) => valueOf(a, key).localeCompare(valueOf(b, key)) * (ascending ? 1 : -1)
      branches.sort(by)
      leaves.sort(by)
    }
    return [...branches, ...leaves]
  }

  function getReach(held: TreeRow[]): number {
    return held.reduce((sum, row) => sum + 1 + (open.has(row.id) ? getReach(row.kids ?? []) : 0), 0)
  }

  function holdActs(node: HTMLElement) {
    const open = (event: MouseEvent) => {
      const more = node.querySelector<HTMLButtonElement>('.dnd-tree-more button')
      if (!more) return
      event.preventDefault()
      more.click()
    }
    node.addEventListener('contextmenu', open)
    return () => node.removeEventListener('contextmenu', open)
  }

  function getSiblings(held: TreeRow[], id: string): TreeRow[] {
    if (held.some((row) => row.id === id)) return held
    for (const row of held) {
      const found = getSiblings(row.kids ?? [], id)
      if (found.length > 0) return found
    }
    return []
  }

  function toggle(id: string) {
    const next = new Set(open)
    if (next.has(id)) next.delete(id)
    else {
      if (single) for (const row of getSiblings(rows, id)) next.delete(row.id)
      next.add(id)
    }
    open = next
    ontoggle?.(id)
  }

  function press(row: TreeRow, expandable: boolean) {
    if (expandable && !open.has(row.id)) toggle(row.id)
    onopen(row.id)
  }

  function sortBy(column: TreeColumn) {
    if (!column.sortable) return
    const asc = sortKey === column.key ? !ascending : true
    onsort?.({ key: column.key, asc })
    if (manualSort) return
    ownKey = column.key
    ownAsc = asc
  }

  function glyphOf(row: TreeRow, expandable: boolean, expanded: boolean): GlyphName {
    if (row.glyph) return row.glyph
    if (expandable) return expanded ? 'folderopen' : 'folder'
    return 'file'
  }
</script>

{#snippet limb(row: TreeRow, depth: number, guides: boolean[])}
  {@const kids = order(row.kids ?? [])}
  {@const expandable = kids.length > 0}
  {@const expanded = expandable && open.has(row.id)}

  <li class="dnd-tree-twig" style:--tree-depth={depth}>
    <div class="dnd-tree-row" class:dnd-tree-row-on={row.id === on} role="row" aria-current={row.id === on ? 'page' : undefined} {@attach acts ? holdActs : undefined}>
      <div class="dnd-tree-node" role="cell">
        {#each guides as _, level (level)}
          <span class="dnd-tree-guide"></span>
        {/each}
        {#if depth > 0 || !flat}
          <span class="dnd-tree-toggle">
            {#if expandable}
              <span class="dnd-tree-chevron" class:dnd-tree-chevron-closed={!expanded}>
                <IconBtn title={expanded ? `Fold ${row.title}` : `Unfold ${row.title}`} expanded={expanded} onclick={() => toggle(row.id)}>
                  <Glyph name="chevrondown" />
                </IconBtn>
              </span>
            {:else}
              <span class="dnd-tree-spacer"></span>
            {/if}
          </span>
        {/if}
        <button type="button" class="dnd-tree-stem" class:dnd-tree-stem-struck={row.struck} onclick={() => press(row, expandable)}>
          <span class="dnd-tree-glyph"><Glyph name={glyphOf(row, expandable, expanded)} /></span>
          <span class="dnd-tree-text">{row.title}</span>
          {#if row.mark}<span class="dnd-tree-meta">{row.mark}</span>{/if}
        </button>
      </div>
      {#each columns.slice(1) as column (column.key)}
        <div class="dnd-tree-cell" role="cell">
          {#if cell}{@render cell(column.key, row)}{:else}{valueOf(row, column.key)}{/if}
        </div>
      {/each}
      {#if acts}
        {@const groups = acts(row)}
        <div class="dnd-tree-more" role="cell">
          {#if groups.length > 0}
            <Menu label="Actions for {row.title}" glyph="morevert" {groups} onpick={(value) => onact?.(value, row)} />
          {/if}
        </div>
      {/if}
    </div>

    {#if expandable}
      <div class="dnd-tree-fold" class:dnd-tree-fold-open={expanded} inert={!expanded} style:--tree-reach={getReach(kids)}>
        <ul class="dnd-tree-nest">
          {#each kids as kid, at (kid.id)}
            {@render limb(kid, depth + 1, [...guides, at < kids.length - 1])}
          {/each}
        </ul>
      </div>
    {/if}
  </li>
{/snippet}

<div class="dnd-tree" class:dnd-tree-columned={columns.some((column) => column.label)} role="table" style:--tree-columns={template}>
  {#if columns.some((column) => column.label)}
    <div class="dnd-tree-head" role="row">
      {#each columns as column (column.key)}
        {#if column.sortable}
          <button
            type="button"
            class="dnd-tree-th dnd-tree-th-sortable"
            class:dnd-tree-th-on={sortKey === column.key}
            role="columnheader"
            aria-sort={sortKey === column.key ? (ascending ? 'ascending' : 'descending') : 'none'}
            onclick={() => sortBy(column)}
          >
            <span class="dnd-tree-th-label">{column.label}</span>
            <span class="dnd-tree-th-sort" aria-hidden="true">
              <Glyph name={sortKey === column.key && !ascending ? 'chevrondown' : 'chevronup'} />
            </span>
          </button>
        {:else}
          <div class="dnd-tree-th" role="columnheader"><span class="dnd-tree-th-label">{column.label}</span></div>
        {/if}
      {/each}
    </div>
  {/if}
  <ul class="dnd-tree-body" role="rowgroup">
    {#each shown as row (row.id)}
      {@render limb(row, 0, [])}
    {/each}
  </ul>
</div>

<style>
  .dnd-tree {
    --tree-row: 1.75em;
    --tree-pad: var(--space-2);
    --tree-step: 1.5em;
    display: grid;
    min-width: 0;
    font-size: var(--text-sm);
  }

  .dnd-tree-head,
  .dnd-tree-row {
    display: grid;
    grid-template-columns: var(--tree-columns);
    align-items: center;
    column-gap: var(--space-3);
    min-width: 0;
  }

  .dnd-tree-head {
    padding: 0 var(--space-2);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-tree-th {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-2) 0;
    border: none;
    background: none;
    font-family: var(--font-display);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    text-align: start;
    color: var(--ink-faint);
  }

  .dnd-tree-th-sortable {
    cursor: pointer;
    transition: color var(--speed) var(--ease);
  }

  .dnd-tree-th-sortable:hover,
  .dnd-tree-th-on {
    color: var(--ink-dim);
  }

  .dnd-tree-th-sort {
    display: flex;
    opacity: 0;
    transition: opacity var(--speed) var(--ease);
  }

  .dnd-tree-th-sortable:hover .dnd-tree-th-sort,
  .dnd-tree-th-on .dnd-tree-th-sort {
    opacity: 1;
  }

  .dnd-tree-th:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .dnd-tree-th-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-tree-body,
  .dnd-tree-nest {
    display: grid;
    gap: var(--space-0);
    margin: 0;
    padding: 0;
    min-width: 0;
    list-style: none;
  }

  .dnd-tree-twig {
    position: relative;
    isolation: isolate;
    display: grid;
    min-width: 0;
  }

  .dnd-tree-twig::before {
    content: '';
    position: absolute;
    inset: 0 calc(var(--tree-depth, 0) * var(--space-0)) calc(var(--tree-depth, 0) * var(--space-0));
    z-index: -1;
    border-radius: var(--radius-sm);
    background: transparent;
    transition: background-color var(--speed) var(--ease);
    pointer-events: none;
  }

  .dnd-tree-twig:has(> .dnd-tree-fold-open) {
    row-gap: var(--space-0);
  }

  .dnd-tree-twig:has(> .dnd-tree-fold-open)::before {
    background: var(--ground-veil);
  }

  .dnd-tree-columned .dnd-tree-row {
    padding: 0 var(--space-2);
    border-radius: 0;
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-tree-row {
    min-height: var(--tree-row);
  }

  .dnd-tree-node {
    display: flex;
    align-items: stretch;
    min-width: 0;
    min-height: var(--tree-row);
  }

  .dnd-tree-guide {
    flex: none;
    width: calc(var(--tree-step) + var(--tree-pad));
  }

  .dnd-tree-toggle {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--tree-step);
  }

  .dnd-tree-chevron {
    display: flex;
    align-items: center;
    justify-content: center;
    inline-size: 100%;
  }

  .dnd-tree-chevron :global(svg) {
    transition: transform var(--speed) var(--ease);
  }

  .dnd-tree-chevron > :global(.dnd-iconbtn),
  .dnd-tree-more :global(.dnd-iconbtn) {
    --icon-tone: var(--ink-faint);
  }

  .dnd-tree-chevron-closed :global(svg) {
    transform: rotate(-90deg);
  }

  .dnd-tree-spacer {
    width: var(--tree-step);
  }

  .dnd-tree-stem {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: 0 var(--space-2) 0 var(--tree-pad);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font-family: var(--font-body);
    font-size: inherit;
    text-align: start;
    font-weight: 600;
    color: var(--ink);
    cursor: pointer;
    transition: color var(--speed) var(--ease), background-color var(--speed) var(--ease);
  }

  .dnd-tree-glyph {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: var(--tree-step);
    color: var(--ink-faint);
    transition: color var(--speed) var(--ease);
  }

  .dnd-tree-glyph :global(svg) {
    width: 0.875em;
    height: 0.875em;
  }

  .dnd-tree-text {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-tree-stem:hover,
  .dnd-tree-stem:hover .dnd-tree-glyph {
    color: var(--metal-bright);
  }

  .dnd-tree-stem:hover {
    background: var(--ground-veil);
  }

  .dnd-tree-row-on .dnd-tree-stem,
  .dnd-tree-row-on .dnd-tree-stem:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-tree-row-on .dnd-tree-glyph {
    color: var(--metal-bright);
  }

  .dnd-tree-stem:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-tree-meta {
    flex: 0 9999 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-body);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-tree-stem-struck {
    text-decoration: line-through;
    opacity: 0.5;
  }

  .dnd-tree-more {
    --more-open: 0;
    display: flex;
    align-items: center;
    max-width: calc(var(--more-open) * 1.5em);
    margin-inline-start: calc(var(--space-3) * (var(--more-open) - 1));
    overflow: hidden;
    opacity: var(--more-open);
    transition: max-width var(--speed) var(--ease), margin var(--speed) var(--ease), opacity var(--speed) var(--ease);
  }

  .dnd-tree-row:hover .dnd-tree-more,
  .dnd-tree-row:focus-within .dnd-tree-more,
  .dnd-tree-more:has(:global([aria-expanded='true'])) {
    --more-open: 1;
  }

  .dnd-tree-cell {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }

  .dnd-tree-fold {
    --fold-open: 0;
    max-height: calc(var(--fold-open) * var(--tree-reach, 1) * (var(--tree-row) + var(--space-0)));
    overflow: hidden;
    transition: max-height 0.22s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-tree-fold-open {
    --fold-open: 1;
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-tree-fold,
    .dnd-tree-chevron :global(svg) {
      transition: none;
    }
  }
</style>
