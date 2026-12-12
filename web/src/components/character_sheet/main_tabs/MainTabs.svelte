<script lang="ts">
  import {onDestroy, untrack, type Snippet} from "svelte";
  import {fly} from "svelte/transition";
  import {writable} from "svelte/store";

  let {
    initialTab,
    ...tabs
  }: {
    inventoryTab: Snippet,
    actionsTab: Snippet,
    spellsTab: Snippet,
    featsTab: Snippet,
    backgroundTab: Snippet,
    initialTab: string,
  } = $props();

  type Tabs = keyof typeof tabs

  const stored = localStorage.getItem('selectedTab')
  const selectedTab = writable(untrack(() => (stored && stored in tabs ? stored : initialTab)) as Tabs);

  const unsubscribe = selectedTab.subscribe(state => {
    localStorage.setItem('selectedTab', state)
  })

  onDestroy(() => unsubscribe())

  const tabList: { id: Tabs, title: string }[] = [
    {id: 'actionsTab', title: 'Actions'},
    {id: 'spellsTab', title: 'Spells'},
    {id: 'inventoryTab', title: 'Inventory'},
    {id: 'featsTab', title: 'Features'},
    {id: 'backgroundTab', title: 'Background'}
  ]

  function selectTab(e: Event, tab: Tabs) {
    e.stopPropagation()
    e.preventDefault()
    selectedTab.set(tab)
  }

  function stepTab(e: KeyboardEvent) {
    const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
    if (!step) return
    e.preventDefault()
    const at = tabList.findIndex(tab => tab.id === $selectedTab)
    const next = tabList[(at + step + tabList.length) % tabList.length].id
    selectedTab.set(next)
    document.getElementById(`tab-${next}`)?.focus()
  }
</script>

<div class="root">
    <div class="rail" role="tablist" aria-label="Character sheet">
        {#each tabList as tab (tab.id)}
            <button
                type="button"
                class="tab"
                class:tab-on={$selectedTab === tab.id}
                role="tab"
                id="tab-{tab.id}"
                aria-selected={$selectedTab === tab.id}
                aria-controls="panel-{tab.id}"
                tabindex={$selectedTab === tab.id ? 0 : -1}
                onclick={e => selectTab(e, tab.id)}
                onkeydown={stepTab}
            >
                {tab.title}
            </button>
        {/each}
    </div>
    <div
        class="content dnd-panel"
        role="tabpanel"
        id="panel-{$selectedTab}"
        aria-labelledby="tab-{$selectedTab}"
    >
        {#key $selectedTab}
            <div class="pane" in:fly={{ y: 8, duration: 180 }}>
                {@render tabs[$selectedTab]()}
            </div>
        {/key}
    </div>
</div>

<style>
    .root {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        min-height: 0;
        height: 100%;
        flex: 1;
    }

    .rail {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
    }

    .tab {
        min-width: 0;
        min-height: 2.25rem;
        padding: var(--space-1) var(--space-4);
        border: none;
        border-radius: var(--radius-pill);
        background: none;
        font-family: var(--font-body);
        font-size: var(--text-sm);
        font-weight: 600;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
        color: var(--ink-dim);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease), transform var(--speed) var(--ease);
    }

    .tab:hover:not(.tab-on) {
        background: color-mix(in srgb, var(--ink) 6%, transparent);
        color: var(--ink);
    }

    .tab:active {
        transform: scale(0.98);
    }

    .tab-on {
        background: var(--metal-wash);
        color: var(--metal-bright);
    }

    .tab:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .pane {
        display: flex;
        flex: 1;
        min-width: 0;
        min-height: 0;
    }

    .content {
        display: flex;
        flex: 1;
        width: 100%;
        min-height: 0;
        padding: var(--space-5);
        overflow-y: auto;
        overflow-x: hidden;
    }
</style>
