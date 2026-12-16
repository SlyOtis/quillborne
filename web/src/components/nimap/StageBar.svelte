<script lang="ts">
  import type { EditorAction, EditorView } from '$lib/nimap-editor/editor.svelte'
  import type { LevelsControl } from '$lib/nimap-editor/levels'
  import Button from '$components/ui/Button.svelte'
  import Field from '$components/ui/Field.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Glyph, { type GlyphName } from '$components/ui/Glyph.svelte'

  const {
    view,
    title,
    actions = [],
    levels,
    onview
  }: {
    /** What the window shows: the plan, the 3D, or both. */
    view: EditorView
    /** The host's name for what is edited, at the start of the bar. */
    title?: string
    /** The host's buttons at the end of the bar. */
    actions?: EditorAction[]
    /** The document's levels, for switching between them. */
    levels?: LevelsControl
    /** Runs when another view is chosen. */
    onview: (view: EditorView) => void
  } = $props()

  const id = $props.id()

  const VIEWS: { value: EditorView; label: string; glyph: GlyphName }[] = [
    { value: 'plan', label: 'Plan', glyph: 'pane' },
    { value: 'split', label: 'Plan and 3D side by side', glyph: 'split' },
    { value: '3d', label: '3D', glyph: 'cube' }
  ]
</script>

<header class="dnd-stage-bar">
  <span class="dnd-stage-bar-start">
    {#if title}
      <span class="dnd-stage-bar-title">{title}</span>
    {/if}
    {#if levels && levels.levels.length > 1}
      <Field label="Level" inline id={`${id}-level`}>
        <Dropdown
          id={`${id}-level`}
          label="Level"
          value={levels.current}
          options={levels.levels.map((level) => ({ value: level.id, label: level.name || 'Unnamed' }))}
          onchange={(next) => levels.switchTo(next)}
        />
      </Field>
    {/if}
  </span>
  <span class="dnd-stage-bar-end">
    <span class="dnd-stage-bar-views" role="group" aria-label="View">
      {#each VIEWS as v (v.value)}
        <IconBtn title={v.label} active={view === v.value} onclick={() => onview(v.value)}>
          <Glyph name={v.glyph} size="sm" />
        </IconBtn>
      {/each}
    </span>
    {#each actions as action (action.label)}
      <Button size="sm" variant={action.primary ? 'primary' : 'secondary'} onclick={() => action.run()}>{action.label}</Button>
    {/each}
  </span>
</header>

<style>
  .dnd-stage-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-1) var(--space-3);
    background: var(--ground);
    white-space: nowrap;
  }

  .dnd-stage-bar-start,
  .dnd-stage-bar-end,
  .dnd-stage-bar-views {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-stage-bar-views {
    gap: var(--space-0);
    padding: var(--space-0);
    background: var(--ground-raised);
    border-radius: var(--radius-pill);
  }

  .dnd-stage-bar-title {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }
</style>
