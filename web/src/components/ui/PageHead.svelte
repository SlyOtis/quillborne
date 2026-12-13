<script lang="ts" module>
  export type Crumb = {
    id: string
    title: string
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'

  const {
    title = '',
    count,
    description = '',
    crumbs = [],
    oncrumb,
    heading,
    actions,
    center,
    tools,
    view,
    bottom,
    banner,
    tab
  }: {
    /** The name of the page, written as the hero heading unless `heading` is given. */
    title?: string
    /** A figure written beside the heading. */
    count?: string | number
    /** A line under the centre that says what the page holds; */
    description?: string
    /** The way back, each a step the reader may press; the open page is the heading and never a crumb. */
    crumbs?: Crumb[]
    /** Runs with the id of the crumb pressed. Without it the crumbs are plain words. */
    oncrumb?: (id: string) => void
    /** Replaces the heading, for a title that is written in place. */
    heading?: Snippet
    /** The page's actions at the end of the title row, each once. */
    actions?: Snippet
    /** The centre under the title: the page's search. */
    center?: Snippet
    /** Controls at the start of the content row. */
    tools?: Snippet
    /** The view toggle and its options at the end of the content row. */
    view?: Snippet
    /** The strip along the bottom edge: the page tabs. */
    bottom?: Snippet
    /** The picture set behind the title, under a scrim that keeps the words readable. */
    banner?: Snippet
    /** A small control set centred under the head. */
    tab?: Snippet
  } = $props()

  const named = $derived(crumbs.filter((one) => one.title.trim()))
</script>

<header class="dnd-pagehead" class:dnd-pagehead-tabbed={Boolean(bottom)} class:dnd-pagehead-banner={Boolean(banner)}>
  {#if banner}
    <div class="dnd-pagehead-banner-clip" aria-hidden="true">{@render banner()}</div>
  {/if}

  {#if named.length > 0}
    <nav class="dnd-label dnd-pagehead-part dnd-pagehead-crumbs" aria-label="Where this sits">
      {#each named as step, index (step.id)}
        {#if index > 0}<span class="dnd-pagehead-crumb-mark" aria-hidden="true">/</span>{/if}
        {#if oncrumb}
          <button type="button" class="dnd-pagehead-crumb dnd-pagehead-crumb-step" onclick={() => oncrumb(step.id)}>{step.title}</button>
        {:else}
          <span class="dnd-pagehead-crumb">{step.title}</span>
        {/if}
      {/each}
    </nav>
  {/if}

  <div class="dnd-pagehead-line">
    <div class="dnd-pagehead-title">
      {#if heading}
        {@render heading()}
      {:else}
        <h1 class="dnd-heading dnd-heading-hero dnd-pagehead-name">{title}</h1>
      {/if}
      {#if count !== undefined}
        <span class="dnd-pagehead-count">{count}</span>
      {/if}
    </div>
    {#if actions}
      <span class="dnd-pagehead-acts">{@render actions()}</span>
    {/if}
  </div>

  {#if center}
    <div class="dnd-pagehead-part dnd-pagehead-center">{@render center()}</div>
  {/if}

  {#if description}
    <p class="dnd-pagehead-part dnd-pagehead-lede">{description}</p>
  {/if}

  {#if tools || view}
    <div class="dnd-pagehead-part dnd-pagehead-row">
      {#if tools}
        <div class="dnd-pagehead-tools">{@render tools()}</div>
      {/if}
      {#if view}
        <div class="dnd-pagehead-view">{@render view()}</div>
      {/if}
    </div>
  {/if}

  {#if bottom}
    <div class="dnd-pagehead-bottom">{@render bottom()}</div>
  {/if}

  {#if tab}
    <div class="dnd-pagehead-tab">{@render tab()}</div>
  {/if}
</header>

<style>
  .dnd-pagehead {
    --pagehead-hold: calc(var(--shell-hold-pad) + max(0rem, (100% - var(--shell-hold-max)) / 2));
    display: grid;
    align-content: center;
    gap: var(--space-3);
    min-width: 0;
    margin: 0;
    padding: var(--space-6) 0 var(--space-4);
  }

  .dnd-pagehead-banner {
    position: relative;
    isolation: isolate;
    padding-block: var(--space-8) var(--space-5);
  }

  .dnd-pagehead-banner-clip {
    position: absolute;
    inset: 0;
    z-index: -1;
    overflow: hidden;
    pointer-events: none;
    user-select: none;
  }

  .dnd-pagehead-banner-clip::after {
    content: "";
    position: absolute;
    inset: 0;
    background: color-mix(in srgb, var(--ground) 62%, transparent);
  }

  .dnd-pagehead-banner-clip > :global(*) {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }

  .dnd-pagehead-banner-clip :global(img) {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .dnd-pagehead-banner .dnd-pagehead-count,
  .dnd-pagehead-banner .dnd-pagehead-lede {
    color: var(--ink);
  }

  .dnd-pagehead-line,
  .dnd-pagehead-part,
  .dnd-pagehead-bottom {
    padding-inline: var(--pagehead-hold);
  }

  .dnd-pagehead-tabbed {
    padding-block-end: 0;
  }

  .dnd-pagehead-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3) var(--space-4);
    min-width: 0;
  }

  .dnd-pagehead-acts {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
  }

  .dnd-pagehead-title {
    display: flex;
    flex: 1 1 auto;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-3);
    min-width: 0;
  }

  .dnd-pagehead-name {
    margin: 0;
    min-width: 0;
    font-size: var(--text-2xl);
    overflow-wrap: anywhere;
  }

  .dnd-pagehead-count {
    flex: none;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .dnd-pagehead-part {
    min-width: 0;
  }

  .dnd-pagehead-crumbs {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    min-width: 0;
    margin: 0;
  }

  .dnd-pagehead-crumb {
    max-inline-size: 100%;
    padding: 0;
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font: inherit;
    letter-spacing: inherit;
    text-transform: inherit;
    color: var(--ink-faint);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dnd-pagehead-crumb-step {
    cursor: pointer;
    color: var(--metal);
    transition: color var(--speed) var(--ease);
  }

  .dnd-pagehead-crumb-step:hover {
    color: var(--metal-bright);
  }

  .dnd-pagehead-crumb-step:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-pagehead-crumb-mark {
    color: var(--ink-faint);
  }

  .dnd-pagehead-center {
    display: flex;
    min-width: 0;
  }

  .dnd-pagehead-center > :global(*) {
    flex: 0 1 calc(var(--space-8) * 5);
    min-width: 0;
  }

  .dnd-pagehead-lede {
    margin: 0;
    max-inline-size: var(--size-read-max);
    font-size: var(--text-md);
    color: var(--ink-dim);
  }

  .dnd-pagehead-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-width: 0;
  }

  .dnd-pagehead-tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .dnd-pagehead-view {
    display: flex;
    align-items: center;
    min-width: 0;
    margin-inline-start: auto;
  }

  .dnd-pagehead-bottom {
    min-width: 0;
    padding-block-start: var(--space-2);
  }

  .dnd-pagehead-tab {
    justify-self: center;
  }
</style>
