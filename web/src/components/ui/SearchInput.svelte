<script lang="ts">
  import { onMount } from 'svelte'
  import Glyph, { type GlyphName } from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Chip from './Chip.svelte'

  let {
    value = $bindable(''),
    tags = $bindable([]),
    options = [],
    placeholder = 'Search...',
    label = placeholder,
    variant = 'well',
    disabled = false,
    glyph = 'search',
    autofocus = false,
    onsearch,
    ontags
  }: {
    /** Current query text, bindable; the input is fully controlled by it. */
    value?: string
    /** The hash tags held inside the field before the text, bindable; a `#` typed in the text offers `options` to add one. */
    tags?: string[]
    /** The tags a `#` typed in the field offers. */
    options?: string[]
    /** Placeholder text for the empty field. */
    placeholder?: string
    /** The accessible name of the field. */
    label?: string
    /** `well` is the rounded pill; `band` runs edge to edge, square. */
    variant?: 'well' | 'band'
    /** Disables the native input and dims it. */
    disabled?: boolean
    /** The glyph drawn at the start of the field. */
    glyph?: GlyphName
    /** Focuses the input on mount. */
    autofocus?: boolean
    /** Fires with the query text on every keystroke and on clear. */
    onsearch?: (value: string) => void
    /** Fires with the tags whenever one is added or removed. */
    ontags?: (tags: string[]) => void
  } = $props()

  const ESCAPE_PAIR_MS = 400
  const menuId = $props.id()

  let lastEscape = 0
  let inputEl = $state<HTMLInputElement>()
  let at = $state(0)

  const token = $derived.by(() => {
    const cut = value.lastIndexOf('#')
    if (cut < 0 || /\s/.test(value.slice(cut))) return null
    return value.slice(cut + 1).toLowerCase()
  })
  const offered = $derived(token === null ? [] : options.filter((one) => !tags.includes(one) && one.toLowerCase().includes(token)))
  const pick = $derived(Math.min(at, Math.max(0, offered.length - 1)))

  function emit(next: string) {
    value = next
    onsearch?.(next)
  }

  function putTags(next: string[]) {
    tags = next
    ontags?.(next)
  }

  function addTag(tag: string) {
    putTags([...tags, tag])
    emit(value.slice(0, value.lastIndexOf('#')).trimEnd())
    inputEl?.focus()
  }

  function removeTag(tag: string) {
    putTags(tags.filter((one) => one !== tag))
  }

  function onInput(event: Event) {
    lastEscape = 0
    at = 0
    emit((event.currentTarget as HTMLInputElement).value)
  }

  function clear() {
    emit('')
    if (tags.length > 0) putTags([])
    inputEl?.focus()
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Backspace' && !value && tags.length > 0) {
      event.preventDefault()
      removeTag(tags[tags.length - 1])
      return
    }
    if (offered.length > 0 && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      event.preventDefault()
      at = (pick + (event.key === 'ArrowDown' ? 1 : offered.length - 1)) % offered.length
      return
    }
    if (offered.length > 0 && event.key === 'Enter') {
      event.preventDefault()
      addTag(offered[pick])
      return
    }
    if (event.key !== 'Escape' || event.repeat) return
    const now = Date.now()
    const paired = now - lastEscape <= ESCAPE_PAIR_MS
    lastEscape = paired ? 0 : now
    if (!paired || (!value && tags.length === 0)) return
    event.preventDefault()
    clear()
  }

  export function focus() {
    inputEl?.focus()
  }

  onMount(() => {
    if (!autofocus || !inputEl) return
    inputEl.focus()
    inputEl.setSelectionRange(value.length, value.length)
  })
</script>

<div class="dnd-searchinput dnd-searchinput-{variant}" class:dnd-searchinput-off={disabled} class:dnd-searchinput-tagged={tags.length > 0}>
  <span class="dnd-searchinput-glyph"><Glyph name={glyph} /></span>
  {#each tags as tag (tag)}
    <Chip glyph="tag" on onclick={() => removeTag(tag)}>#{tag}</Chip>
  {/each}
  <input
    bind:this={inputEl}
    class="dnd-searchinput-field"
    type="text"
    role="combobox"
    aria-autocomplete="list"
    aria-expanded={offered.length > 0}
    aria-controls={menuId}
    {value}
    placeholder={tags.length > 0 ? '' : placeholder}
    aria-label={label}
    {disabled}
    oninput={onInput}
    onkeydown={onKeydown}
  />
  {#if value || tags.length > 0}
    <IconBtn title="Clear" tone="ink" {disabled} onclick={clear}>
      <Glyph name="close" />
    </IconBtn>
  {/if}
  {#if offered.length > 0}
    <ul class="dnd-searchinput-menu" id={menuId} role="listbox" aria-label="Tags">
      {#each offered as one, index (one)}
        <li>
          <button
            type="button"
            class="dnd-searchinput-option"
            class:dnd-searchinput-option-on={index === pick}
            role="option"
            aria-selected={index === pick}
            onmousedown={(event) => event.preventDefault()}
            onclick={() => addTag(one)}
          >
            <Glyph name="tag" />
            #{one}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .dnd-searchinput {
    font-size: 0.875rem;
    position: relative;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    width: 100%;
    min-width: 0;
    min-height: 2.25rem;
    padding: 0 var(--space-1) 0 var(--space-3);
    background: var(--ground-veil);
    border: none;
    border-radius: var(--radius-md);
    color: var(--ink);
    transition: background-color var(--speed) var(--ease), box-shadow var(--speed) var(--ease);
  }

  .dnd-searchinput:hover:not(:focus-within):not(.dnd-searchinput-off) {
    background: color-mix(in srgb, var(--ink) 8%, transparent);
  }

  .dnd-searchinput:focus-within {
    background: color-mix(in srgb, var(--ink) 10%, transparent);
  }

  .dnd-searchinput-tagged {
    padding-block: var(--space-1);
    border-radius: var(--radius-lg);
  }

  .dnd-searchinput-band {
    padding-inline: var(--space-4);
    border-radius: 0;
  }

  .dnd-searchinput-band:focus-within {
    box-shadow: inset 0 0 0 var(--border-width) color-mix(in srgb, var(--metal) 60%, transparent);
  }

  .dnd-searchinput-menu {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    z-index: 2;
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    max-height: calc(var(--space-8) * 4);
    margin: var(--space-1) 0 0;
    padding: var(--space-1);
    list-style: none;
    overflow-y: auto;
    background: var(--ground-deep);
    border-radius: var(--radius-sm);
    box-shadow: var(--shadow-float);
  }

  .dnd-searchinput-option {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    padding: var(--space-1) var(--space-3);
    border: none;
    border-radius: var(--radius-md);
    background: none;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    text-align: start;
    color: var(--ink);
    cursor: pointer;
  }

  .dnd-searchinput-option > :global(svg) {
    flex: none;
    color: var(--metal);
  }

  .dnd-searchinput-option:hover {
    background: var(--ground-veil);
  }

  .dnd-searchinput-option-on,
  .dnd-searchinput-option-on:hover {
    background: var(--metal-wash);
    color: var(--metal-bright);
  }

  .dnd-searchinput-off {
    opacity: 0.55;
    cursor: not-allowed;
  }

  .dnd-searchinput-glyph {
    display: flex;
    flex: none;
    color: var(--ink-faint);
    pointer-events: none;
  }

  .dnd-searchinput-field {
    flex: 1 1 4em;
    min-width: 0;
    padding: var(--space-1) 0;
    border: none;
    border-radius: 0;
    background: transparent;
    box-shadow: none;
    font-family: var(--font-body);
    font-size: var(--text-sm);
    line-height: 1.4;
    color: inherit;
    caret-color: var(--metal);
  }

  .dnd-searchinput-field::placeholder {
    color: var(--ink-faint);
  }

  .dnd-searchinput-field:focus {
    outline: none;
    box-shadow: none;
  }

  .dnd-searchinput-field:disabled {
    cursor: not-allowed;
  }

  .dnd-searchinput-field:focus-visible {
    outline: none;
    color: var(--metal-bright);
  }
</style>
