<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getSkillId} from "$lib/rules/sheet";
  import {rollPassive} from "$lib/engine";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import Button from "$components/ui/Button.svelte";
  import Section from "$components/ui/Section.svelte";

  const {senses} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const resolved = $derived($senses.flatMap((sense) => {
    const derivedSense = $rules.resolved?.senses.find((entry) => entry.id === getSkillId(sense.title))
    if (!derivedSense) return [sense]
    return derivedSense.unit ? [] : [{...sense, score: derivedSense.value}]
  }))

  async function rollSense(event: MouseEvent, title: string, score: number | string) {
    event.preventDefault()
    event.stopPropagation()
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    await rollPassive(title, Number(score))
  }
</script>


<div class="root dnd-frame">
<Section title="Senses">
    <div class="senses">
        {#each resolved as sense}
            <div class="sense">
                <button
                    type="button"
                    class="sense-roll"
                    title="Roll {sense.title}"
                    onclick={event => rollSense(event, sense.title, sense.score)}
                >
                    <span class="title">{sense.title}</span>
                    <span class="score">{sense.score}</span>
                </button>
            </div>
        {/each}
    </div>
</Section>
</div>

<style>
    .root {
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .senses {
        display: flex;
        flex-direction: column;
        margin-inline: calc(var(--space-2) * -1);
    }

    .sense {
        display: flex;
        min-width: 0;
    }

    .sense-roll {
        display: flex;
        flex: 1;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
        min-width: 0;
        min-block-size: 2.25rem;
        padding: var(--space-1) var(--space-2);
        border: none;
        border-radius: var(--radius-md);
        background: none;
        font: inherit;
        color: var(--ink);
        text-align: start;
        cursor: pointer;
        transition: background-color var(--speed) var(--ease);
    }

    .sense-roll:hover {
        background: color-mix(in srgb, var(--ink) 6%, transparent);
    }

    .sense-roll:active {
        transform: scale(0.98);
    }

    .sense-roll:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .title {
        min-width: 0;
        font-size: var(--text-sm);
    }

    .score {
        font-family: var(--font-figures);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--ink-dim);
    }
</style>
