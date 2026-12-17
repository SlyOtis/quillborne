<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import type {GlossarySpec} from "$lib/rules/spec.types";
  import {getGlossaryEntry} from "$lib/rules/sheet";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import Definition from "./Definition.svelte";

  const {proficients, info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const rows = $derived([
    ...$proficients.map((proficiency) => ({id: proficiency.id, title: proficiency.title, words: proficiency.value})),
    ...($info.creatureType ? [{id: 'creatureTypes', title: 'Type', words: [$info.creatureType]}] : [])
  ])

  let shown = $state<{ entry: GlossarySpec; kind: string } | null>(null)
  let showing = $state(false)

  function getEntry(kind: string, word: string): GlossarySpec | undefined {
    return $rules.system ? getGlossaryEntry($rules.system, kind, word) : undefined
  }

  function openTerm(entry: GlossarySpec, kind: string) {
    shown = {entry, kind}
    showing = true
  }

  const {compact = false}: {
    /** Draws the card slimmer, as the One page layout's column wants it. */
    compact?: boolean
  } = $props()
</script>

<div class="root dnd-frame" class:compact={compact}>
    <header class="head">
        <h3 class="dnd-heading">Proficiencies</h3>
    </header>
    <dl class="dnd-facts">
        {#each rows as row (row.id)}
            <dt>{row.title}</dt>
            <dd>
                {#each row.words as word, at (at)}
                    {@const entry = getEntry(row.id, word)}
                    {#if entry}<button type="button" class="term" aria-expanded={showing && shown?.entry.id === entry.id} onclick={() => openTerm(entry, row.title)}>{word}</button>{:else}{word}{/if}{at < row.words.length - 1 ? ', ' : ''}
                {/each}
            </dd>
        {/each}
    </dl>
</div>

{#if shown}
    <Definition bind:open={showing} title={shown.entry.title} kind={shown.kind} text={shown.entry.description} />
{/if}

<style>
    .root {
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

    .term {
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        color: inherit;
        text-decoration: underline;
        text-decoration-color: color-mix(in srgb, var(--metal) 50%, transparent);
        text-underline-offset: 0.2em;
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .term:hover {
        color: var(--metal-bright);
    }

    .term:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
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
