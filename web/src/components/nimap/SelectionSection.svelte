<script lang="ts">
  import type { Editor } from '$lib/nimap-editor/editor.svelte'
  import type { Action } from '$lib/nimap'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import FieldControl from './FieldControl.svelte'
  import PartsPreview from './PartsPreview.svelte'

  const {
    editor
  }: {
    /** The editor whose selection the section shows and edits through its inspector. */
    editor: Editor
  } = $props()

  const sections = $derived(editor.inspector.sections)

  const named = (action: Action) => (action.shortcut ? `${action.label} (${action.shortcut})` : action.label)
  const run = (actions: Action[], key: string) => {
    const action = actions.find(a => a.key === key)
    if (action) editor.inspector.apply(action.run())
  }
</script>

<div class="dnd-selection-section">
  {#if !sections.length}
    <p class="dnd-selection-section-hint">Select something to edit it.</p>
  {/if}
  {#each sections as section (section.kind)}
    {@const removal = section.actions.find(a => a.key === 'delete')}
    {@const others = section.actions.filter(a => a.key !== 'delete')}
    <section class="dnd-selection-section-part">
      <header class="dnd-selection-section-head">
        <h3 class="dnd-heading">{section.title}</h3>
        {#if section.label}<span class="dnd-selection-section-note">{section.label}</span>{/if}
        <span class="dnd-selection-section-acts">
          {#if removal}
            <IconBtn title={named(removal)} tone="bane" onclick={() => editor.inspector.apply(removal.run())}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
          {/if}
          {#if others.length}
            <Menu label="Actions for {section.title}" glyph="morevert" groups={[{ title: section.title, items: others.map(a => ({ value: a.key, label: named(a) })) }]} onpick={key => run(others, key)} />
          {/if}
        </span>
      </header>
      <div class="dnd-selection-section-block">
        {#if section.preview}
          <PartsPreview parts={section.preview} frame={section.ids.join()} />
        {/if}
        {#each section.fields as field (field.key)}
          <FieldControl {field} onchange={value => editor.inspector.apply(field.set(value))} />
        {/each}
      </div>
    </section>
  {/each}
</div>

<style>
  .dnd-selection-section {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .dnd-selection-section-block {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-selection-section-hint {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .dnd-selection-section-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-selection-section-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-selection-section-note {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-selection-section-acts {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-inline-start: auto;
  }
</style>
