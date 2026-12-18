<script lang="ts">
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'

  const {
    stops,
    stop,
    onopen
  }: {
    /** Every place the bar can send the reader. */
    stops: readonly { id: string; label: string }[]
    /** The one the page is showing. */
    stop: string
    /** Runs with the stop the reader picked. */
    onopen: (stop: string) => void
  } = $props()

  let box = $state<HTMLElement>()
  let ghost = $state<HTMLElement>()
  let room = $state(0)
  let needed = $state(0)
  let open = $state(false)

  const tight = $derived(room > 0 && needed > room)
  const here = $derived(stops.find((entry) => entry.id === stop))

  function measure() {
    room = box?.clientWidth ?? 0
    needed = ghost?.scrollWidth ?? 0
  }

  $effect(() => {
    stops
    measure()
    document.fonts.ready.then(measure)
  })

  function pick(id: string) {
    open = false
    onopen(id)
  }

  function shut(event: KeyboardEvent) {
    if (event.key === 'Escape') open = false
  }
</script>

<svelte:window onkeydown={shut} onresize={measure} />

<div class="dnd-stops" bind:this={box}>
  <div class="dnd-stops-ghost" aria-hidden="true" bind:this={ghost}>
    {#each stops as entry (entry.id)}
      <span class="dnd-stops-stop">{entry.label}</span>
    {/each}
  </div>

  {#if tight}
    <IconBtn title="Sections" active={open} onclick={() => (open = !open)}>
      <Glyph name="menu" />
    </IconBtn>
    <span class="dnd-stops-here">{here?.label ?? ''}</span>

    {#if open}
      <div class="dnd-stops-drop">
        {#each stops as entry (entry.id)}
          <button
            type="button"
            class="dnd-stops-stop dnd-stops-pick"
            class:dnd-stops-stop-on={entry.id === stop}
            aria-current={entry.id === stop ? 'page' : undefined}
            onclick={() => pick(entry.id)}
          >
            {entry.label}
          </button>
        {/each}
      </div>
    {/if}
  {:else}
    {#each stops as entry (entry.id)}
      <button
        type="button"
        class="dnd-stops-stop"
        class:dnd-stops-stop-on={entry.id === stop}
        aria-current={entry.id === stop ? 'page' : undefined}
        onclick={() => onopen(entry.id)}
      >
        {entry.label}
      </button>
    {/each}
  {/if}
</div>

<style>
  .dnd-stops {
    font-size: 0.875rem;
    position: relative;
    container-type: inline-size;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    min-width: 0;
    height: 100%;
  }

  .dnd-stops-ghost {
    position: absolute;
    top: 0;
    left: 0;
    display: flex;
    gap: var(--space-2);
    visibility: hidden;
    pointer-events: none;
    white-space: nowrap;
  }

  .dnd-stops-stop {
    flex: none;
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-4);
    border: none;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--ink-dim);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    white-space: nowrap;
    cursor: pointer;
    transition: color var(--speed) var(--ease), background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .dnd-stops-stop:hover {
    background: color-mix(in srgb, var(--ink) 6%, transparent);
    color: var(--ink);
  }

  .dnd-stops-stop:active {
    transform: scale(0.98);
  }

  .dnd-stops-stop-on,
  .dnd-stops-stop-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-stops-stop:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-stops-here {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink);
  }

  @container (max-width: 5rem) {
    .dnd-stops-here {
      display: none;
    }
  }

  .dnd-stops-drop {
    position: absolute;
    top: 100%;
    left: 0;
    z-index: 30;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: calc(var(--space-8) * 2);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    box-shadow: var(--shadow-float);
  }

  .dnd-stops-pick {
    text-align: start;
  }
</style>
