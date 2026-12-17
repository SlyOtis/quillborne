<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getAppliedItems, getRollBreakdown, getSaveNotes} from "$lib/rules/sheet";
  import Definition from "./Definition.svelte";
  import SavingThrow from './SavingThrow.svelte'
  import Glyph, {ACTION_GLYPHS} from "$components/ui/Glyph.svelte";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";

  const {inventory} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let opened = $state<string | null>(null)
  let showing = $state(false)

  const shown = $derived.by(() => {
    const state = $rules.resolved
    const save = state?.saves.find((one) => one.id === opened)
    if (!state || !save) return null
    const breakdown = getRollBreakdown('save', save.id, getAppliedItems($inventory, state.system), state)
    const attribute = state.system.attributes.find((one) => one.id === save.attribute)
    return {
      title: `${save.title} save`,
      kind: `Saving throw, ${attribute?.title ?? save.attribute}`,
      text: attribute?.description,
      sum: breakdown ?? undefined
    }
  })

  function openSave(id: string) {
    opened = id
    showing = true
  }

  const notes = $derived($rules.system ? getSaveNotes(getAppliedItems($inventory, $rules.system), $rules.system) : [])

  const saves = $derived.by(() => {
    const resolved = $rules.resolved
    if (!resolved) return []
    return resolved.saves.map((save) => ({
      id: save.id,
      title: save.title,
      short: resolved.attributes.find((entry) => entry.id === save.attribute)?.short ?? save.title,
      modifier: save.value,
      proficient: save.multiplier > 0
    }))
  })

  const {compact = false}: {
    /** Draws the card slimmer, as the One page layout's column wants it. */
    compact?: boolean
  } = $props()
</script>

<div class="root dnd-frame" class:compact={compact}>
    <header class="head">
        <h3 class="dnd-heading">Saving throws</h3>
    </header>
    <div class="saves" style:--save-rows={Math.ceil(saves.length / 2)}>
        {#each saves as save (save.id)}
            <SavingThrow {compact} title={save.title} short={save.short} modifier={save.modifier} proficient={save.proficient} open={showing && opened === save.id} oninfo={() => openSave(save.id)}/>
        {/each}
    </div>
    {#if notes.length > 0}
        <ul class="notes">
            {#each notes as note, at (at)}
                <li class="note">
                    {#if note.kind === 'advantage'}
                        <Glyph name="arrowup" />
                        <span>{note.title} saves {note.note}</span>
                    {:else}
                        <Glyph name={ACTION_GLYPHS.add} />
                        <span>{note.value < 0 ? note.value : `+${note.value}`} {note.title}</span>
                    {/if}
                </li>
            {/each}
        </ul>
    {/if}
</div>

{#if shown}
  <Definition bind:open={showing} title={shown.title} kind={shown.kind} text={shown.text} sum={shown.sum} />
{/if}

<style>
    .root {
        container-type: inline-size;
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin-block-end: var(--space-3);
    }

    .saves {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        grid-template-rows: repeat(var(--save-rows), auto);
        grid-auto-flow: column;
        gap: var(--space-1) var(--space-3);
        margin-inline: calc(var(--space-2) * -1);
    }

    .notes {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        margin: var(--space-3) 0 0;
        padding: 0;
        list-style: none;
    }

    .note {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        color: var(--metal);
    }

    .note > span {
        min-width: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    @container (max-width: 14rem) {
        .saves {
            grid-template-columns: minmax(0, 1fr);
            grid-template-rows: none;
            grid-auto-flow: row;
        }
    }

    .compact {
        padding: var(--space-3);
    }

    .compact .head {
        margin-block-end: var(--space-2);
    }

    .compact .head h3 {
        font-size: var(--text-md);
    }
</style>
