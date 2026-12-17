<script lang="ts" module>
  import type { GlyphName } from './Glyph.svelte'

  export type TableColumn = {
    /** Row field the column reads, and what a sort is keyed on; `actions` is the trailing strip of row actions. */
    key: string
    /** Header text. */
    label: string
    /** Grid track of the column, such as `minmax(6em, 1fr)` or `max-content`. */
    width?: string
    /** Makes the header pressable to sort by this column. */
    sortable?: boolean
    /** How the cell draws its value: `tags` draws an array of words as chips, three then a count. */
    kind?: 'tags'
  }

  export type TableRow = {
    id: string
    /** Rows drawn under this one; a table whose rows carry kids is drawn as a tree. */
    kids?: TableRow[]
    /** Name the tree column writes in place of the cell snippet. */
    title?: string
    /** Mark the tree column draws before the name. */
    glyph?: GlyphName
    [key: string]: unknown
  }

  export type TableSort = { key: string; asc: boolean }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Chip from './Chip.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    columns,
    rows,
    selectedIds = new Set<string>(),
    glowIds = new Set<string>(),
    loading = false,
    emptyMessage = 'Nothing to list.',
    manualSort = false,
    sortKey: sortKeyGiven = null,
    sortDir: sortDirGiven = 'asc',
    onrow,
    onsort,
    cell,
    actions,
    expandedRowKeys = new Set<string>(),
    rowExpanded
  }: {
    /** The columns, in order; one keyed `actions` holds the row actions. */
    columns: TableColumn[]
    /** The rows drawn. */
    rows: TableRow[]
    /** Ids drawn with the selected ground, owned by the caller. */
    selectedIds?: Set<string>
    /** Ids whose first cell is drawn with the attuned glow on its text, owned by the caller. */
    glowIds?: Set<string>
    /** Draws placeholder rows shaped like the columns while there are no rows yet. */
    loading?: boolean
    /** Written when there are no rows and nothing loads. */
    emptyMessage?: string
    /** Hands sorting to the caller: rows keep the given order and a header press only runs onsort. */
    manualSort?: boolean
    /** The sorted column while the caller sorts. */
    sortKey?: string | null
    /** The direction while the caller sorts. */
    sortDir?: 'asc' | 'desc'
    /** Runs with the row the reader pressed; given, every row is in the tab order. */
    onrow?: (row: TableRow, event: MouseEvent | KeyboardEvent) => void
    /** Runs when a sortable header is pressed. */
    onsort?: (sort: TableSort) => void
    /** Draws a cell in place of the row's raw field. */
    cell?: Snippet<[key: string, row: TableRow]>
    /** Draws the row actions, each an IconBtn, in the `actions` column. */
    actions?: Snippet<[row: TableRow]>
    /** Row ids whose `rowExpanded` content shows beneath them, owned by the caller. */
    expandedRowKeys?: Set<string>
    /** Draws under an expanded row, across every column. */
    rowExpanded?: Snippet<[row: TableRow]>
  } = $props()

  const SKELETONS = Array.from({ length: 6 }, (_, at) => at)

  let ownKey = $state<string | null>(null)
  let ownAsc = $state(true)

  const sortKey = $derived(manualSort ? sortKeyGiven : ownKey)
  const ascending = $derived(manualSort ? sortDirGiven === 'asc' : ownAsc)
  const template = $derived(columns.map((column) => column.width ?? (column.key === 'actions' ? 'max-content' : 'minmax(0, 1fr)')).join(' '))
  const shown = $derived(order(rows))
  const tree = $derived(rows.some((row) => row.kids !== undefined))
  const branches = $derived(branchesOf(rows))
  let unfolded = $state<Set<string> | null>(null)
  const opened = $derived(unfolded ?? new Set(shown.filter((row) => (row.kids ?? []).length > 0).slice(0, 1).map((row) => row.id)))
  const allOpen = $derived(branches.length > 0 && branches.every((id) => opened.has(id)))
  const kept = new Set<string>()
  const seen = $derived.by(() => {
    for (const id of expandedRowKeys) kept.add(id)
    return new Set(kept)
  })

  function order(held: TableRow[]): TableRow[] {
    if (!sortKey || manualSort) return held
    const key = sortKey
    return [...held].sort((a, b) => compare(a[key], b[key]) * (ascending ? 1 : -1))
  }

  function branchesOf(held: TableRow[]): string[] {
    return held.flatMap((row) => ((row.kids ?? []).length > 0 ? [row.id, ...branchesOf(row.kids ?? [])] : []))
  }

  function countOf(held: TableRow[]): number {
    return held.reduce((sum, row) => sum + 1 + countOf(row.kids ?? []), 0)
  }

  function heldOf(held: TableRow[]): number {
    return held.reduce((sum, row) => sum + (expandedRowKeys.has(row.id) ? 1 : 0) + heldOf(row.kids ?? []), 0)
  }

  function toggle(id: string) {
    const next = new Set(opened)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    unfolded = next
  }

  function toggleAll() {
    unfolded = new Set(allOpen ? [] : branches)
  }

  function press(row: TableRow, event: MouseEvent | KeyboardEvent) {
    if ((row.kids ?? []).length > 0) toggle(row.id)
    else onrow?.(row, event)
  }

  function compare(a: unknown, b: unknown): number {
    if (Array.isArray(a) && Array.isArray(b)) return a.length - b.length
    if (typeof a === 'number' && typeof b === 'number') return a - b
    return String(a ?? '').localeCompare(String(b ?? ''))
  }

  function sortBy(column: TableColumn) {
    if (!column.sortable) return
    const asc = sortKey === column.key ? !ascending : true
    onsort?.({ key: column.key, asc })
    if (manualSort) return
    ownKey = column.key
    ownAsc = asc
  }

  function wordsOf(value: unknown): string[] {
    return Array.isArray(value) ? value.map(String).filter(Boolean) : []
  }

  function textOf(value: unknown): string {
    return value == null ? '' : String(value)
  }

  function onKey(row: TableRow, event: KeyboardEvent) {
    if (event.key !== 'Enter' || event.target !== event.currentTarget) return
    event.preventDefault()
    press(row, event)
  }
</script>

{#snippet heading(column: TableColumn)}
  {#if column.sortable}
    <button
      type="button"
      class="dnd-table-th dnd-table-th-sortable"
      class:dnd-table-th-on={sortKey === column.key}
      role="columnheader"
      aria-sort={sortKey === column.key ? (ascending ? 'ascending' : 'descending') : 'none'}
      onclick={() => sortBy(column)}
    >
      <span class="dnd-table-th-label">{column.label}</span>
      <span class="dnd-table-th-sort" aria-hidden="true">
        <Glyph name={sortKey === column.key && !ascending ? 'chevrondown' : 'chevronup'} />
      </span>
    </button>
  {:else}
    <div class="dnd-table-th" class:dnd-table-th-blank={!column.label} role="columnheader">
      <span class="dnd-table-th-label">{column.label}</span>
    </div>
  {/if}
{/snippet}

{#snippet line(row: TableRow, guides: boolean[], branch: boolean, open: boolean)}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
  <div
    class="dnd-table-row"
    class:dnd-table-row-selected={selectedIds.has(row.id)}
    class:dnd-table-row-glow={glowIds.has(row.id)}
    class:dnd-table-row-press={Boolean(onrow) || branch}
    class:dnd-table-row-branch={branch}
    role="row"
    aria-selected={selectedIds.has(row.id) || undefined}
    aria-expanded={branch ? open : undefined}
    tabindex={onrow || branch ? 0 : undefined}
    onclick={(event) => press(row, event)}
    onkeydown={(event) => onKey(row, event)}
  >
    {#each columns as column, at (column.key)}
      <div
        class="dnd-table-td"
        class:dnd-table-td-lead={at === 0}
        class:dnd-table-td-tree={tree && at === 0}
        class:dnd-table-td-actions={column.key === 'actions'}
        role="cell"
        data-label={column.label}
      >
        {#if tree && at === 0}
          <span class="dnd-table-node">
            {#each guides as through, level (level)}
              <span class="dnd-table-guide" class:dnd-table-guide-through={through} class:dnd-table-guide-elbow={level === guides.length - 1}></span>
            {/each}
            <span class="dnd-table-toggle" class:dnd-table-toggle-open={open}>
              {#if branch}
                <span class="dnd-table-chevron" class:dnd-table-chevron-closed={!open}>
                  <IconBtn
                    title={open ? `Fold ${row.title ?? ''}` : `Unfold ${row.title ?? ''}`}
                    tone="ink"
                    expanded={open}
                    onclick={(event) => {
                      event.stopPropagation()
                      toggle(row.id)
                    }}
                  >
                    <Glyph name="chevrondown" />
                  </IconBtn>
                </span>
              {/if}
            </span>
            <span class="dnd-table-stem">
              {#if row.glyph}<span class="dnd-table-glyph"><Glyph name={row.glyph} /></span>{/if}
              {#if row.title !== undefined}
                <span class="dnd-table-text">{row.title}</span>
              {:else if cell}
                {@render cell(column.key, row)}
              {/if}
            </span>
          </span>
        {:else if column.key === 'actions'}
          <span class="dnd-table-actions">{@render actions?.(row)}</span>
        {:else if cell}
          {@render cell(column.key, row)}
        {:else if column.kind === 'tags'}
          {@const words = wordsOf(row[column.key])}
          {#if words.length > 0}
            <span class="dnd-table-tags" title={words.join(', ')}>
              {#each words.slice(0, 3) as word (word)}<Chip still>#{word}</Chip>{/each}
              {#if words.length > 3}<Chip still>+{words.length - 3}</Chip>{/if}
            </span>
          {/if}
        {:else if textOf(row[column.key])}
          <span class="dnd-table-text">{textOf(row[column.key])}</span>
        {/if}
      </div>
    {/each}
  </div>
  {#if rowExpanded && !branch}
    <div class="dnd-table-unfold dnd-table-unfold-panel" class:dnd-table-unfold-open={expandedRowKeys.has(row.id)} role="row" inert={!expandedRowKeys.has(row.id)}>
      <div class="dnd-table-expanded" role="cell">
        {#if seen.has(row.id)}
          <div class="dnd-table-expanded-cell">{@render rowExpanded(row)}</div>
        {/if}
      </div>
    </div>
  {/if}
{/snippet}

{#snippet limb(row: TableRow, guides: boolean[])}
  {@const kids = order(row.kids ?? [])}
  {@const branch = kids.length > 0}
  {@const open = branch && opened.has(row.id)}
  {@render line(row, guides, branch, open)}
  {#if branch}
    <div class="dnd-table-unfold" class:dnd-table-unfold-open={open} inert={!open} style:--table-held={countOf(kids)} style:--table-panels={heldOf(kids)}>
      <div class="dnd-table-nest" role="rowgroup">
        {#each kids as kid, at (kid.id)}
          {@render limb(kid, [...guides, at < kids.length - 1])}
        {/each}
      </div>
    </div>
  {/if}
{/snippet}

<div class="dnd-table" class:dnd-table-tree={tree} style:--table-columns={template} style:--table-span={columns.length}>
  <div class="dnd-table-grid" role="table">
    <div class="dnd-table-head" role="row">
      {#each columns as column, at (column.key)}
        {#if tree && at === 0}
          <div class="dnd-table-th-tree">
            {@render heading(column)}
            {#if branches.length > 0}
              <IconBtn title={allOpen ? 'Collapse all' : 'Expand all'} tone="ink" onclick={toggleAll}>
                <Glyph name={allOpen ? 'chevronscollapse' : 'chevronsexpand'} />
              </IconBtn>
            {/if}
          </div>
        {:else}
          {@render heading(column)}
        {/if}
      {/each}
    </div>

    <div class="dnd-table-body" role="rowgroup" aria-busy={loading || undefined}>
      {#if loading && rows.length === 0}
        {#each SKELETONS as at (at)}
          <div class="dnd-table-row dnd-table-row-skeleton" role="row" aria-hidden="true">
            {#each columns as column (column.key)}
              <div class="dnd-table-td" role="cell"><span class="dnd-table-bone"></span></div>
            {/each}
          </div>
        {/each}
      {:else if rows.length === 0}
        <p class="dnd-table-empty">{emptyMessage}</p>
      {:else}
        {#each shown as row (row.id)}
          {@render limb(row, [])}
        {/each}
      {/if}
    </div>
  </div>
</div>

<style>
  .dnd-table {
    --table-rule: color-mix(in srgb, var(--ink) 3%, transparent);
    min-width: 0;
    width: 100%;
    max-width: 100%;
    container-type: inline-size;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-table-head > *,
  .dnd-table-td {
    position: relative;
    align-self: stretch;
  }

  .dnd-table-head > :not(:last-child)::after,
  .dnd-table-row > .dnd-table-td:not(:last-child)::after {
    content: '';
    position: absolute;
    inset-block: 0;
    inset-inline-end: calc(var(--space-4) / -2);
    width: var(--border-hair);
    background: var(--table-rule);
    pointer-events: none;
  }

  .dnd-table-grid {
    display: grid;
    grid-template-columns: var(--table-columns);
    column-gap: var(--space-4);
    min-width: 0;
  }

  .dnd-table-head,
  .dnd-table-body,
  .dnd-table-row {
    display: grid;
    grid-template-columns: subgrid;
    grid-column: 1 / -1;
    align-items: center;
    min-width: 0;
  }

  .dnd-table-head,
  .dnd-table-row {
    padding: 0 var(--space-3);
  }

  .dnd-table-head {
    position: sticky;
    top: 0;
    z-index: 1;
    background: var(--table-ground, var(--ground));
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-table-th {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-3) 0 var(--space-2);
    border: none;
    background: none;
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    text-align: start;
    color: var(--ink-faint);
  }

  .dnd-table-th-sortable {
    cursor: pointer;
    transition: color var(--speed) var(--ease);
  }

  .dnd-table-th-sortable:hover,
  .dnd-table-th-on {
    color: var(--ink-dim);
  }

  .dnd-table-th-sort {
    display: flex;
    opacity: 0;
    transition: opacity var(--speed) var(--ease);
  }

  .dnd-table-th-sortable:hover .dnd-table-th-sort,
  .dnd-table-th-on .dnd-table-th-sort {
    opacity: 1;
  }

  .dnd-table-th:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .dnd-table-th-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-table-row {
    min-height: 2.75rem;
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
    transition: background var(--speed) var(--ease);
  }

  .dnd-table-row-press {
    cursor: pointer;
  }

  .dnd-table-row-press:hover {
    background: var(--ground-veil);
  }

  .dnd-table-row-press:hover .dnd-table-td-lead {
    color: var(--metal-bright);
  }

  .dnd-table-row-glow > .dnd-table-td:first-child {
    color: var(--metal-bright);
    filter: var(--attuned-glow);
  }

  .dnd-table-row-selected,
  .dnd-table-row-selected:hover {
    background: var(--metal-wash);
  }

  .dnd-table-row:focus-visible {
    outline: none;
    border-radius: var(--radius-sm);
    box-shadow: var(--focus-ring);
  }

  .dnd-table-td {
    display: flex;
    align-items: center;
    min-width: 0;
    padding: var(--space-2) 0;
    font-family: var(--font-body);
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink-dim);
  }

  .dnd-table-td-lead {
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
    transition: color var(--speed) var(--ease);
  }

  .dnd-table-td-actions {
    justify-content: flex-end;
  }

  .dnd-table-unfold {
    --table-unfold: 0px;
    --table-row-most: calc(1lh + var(--table-pad, var(--space-2)) * 2 + var(--space-2));
    --table-panel-most: 300vh;
    display: grid;
    grid-template-columns: subgrid;
    grid-column: 1 / -1;
    min-width: 0;
    max-height: var(--table-unfold);
    overflow: hidden;
    transition: max-height 0.3s var(--ease);
  }

  .dnd-table-unfold-open {
    --table-unfold: calc(var(--table-held, 0) * var(--table-row-most) + var(--table-panels, 0) * var(--table-panel-most));
  }

  .dnd-table-unfold-panel.dnd-table-unfold-open {
    --table-unfold: var(--table-panel-most);
  }

  .dnd-table-nest {
    display: grid;
    grid-template-columns: subgrid;
    grid-column: 1 / -1;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .dnd-table-expanded,
  .dnd-table-empty {
    grid-column: 1 / -1;
  }

  .dnd-table-expanded {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .dnd-table-expanded-cell {
    min-width: 0;
    padding: var(--space-2) var(--space-3) var(--space-4);
    border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-table-tree {
    --table-pad: calc(var(--space-4) + var(--space-0));
    --table-step: 2.25rem;
    --table-guide: color-mix(in srgb, var(--ink) 14%, transparent);
  }

  .dnd-table-tree .dnd-table-th {
    padding-block: var(--space-1);
  }

  .dnd-table-th-tree {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-table-th-tree > :global(.dnd-iconbtn) {
    margin-inline-start: auto;
  }

  .dnd-table-tree .dnd-table-row {
    min-height: 0;
    align-items: stretch;
  }

  .dnd-table-tree .dnd-table-td {
    padding-block: var(--table-pad);
  }

  .dnd-table-tree .dnd-table-td-tree,
  .dnd-table-tree .dnd-table-td-actions {
    padding-block: 0;
  }

  .dnd-table-td-tree {
    align-items: stretch;
  }

  .dnd-table-node {
    display: flex;
    flex: 1;
    align-items: stretch;
    min-width: 0;
  }

  .dnd-table-guide,
  .dnd-table-toggle {
    position: relative;
    flex: none;
    width: var(--table-step);
  }

  .dnd-table-guide-through::before,
  .dnd-table-guide-elbow::before,
  .dnd-table-toggle-open::after {
    content: '';
    position: absolute;
    inset-block: 0 50%;
    inset-inline-start: calc(var(--table-step) / 2);
    width: var(--border-hair);
    background: var(--table-guide);
  }

  .dnd-table-guide-through::before {
    inset-block-end: calc(var(--border-hair) * -1);
  }

  .dnd-table-guide-elbow::after {
    content: '';
    position: absolute;
    inset-block-start: 50%;
    inset-inline: calc(var(--table-step) / 2) 0;
    height: var(--border-hair);
    background: var(--table-guide);
  }

  .dnd-table-toggle {
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .dnd-table-toggle-open::after {
    inset-block: calc(50% + var(--table-step) / 2) calc(var(--border-hair) * -1);
  }

  .dnd-table-chevron {
    display: flex;
    align-self: center;
  }

  .dnd-table-chevron :global(svg) {
    transition: transform var(--speed) var(--ease);
  }

  .dnd-table-chevron-closed :global(svg) {
    transform: rotate(-90deg);
  }

  .dnd-table-stem {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding-block: var(--table-pad);
    padding-inline-start: var(--space-1);
  }

  .dnd-table-glyph {
    display: flex;
    flex: none;
    color: var(--metal);
  }

  .dnd-table-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-table-tags {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
  }

  .dnd-table-actions {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }

  .dnd-table-bone {
    display: block;
    width: 70%;
    height: 0.75em;
    border-radius: var(--radius-pill);
    background: linear-gradient(90deg, var(--ground-raised) 0%, var(--ground-lift) 50%, var(--ground-raised) 100%) 0 0 / 200% 100%;
    animation: dnd-table-shimmer 1.4s ease-in-out infinite;
  }

  .dnd-table-row-skeleton:nth-child(even) .dnd-table-bone {
    width: 50%;
  }

  @keyframes dnd-table-shimmer {
    to {
      background-position: -200% 0;
    }
  }

  .dnd-table-empty {
    margin: 0;
    padding: var(--space-5) var(--space-3);
    color: var(--ink-faint);
  }

  @container (max-width: 40em) {
    .dnd-table-grid,
    .dnd-table-body {
      grid-template-columns: minmax(0, 1fr);
    }

    .dnd-table-head {
      display: none;
    }

    .dnd-table-row > .dnd-table-td:not(:last-child)::after {
      content: none;
    }

    .dnd-table-row {
      grid-template-columns: minmax(0, 1fr) max-content;
      grid-auto-flow: row dense;
      row-gap: var(--space-0);
      padding: var(--space-3);
    }

    .dnd-table-td {
      grid-column: 1;
      align-items: baseline;
      padding: 0;
      font-size: var(--text-sm);
      line-height: 1.5;
    }

    .dnd-table-td-lead {
      margin-block-end: var(--space-1);
    }

    .dnd-table-td-lead {
      font-size: var(--text-md);
    }

    .dnd-table-td-actions {
      grid-column: 2;
      grid-row: 1;
    }

    .dnd-table-td:not(.dnd-table-td-lead):not(.dnd-table-td-actions)::before {
      content: attr(data-label);
      flex: none;
      min-inline-size: 6rem;
      margin-inline-end: var(--space-3);
      font-family: var(--font-body);
      font-size: calc(var(--text-xs) * 0.86);
      font-weight: 500;
      letter-spacing: var(--tracking-caps);
      text-transform: uppercase;
      color: var(--ink-faint);
    }

    .dnd-table-td:not(.dnd-table-td-lead):not(.dnd-table-td-actions):empty {
      display: none;
    }

    .dnd-table-tree .dnd-table-row {
      padding-block: 0 var(--space-1);
    }

    .dnd-table-unfold {
      --table-row-most: calc(var(--table-span) * 1.5lh + var(--space-3));
    }

    .dnd-table-tree .dnd-table-td {
      padding-block: 0;
    }

    .dnd-table-tree .dnd-table-td-lead {
      margin-block-end: 0;
    }

    .dnd-table-tree .dnd-table-stem {
      padding-block: var(--space-1);
    }

    .dnd-table-guide::before,
    .dnd-table-guide::after,
    .dnd-table-toggle-open::after {
      content: none;
    }

    .dnd-table-tree .dnd-table-td:not(.dnd-table-td-tree):not(.dnd-table-td-actions) {
      padding-inline-start: calc(var(--table-step) * 2);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-table-bone {
      animation: none;
    }

    .dnd-table-unfold,
    .dnd-table-chevron :global(svg) {
      transition: none;
    }
  }
</style>
