<script lang="ts" module>
  import type { MapMarkerKind } from '$lib/api/types'

  export const FAMILIES: { name: string; kinds: MapMarkerKind[] }[] = [
    { name: 'Settlements', kinds: ['region', 'city', 'town', 'village', 'camp', 'market'] },
    { name: 'Strongholds', kinds: ['keep', 'tower', 'temple', 'shrine', 'inn', 'forge'] },
    { name: 'Depths', kinds: ['dungeon', 'cave', 'ruin', 'grave', 'portal', 'bridge'] },
    { name: 'Wilds', kinds: ['forest', 'mountain', 'swamp', 'lake', 'harbour', 'road'] },
    { name: 'Marks', kinds: ['npc', 'battle', 'danger', 'treasure', 'note'] }
  ]

  export const KINDS: MapMarkerKind[] = FAMILIES.flatMap((family) => family.kinds)

  /** Whether a press on a pin of this map opens its editor: the tools stand open or edit mode is on. */
  export function getPinEditing(search: URLSearchParams, id: string): boolean {
    return search.get('tools') === id || search.get('edit') === id
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { MapMarker } from '$lib/api/types'
  import { collapse } from '$lib/collapse'
  import { putQuery, query } from '$lib/navigation'
  import Button from './Button.svelte'
  import SearchInput from './SearchInput.svelte'
  import Field from './Field.svelte'
  import Fold from './Fold.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Menu from './Menu.svelte'
  import Tree from './Tree.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import MapIcon from '$components/campaign/MapIcon.svelte'

  const {
    id,
    pins = false,
    markers = [],
    placing = null,
    marker = null,
    onkind,
    onput,
    onremove,
    onclose,
    onpin,
    actions,
    editor,
    foot,
    children
  }: {
    /** The map the tools work on; the panel stands open while the address names it under `tools`. */
    id: string
    /** Offers the pins to drop, for a reader who may write the map's pins. */
    pins?: boolean
    /** The pins on the map, listed to open one in the editor. */
    markers?: MapMarker[]
    /** The pin kind the next click on the map drops, lit among the kinds. */
    placing?: MapMarkerKind | null
    /** The pin the editor is open on. */
    marker?: MapMarker | null
    /** Runs with the kind pressed among the pins to drop. */
    onkind?: (kind: MapMarkerKind) => void
    /** Runs with what changed on the open pin. */
    onput?: (updates: Partial<MapMarker>) => void
    /** Takes the open pin off the map. */
    onremove?: () => void
    /** Closes the pin editor. */
    onclose?: () => void
    /** Opens the editor on the pin pressed in the list. */
    onpin?: (pinId: string) => void
    /** Controls set in the panel's head before its fold. */
    actions?: Snippet
    /** The fields of the open pin that only this map knows, under its own. */
    editor?: Snippet<[MapMarker]>
    /** The open pin's acts that only this map knows, in the dialog's foot before Done. */
    foot?: Snippet<[MapMarker]>
    /** The map's own tools, folds after the pins. */
    children?: Snippet
  } = $props()

  const open = $derived($query.get('tools') === id)
  const editing = $derived($query.get('edit') === id)
  const iconSearch = $derived($query.get('iconSearch') ?? '')

  function toggle() {
    putQuery({ tools: open ? null : id })
  }

  let dropOpen = $state(true)
  let listOpen = $state(true)
</script>

<div class="dnd-maptools" role="region" aria-label="Map tools">
  <header class="dnd-maptools-head">
    <Glyph name="wrench" />
    <span class="dnd-maptools-title">Map tools</span>
    {@render actions?.()}
    <IconBtn title={editing ? 'Stop editing the pins' : 'Edit the pins on a press'} active={editing} onclick={() => putQuery({ edit: editing ? null : id })}>
      <Glyph name="edit" />
    </IconBtn>
    <IconBtn title={open ? 'Collapse the tools' : 'Expand the tools'} expanded={open} onclick={toggle}>
      <Glyph name="chevrondown" />
    </IconBtn>
  </header>

  <div class="dnd-maptools-fold" use:collapse={{ open }}>
    <div class="dnd-scroll dnd-maptools-body" inert={!open}>
      {#if pins}
        <Fold title="Drop a pin" glyph="add" variant="row" open={dropOpen} ontoggle={() => (dropOpen = !dropOpen)}>
          {#each FAMILIES as family (family.name)}
            <p class="dnd-maptools-family">{family.name}</p>
            <div class="dnd-maptools-kinds">
              {#each family.kinds as kind (kind)}
                <IconBtn title="Place a {kind} pin" active={placing === kind} onclick={() => onkind?.(kind)}>
                  <MapIcon {kind} size={18} />
                </IconBtn>
              {/each}
            </div>
          {/each}
          {#if placing}
            <p class="dnd-maptools-note">Click the map to drop a {placing} pin at the current zoom.</p>
          {/if}
        </Fold>

        <Fold title="Pins" glyph="mappin" variant="row" count={markers.length} empty={markers.length === 0} open={listOpen} ontoggle={() => (listOpen = !listOpen)}>
          <Tree rows={markers.map((one) => ({ id: one.id, title: one.title, mark: one.kind, glyph: 'mappin' }))} on={marker?.id ?? ''} onopen={(pinId) => onpin?.(pinId)} />
        </Fold>
      {/if}

      {@render children?.()}
    </div>
  </div>
</div>

{#if marker}
  <BaseDialog isOpen title={marker.title} description="Name this pin, say what is here and pick its icon; each change is kept on the map as you make it." onClose={() => onclose?.()}>
    {#snippet head()}
      <span class="dnd-maptools-dialog-head">
        <span class="dnd-maptools-dialog-mark"><MapIcon kind={marker.kind} /></span>
        <h2 class="dnd-maptools-dialog-name">{marker.title}</h2>
        <Menu label="More for {marker.title}" glyph="morevert" groups={[{ title: marker.title, items: [{ value: 'remove', label: 'Remove the pin' }] }]} onpick={() => onremove?.()} />
      </span>
    {/snippet}
    <div class="dnd-maptools-form">
      <Field label="Title" id="pin-title-{id}">
        <input id="pin-title-{id}" value={marker.title} onchange={(e) => onput?.({ title: e.currentTarget.value })} />
      </Field>
      <Field label="Description" id="pin-description-{id}">
        <textarea id="pin-description-{id}" rows="2" value={marker.description ?? ''} onchange={(e) => onput?.({ description: e.currentTarget.value })}></textarea>
      </Field>
      <div class="dnd-maptools-picker" role="group" aria-label="Icon">
        <span class="dnd-label">Icon</span>
        <SearchInput value={iconSearch} placeholder="Search the icons..." label="Search the icons" onsearch={(next) => putQuery({ iconSearch: next || null })} />
        <div class="dnd-maptools-kinds">
          {#each KINDS.filter((kind) => kind.includes(iconSearch.trim().toLowerCase())) as kind (kind)}
            <IconBtn title="A {kind} pin" active={marker.kind === kind} onclick={() => onput?.({ kind })}>
              <MapIcon {kind} />
            </IconBtn>
          {/each}
        </div>
      </div>
      {@render editor?.(marker)}
    </div>
    {#snippet actions()}
      {@render foot?.(marker)}
      <Button variant="primary" size="sm" onclick={() => onclose?.()}>Done</Button>
    {/snippet}
  </BaseDialog>
{/if}

<style>
  .dnd-maptools {
    position: absolute;
    top: var(--space-3);
    right: var(--space-3);
    z-index: 6;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    inline-size: min(var(--size-chat-max), calc(100% - var(--space-6)));
    max-block-size: calc(100% - var(--space-6));
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    box-shadow: var(--shadow-lg);
    color: var(--ink);
    overflow: hidden;
  }

  .dnd-maptools-fold {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .dnd-maptools-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-1) var(--space-1) var(--space-1) var(--space-3);
    color: var(--metal);
  }

  .dnd-maptools-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-maptools-body {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow-y: auto;
  }

  .dnd-maptools-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-maptools-kinds {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: var(--space-0);
    justify-items: center;
  }

  .dnd-maptools-family {
    margin: 0;
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .dnd-maptools-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-maptools-dialog-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 1;
    min-width: 0;
  }

  .dnd-maptools-dialog-mark {
    display: inline-flex;
    color: var(--metal);
  }

  .dnd-maptools-dialog-name {
    flex: 1;
    min-width: 0;
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-maptools-picker {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
</style>
