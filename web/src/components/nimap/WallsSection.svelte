<script lang="ts">
  import { EMPTY_SELECTION, exteriorWalls, STOREY_HEIGHT } from '$lib/nimap'
  import type { Editor } from '$lib/nimap-editor/editor.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import NumberField from './NumberField.svelte'

  const {
    editor
  }: {
    /** The editor whose level ceiling and walls the section sets. */
    editor: Editor
  } = $props()

  const ceiling = $derived(Math.round((editor.level.height ?? STOREY_HEIGHT) * 100))

  const setCeiling = (centimetres: number) => {
    const height = centimetres / 100
    if (height !== (editor.level.height ?? STOREY_HEIGHT)) editor.commit('Ceiling height', [{ type: 'setStoreyHeight', height }])
  }

  const selectWalls = (outer: boolean) => {
    const level = editor.level
    const exterior = exteriorWalls(level)
    const lineIds = new Set(level.walls.filter(w => w.width > 0 && exterior.has(w.id) === outer).map(w => w.id))
    editor.select({ ...EMPTY_SELECTION, lineIds })
  }
</script>

<section class="dnd-walls-section-part">
  <header class="dnd-walls-section-head">
    <h3 class="dnd-heading">Walls</h3>
    <span class="dnd-walls-section-acts">
      <Menu label="Actions for the walls" glyph="morevert" groups={[{ title: 'Walls', items: [{ value: 'exterior', label: 'Select exterior' }, { value: 'interior', label: 'Select interior' }] }]} onpick={value => selectWalls(value === 'exterior')} />
    </span>
  </header>
  <div class="dnd-walls-section">
    <NumberField label="Ceiling height" value={ceiling} min={200} max={600} step={5} unit="cm" onchange={setCeiling} />
  </div>
</section>

<style>
  .dnd-walls-section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-walls-section-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-walls-section-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-walls-section-acts {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-inline-start: auto;
  }
</style>
