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
  import type { MapAreaShape, MapMarker } from '$lib/api/types'
  import type { GlyphName } from './Glyph.svelte'
  import { putQuery, query } from '$lib/navigation'
  import BaseDialog from '$components/BaseDialog.svelte'
  import MapIcon from '$components/campaign/MapIcon.svelte'
  import Button from './Button.svelte'
  import Field from './Field.svelte'
  import FloatPanel from './FloatPanel.svelte'
  import Glyph from './Glyph.svelte'
  import IconBtn from './IconBtn.svelte'
  import Menu from './Menu.svelte'
  import SearchInput from './SearchInput.svelte'

  const {
    id,
    pins = false,
    placing = null,
    marker = null,
    docked = false,
    dockable = false,
    cell = null,
    onkind,
    oncell,
    shaping = null,
    onshape,
    onput,
    onremove,
    onclose,
    actions: actionsOuter,
    editor,
    foot,
    children
  }: {
    /** The map the tools work on; the panel stands open while the address names it under `tools`. */
    id: string
    /** Offers a pin to drop, for a reader who may write the map's pins. */
    pins?: boolean
    /** The pin kind the next click on the map drops. */
    placing?: MapMarkerKind | null
    /** The pin the editor is open on. */
    marker?: MapMarker | null
    /** Drawn in the end drawer rather than over the map. */
    docked?: boolean
    /** Offers to move the tools into the end drawer and back, where the page docks them. */
    dockable?: boolean
    /** The grid's cell in the map's units, offered to change when the map keeps one. */
    cell?: number | null
    /** Runs with the kind a dropped pin starts as. */
    onkind?: (kind: MapMarkerKind) => void
    /** Runs with a new grid cell in the map's units. */
    oncell?: (cell: number) => void
    /** The area shape the next presses on the map draw. */
    shaping?: MapAreaShape | null
    /** Runs with the shape the reader picks to draw, or the one drawing to stop it. */
    onshape?: (shape: MapAreaShape) => void
    /** Runs with what changed on the open pin. */
    onput?: (updates: Partial<MapMarker>) => void
    /** Takes the open pin off the map. */
    onremove?: () => void
    /** Closes the pin editor. */
    onclose?: () => void
    /** Controls set in the panel's head before its own. */
    actions?: Snippet
    /** The fields of the open pin that only this map knows, under its own. */
    editor?: Snippet<[MapMarker]>
    /** The open pin's acts that only this map knows, in the dialog's foot before Done. */
    foot?: Snippet<[MapMarker]>
    /** The map's own tool groups, after the pin. */
    children?: Snippet
  } = $props()

  const SHAPES: { shape: MapAreaShape; title: string; glyph: GlyphName }[] = [
    { shape: 'rect', title: 'Draw a rectangle area', glyph: 'rectangle' },
    { shape: 'circle', title: 'Draw a circle area', glyph: 'circle' },
    { shape: 'oval', title: 'Draw an oval area', glyph: 'ellipse' },
    { shape: 'free', title: 'Draw a free area, corner by corner', glyph: 'pentagon' }
  ]

  const editing = $derived($query.get('edit') === id)
  const measuring = $derived($query.get('ruler') === id)
  const gridShown = $derived($query.get('grid') !== 'off')
  const iconSearch = $derived($query.get('iconSearch') ?? '')
</script>

<FloatPanel title="Map tools" side="end" openKey="tools" {id} glyph="wrench" {docked}>
  {#snippet actions()}
    {@render actionsOuter?.()}
    <IconBtn title={editing ? 'Stop editing the pins' : 'Edit the pins on a press'} active={editing} onclick={() => putQuery({ edit: editing ? null : id })}>
      <Glyph name="edit" />
    </IconBtn>
    {#if dockable}
      <IconBtn title={docked ? 'Float the tools over the map' : 'Open the tools as a side panel'} active={docked} onclick={() => putQuery({ side: docked ? null : 'tools' })}>
        <Glyph name="sidebar" />
      </IconBtn>
    {/if}
  {/snippet}

  {#if pins}
    <section class="dnd-maptools-group" aria-label="Pin">
      <span class="dnd-label">Pin</span>
      <div class="dnd-maptools-row">
        <IconBtn title={placing ? 'Stop dropping a pin' : 'Drop a pin, then name it'} active={Boolean(placing)} onclick={() => onkind?.('note')}>
          <Glyph name="mappin" />
        </IconBtn>
        {#if placing}<span class="dnd-maptools-note">Click the map where the pin goes.</span>{/if}
      </div>
    </section>
  {/if}

  {#if pins}
    <section class="dnd-maptools-group" aria-label="Area">
      <span class="dnd-label">Area</span>
      <div class="dnd-maptools-row">
        {#each SHAPES as one (one.shape)}
          <IconBtn title={shaping === one.shape ? 'Stop drawing the area' : one.title} active={shaping === one.shape} onclick={() => onshape?.(one.shape)}>
            <Glyph name={one.glyph} />
          </IconBtn>
        {/each}
      </div>
      {#if shaping}<span class="dnd-maptools-note">{shaping === 'free' ? 'Press each corner; press the first again or Enter to close it.' : 'Press two points on the map.'}</span>{/if}
    </section>
  {/if}

  {@render children?.()}

  <section class="dnd-maptools-group" aria-label="Ruler">
    <span class="dnd-label">Ruler</span>
    <div class="dnd-maptools-row">
      <IconBtn title={measuring ? 'Put the ruler away' : 'Measure a distance on the map'} active={measuring} onclick={() => putQuery({ ruler: measuring ? null : id })}>
        <Glyph name="textheight" />
      </IconBtn>
      {#if measuring}<span class="dnd-maptools-note">Press two points on the map.</span>{/if}
    </div>
  </section>

  <section class="dnd-maptools-group" aria-label="Grid">
    <span class="dnd-label">Grid</span>
    <div class="dnd-maptools-row">
      <IconBtn title={gridShown ? 'Hide the grid' : 'Show the grid'} active={gridShown} onclick={() => putQuery({ grid: gridShown ? 'off' : null })}>
        <Glyph name="thlarge" />
      </IconBtn>
      {#if oncell}
        <Field label="Cell" id="grid-cell-{id}" layout="inline">
          <input id="grid-cell-{id}" type="number" min="0" step="0.5" value={cell ?? 0} onchange={(e) => oncell?.(Number(e.currentTarget.value))} />
        </Field>
      {/if}
    </div>
  </section>
</FloatPanel>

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
  .dnd-maptools-group {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .dnd-maptools-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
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
