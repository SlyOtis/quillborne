<script lang="ts">
  import type { LevelsControl } from '$lib/nimap-editor/levels'
  import Field from '$components/ui/Field.svelte'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import Row from '$components/ui/Row.svelte'

  const {
    levels
  }: {
    /** The document's levels from the lowest up, and what may be done to them. */
    levels: LevelsControl
  } = $props()

  const id = $props.id()
  const current = $derived(levels.levels.find(l => l.id === levels.current))

  const remove = () => {
    if (current && window.confirm(`Remove level ${current.name || 'Unnamed'} and everything traced on it?`)) levels.remove(current.id)
  }
</script>

{#snippet removable()}
  <Menu label="Actions for {current?.name || 'Unnamed'}" glyph="morevert" groups={[{ title: current?.name || 'Unnamed', items: [{ value: 'remove', label: 'Remove this level' }] }]} onpick={remove} />
{/snippet}

<section class="dnd-levels-section-part">
  <header class="dnd-levels-section-head">
    <h3 class="dnd-heading">Levels</h3>
    <span class="dnd-levels-section-note">{levels.levels.length}</span>
    <span class="dnd-levels-section-acts">
      <IconBtn title="Add a level" onclick={() => levels.add()}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
    </span>
  </header>
  <div class="dnd-levels-section">
    {#each levels.levels as level (level.id)}
      <Row title={level.name || 'Unnamed'} on={level.id === levels.current} onclick={() => levels.switchTo(level.id)} acts={level.id === levels.current && levels.levels.length > 1 ? removable : undefined} />
    {/each}
    {#if current}
      <Field label="Name of this level" id={`${id}-name`}>
        <input id={`${id}-name`} type="text" value={current.name} placeholder="Name" onchange={e => levels.rename(current.id, e.currentTarget.value)} />
      </Field>
    {/if}
  </div>
</section>

<style>
  .dnd-levels-section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .dnd-levels-section-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .dnd-levels-section-head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .dnd-levels-section-note {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-levels-section-acts {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-inline-start: auto;
  }
</style>
