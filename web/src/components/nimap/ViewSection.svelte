<script lang="ts">
  import type { LayerId } from '$lib/nimap'
  import type { Editor } from '$lib/nimap-editor/editor.svelte'

  const {
    editor
  }: {
    /** The editor whose other layer the section shows or hides. */
    editor: Editor
  } = $props()


  const other = $derived.by<{ id: LayerId; label: string } | null>(() => {
    const layers = editor.stage.layers
    if (layers.walls === 'live') return { id: 'fixtures', label: 'Show furniture' }
    if (layers.fixtures === 'live') return { id: 'walls', label: 'Show walls' }
    return null
  })
</script>

{#if other}
  <section class="dnd-view-section-part">
    <header class="dnd-view-section-head">
      <h3 class="dnd-heading">View</h3>
    </header>
    <label class="dnd-view-section">
      <input type="checkbox" checked={!editor.layers[other.id].hidden} onchange={e => editor.setLayer(other.id, { hidden: !e.currentTarget.checked })} />
      <span>{other.label}</span>
    </label>
  </section>
{/if}

<style>
  .dnd-view-section {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-view-section-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-view-section-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
</style>
