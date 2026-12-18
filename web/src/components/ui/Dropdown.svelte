<script lang="ts" module>
  export type DropdownOption = {
    value: string
    label: string
    /** Keeps the option as it is: it cannot be picked or dropped. */
    disabled?: boolean
    /** The heading the option is listed under. */
    group?: string
    /** A round portrait drawn before the label, the first letter standing in when it is empty; a person's face in a list of people. */
    image?: string
  }

  const SEEK_FROM = 8

  let opened = 0
</script>

<script lang="ts">
  import { onMount, tick } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import Portrait from './Portrait.svelte'

  let {
    label,
    id,
    value = $bindable(''),
    values,
    options,
    glyph,
    disabled = false,
    onchange,
    onpick
  }: {
    /** Reads as the accessible name and the native tooltip, and as the word on the button when nothing or several values are picked. */
    label: string
    /** Id of the button, for a label that points at it. */
    id?: string
    /** Value of the chosen option. */
    value?: string
    /** Values of the chosen options; given, the dropdown picks several and its list carries checks. */
    values?: string[]
    /** The options offered, in order. */
    options: DropdownOption[]
    /** The mark drawn before the chosen option's label. */
    glyph?: GlyphName
    /** Blocks the pick and dims the control. */
    disabled?: boolean
    /** Runs with the value of the option the reader picked. */
    onchange?: (value: string) => void
    /** Runs with the values picked once a check is turned. */
    onpick?: (values: string[]) => void
  } = $props()

  opened += 1
  const key = `dnd-dropdown-${opened}`

  let open = $state(false)
  let root = $state<HTMLElement>()
  let trigger = $state<HTMLButtonElement>()
  let panel = $state<HTMLElement>()
  let seek = $state<HTMLInputElement>()
  let list = $state<HTMLElement>()
  let hunt = $state('')
  let active = $state(0)
  let spot = $state({ edge: 0, left: 0, width: 0, above: false })

  const many = $derived(values !== undefined)
  const chosen = $derived(options.find((option) => option.value === value))
  const shown = $derived(many ? label : chosen?.label ?? label)
  const seeking = $derived(options.length >= SEEK_FROM)
  const wanted = $derived(hunt.trim().toLowerCase())
  const found = $derived(wanted ? options.filter((option) => option.label.toLowerCase().includes(wanted)) : options)

  function held(option: DropdownOption): boolean {
    return many ? (values ?? []).includes(option.value) : option.value === value
  }

  function place() {
    const box = trigger?.getBoundingClientRect()
    if (!box) return
    const below = window.innerHeight - box.bottom
    const above = below < window.innerHeight * 0.4 && box.top > below
    spot = { edge: above ? window.innerHeight - box.top : box.bottom, left: box.left, width: box.width, above }
  }

  async function show() {
    if (disabled) return
    if (open) {
      shut()
      return
    }
    place()
    hunt = ''
    active = Math.max(0, options.findIndex((option) => held(option)))
    open = true
    await tick()
    panel?.showPopover()
    const target = seek ?? list
    target?.focus()
    reveal()
  }

  function shut(back = false) {
    if (!open) return
    panel?.hidePopover()
    open = false
    if (back) trigger?.focus()
  }

  function choose(option: DropdownOption) {
    if (option.disabled) return
    if (many) {
      const picked = values ?? []
      onpick?.(picked.includes(option.value) ? picked.filter((one) => one !== option.value) : [...picked, option.value])
      return
    }
    value = option.value
    onchange?.(option.value)
    shut(true)
  }

  async function reveal() {
    await tick()
    panel?.querySelector(`#${key}-${active}`)?.scrollIntoView({ block: 'nearest' })
  }

  function step(by: number) {
    if (found.length === 0) return
    active = (active + by + found.length) % found.length
    reveal()
  }

  function onListKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown') step(1)
    else if (event.key === 'ArrowUp') step(-1)
    else if (event.key === 'Home') active = 0
    else if (event.key === 'End') active = Math.max(0, found.length - 1)
    else if (event.key === 'Enter') {
      if (found[active]) choose(found[active])
    } else if (event.key === 'Escape') shut(true)
    else if (event.key === 'Tab') shut()
    else return
    event.preventDefault()
  }

  function onTriggerKey(event: KeyboardEvent) {
    if (open || !['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) return
    event.preventDefault()
    show()
  }

  function onSeek(text: string) {
    hunt = text
    active = 0
  }

  function onDocumentDown(event: PointerEvent) {
    if (!open) return
    if (root?.contains(event.target as Node)) return
    shut()
  }

  function onScroll(event: Event) {
    if (!open || panel?.contains(event.target as Node)) return
    shut()
  }

  function onPanelClick(event: MouseEvent) {
    event.preventDefault()
  }

  onMount(() => {
    panel?.addEventListener('click', onPanelClick)
    document.addEventListener('pointerdown', onDocumentDown)
    window.addEventListener('scroll', onScroll, true)
    window.addEventListener('resize', place)
    return () => {
      panel?.removeEventListener('click', onPanelClick)
      document.removeEventListener('pointerdown', onDocumentDown)
      window.removeEventListener('scroll', onScroll, true)
      window.removeEventListener('resize', place)
    }
  })
</script>

<span bind:this={root} class="dnd-dropdown" class:dnd-dropdown-disabled={disabled} class:dnd-dropdown-open={open} class:dnd-dropdown-marked={Boolean(glyph)}>
  {#if glyph}<span class="dnd-dropdown-glyph"><Glyph name={glyph} /></span>{/if}
  <button
    bind:this={trigger}
    {id}
    type="button"
    class="dnd-dropdown-pick"
    role="combobox"
    aria-label={label}
    aria-haspopup="listbox"
    aria-expanded={open}
    aria-controls="{key}-list"
    title={label}
    {disabled}
    onclick={show}
    onkeydown={onTriggerKey}
  >
    <span class="dnd-dropdown-shown" class:dnd-dropdown-empty={!many && !chosen}>{shown}</span>
  </button>
  <span class="dnd-dropdown-chevron"><Glyph name="chevrondown" /></span>
  <div
    bind:this={panel}
    popover="manual"
    class="dnd-dropdown-panel"
    style:top={spot.above ? 'auto' : `calc(${spot.edge}px + var(--space-1))`}
    style:bottom={spot.above ? `calc(${spot.edge}px + var(--space-1))` : 'auto'}
    style:left="{spot.left}px"
    style:min-width="{spot.width}px"
  >
    {#if open}
      {#if seeking}
        <label class="dnd-dropdown-seek">
          <Glyph name="search" />
          <input
            bind:this={seek}
            type="text"
            placeholder="Search"
            aria-label="Search {label}"
            role="combobox"
            aria-expanded="true"
            aria-controls="{key}-list"
            aria-activedescendant={found[active] ? `${key}-${active}` : undefined}
            value={hunt}
            oninput={(event) => onSeek(event.currentTarget.value)}
            onkeydown={onListKey}
          />
        </label>
      {/if}
      <ul
        bind:this={list}
        id="{key}-list"
        class="dnd-dropdown-list"
        role="listbox"
        tabindex="-1"
        aria-label={label}
        aria-multiselectable={many}
        aria-activedescendant={found[active] ? `${key}-${active}` : undefined}
        onkeydown={onListKey}
      >
        {#each found as option, index (option.value)}
          {#if option.group && option.group !== found[index - 1]?.group}
            <li class="dnd-dropdown-group" role="presentation">{option.group}</li>
          {/if}
          <li
            id="{key}-{index}"
            class="dnd-dropdown-row"
            class:dnd-dropdown-row-active={index === active}
            class:dnd-dropdown-row-held={held(option)}
            class:dnd-dropdown-row-off={option.disabled}
            role="option"
            tabindex="-1"
            aria-selected={held(option)}
            aria-disabled={option.disabled}
            onpointermove={() => (active = index)}
            onclick={() => choose(option)}
            onkeydown={onListKey}
          >
            {#if option.image !== undefined}
              <span class="dnd-dropdown-row-face"><Portrait src={option.image} alt="" frame="round" size="fill" initial={option.label.charAt(0).toUpperCase()} /></span>
            {/if}
            <span class="dnd-dropdown-row-label">{option.label}</span>
            <span class="dnd-dropdown-row-mark">{#if held(option)}<Glyph name="check" />{/if}</span>
          </li>
        {:else}
          <li class="dnd-dropdown-none" role="presentation">Nothing matches</li>
        {/each}
      </ul>
    {/if}
  </div>
</span>

<style>
  .dnd-dropdown {
    --dropdown-row: 1.75em;
    position: relative;
    display: inline-flex;
    flex: none;
    align-items: center;
    min-width: 0;
    min-height: var(--dropdown-row);
    border-radius: var(--radius-pill);
    background: none;
    color: var(--ink-dim);
    font-size: var(--text-sm);
    transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-dropdown:hover,
  .dnd-dropdown-open {
    background: var(--ground-veil);
    color: var(--ink);
  }

  .dnd-dropdown-glyph,
  .dnd-dropdown-chevron {
    position: absolute;
    display: flex;
    pointer-events: none;
  }

  .dnd-dropdown-glyph {
    inset-inline-start: calc(var(--space-2) + var(--space-0));
    color: var(--metal);
  }

  .dnd-dropdown-chevron {
    inset-inline-end: var(--space-2);
    color: var(--ink-faint);
    transition: transform var(--speed) var(--ease);
  }

  .dnd-dropdown-open .dnd-dropdown-chevron {
    transform: rotate(180deg);
  }

  .dnd-dropdown-pick {
    display: flex;
    flex: 1;
    align-items: center;
    min-width: 0;
    min-height: var(--dropdown-row);
    padding: 0 calc(var(--space-4) + var(--space-2)) 0 calc(var(--space-2) + var(--space-0));
    border: none;
    border-radius: inherit;
    background: none;
    color: inherit;
    font-family: var(--font-body);
    font-size: inherit;
    font-weight: 500;
    line-height: 1;
    text-align: start;
    white-space: nowrap;
    cursor: pointer;
  }

  .dnd-dropdown-shown {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dnd-dropdown-empty {
    color: var(--ink-faint);
  }

  .dnd-dropdown-marked .dnd-dropdown-pick {
    padding-inline-start: calc(var(--space-5) + var(--space-2));
  }

  .dnd-dropdown-pick:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-dropdown-panel {
    position: fixed;
    inset: auto;
    flex-direction: column;
    gap: var(--space-0);
    max-width: min(28rem, 90vw);
    max-height: min(22rem, 45vh);
    margin: 0;
    padding: var(--space-0);
    border: none;
    border-radius: var(--radius-sm);
    background: var(--ground-deep);
    box-shadow: var(--shadow-float);
    color: var(--ink);
    overflow: hidden;
  }

  .dnd-dropdown-panel:popover-open {
    display: flex;
  }

  .dnd-dropdown-seek {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    padding: 0 var(--space-2);
    border-radius: calc(var(--radius-sm) / 2);
    background: var(--ground-veil);
    color: var(--ink-faint);
  }

  .dnd-dropdown-seek:focus-within {
    box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--metal) 45%, transparent);
  }

  .dnd-dropdown-panel .dnd-dropdown-seek input {
    flex: 1;
    width: auto;
    min-width: 0;
    min-height: 1.5rem;
    padding: 0;
    border: none;
    border-radius: 0;
    background: none;
    box-shadow: none;
    color: var(--ink);
    font-family: var(--font-body);
    font-size: var(--text-sm);
  }

  .dnd-dropdown-panel .dnd-dropdown-seek input:focus {
    outline: none;
    box-shadow: none;
  }

  .dnd-dropdown-list {
    display: grid;
    gap: var(--space-0);
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }

  .dnd-dropdown-list:focus {
    outline: none;
  }

  .dnd-dropdown-group {
    padding: var(--space-1) var(--space-2) var(--space-0);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-dropdown-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-0) var(--space-2);
    border-radius: calc(var(--radius-sm) / 2);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    color: var(--ink);
    cursor: pointer;
  }

  .dnd-dropdown-row-active {
    background: var(--ground-veil);
  }

  .dnd-dropdown-row-held {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-dropdown-row-off {
    color: var(--ink-faint);
    cursor: default;
  }

  .dnd-dropdown-row-face {
    display: flex;
    flex: none;
    block-size: calc(var(--size-icon) - var(--space-1));
    aspect-ratio: 1;
  }

  .dnd-dropdown-row-face :global(.dnd-portrait) {
    width: 100%;
    aspect-ratio: auto;
  }

  .dnd-dropdown-row-label {
    flex: 1;
    white-space: nowrap;
  }

  .dnd-dropdown-row-mark {
    display: flex;
    flex: none;
    width: var(--space-4);
    color: var(--metal);
  }

  .dnd-dropdown-none {
    padding: var(--space-0) var(--space-2);
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .dnd-dropdown-disabled {
    opacity: 0.4;
    pointer-events: none;
  }
</style>
