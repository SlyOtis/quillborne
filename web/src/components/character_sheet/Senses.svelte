<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getSkillId} from "$lib/rules/sheet";
  import {rollPassive} from "$lib/engine";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import Button from "$components/ui/Button.svelte";
  import Definition from "./Definition.svelte";

  const {senses} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const resolved = $derived($senses.flatMap((sense) => {
    const derivedSense = $rules.resolved?.senses.find((entry) => entry.id === getSkillId(sense.title))
    if (!derivedSense) return [sense]
    return derivedSense.unit ? [] : [{...sense, score: derivedSense.value}]
  }))

  const ranged = $derived(($rules.resolved?.senses ?? []).filter((one) => one.unit))

  let opened = $state<string | null>(null)
  let showing = $state(false)

  const shown = $derived.by(() => {
    const sense = ranged.find((one) => one.id === opened)
    if (!sense) return null
    const spec = $rules.system?.senses.find((one) => one.id === sense.id)
    const reach = sense.value > 0 ? `${sense.title} ${sense.value} ${sense.unit}.` : `No ${sense.title.toLowerCase()}.`
    return { title: sense.title, kind: 'Sense', text: [reach, spec?.description].filter(Boolean).join(' ') }
  })

  function openSense(id: string) {
    opened = id
    showing = true
  }

  async function rollSense(event: MouseEvent, title: string, score: number | string) {
    event.preventDefault()
    event.stopPropagation()
    window.dispatchEvent(new CustomEvent('playButtonClick'))
    await rollPassive(title, Number(score))
  }

  const {compact = false}: {
    /** Draws the card slimmer, as the One page layout's column wants it. */
    compact?: boolean
  } = $props()
</script>


<div class="root dnd-frame" class:compact={compact}>
    <header class="head">
        <h3 class="dnd-heading">Senses</h3>
    </header>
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
    {#if ranged.length}
        <div class="reaches">
            {#each ranged as sense (sense.id)}
                <button type="button" class="reach" aria-expanded={showing && opened === sense.id} onclick={() => openSense(sense.id)}>
                    {sense.value > 0 ? `${sense.title} ${sense.value} ${sense.unit}` : `No ${sense.title.toLowerCase()}`}
                </button>
            {/each}
        </div>
    {/if}
</div>

{#if shown}
    <Definition bind:open={showing} title={shown.title} kind={shown.kind} text={shown.text} />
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

    .senses {
        display: flex;
        flex-direction: column;
        margin-inline: calc(var(--space-2) * -1);
    }

    .sense {
        display: flex;
        min-width: 0;
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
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

    .reaches {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1) var(--space-3);
        margin-block-start: var(--space-2);
    }

    .reach {
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        font-size: var(--text-sm);
        color: var(--ink);
        text-decoration: underline;
        text-decoration-color: color-mix(in srgb, var(--metal) 50%, transparent);
        text-underline-offset: 0.2em;
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .reach:hover {
        color: var(--metal-bright);
    }

    .reach:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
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

    .compact {
        padding: var(--space-3);
    }

    .compact .head {
        margin-block-end: var(--space-2);
    }

    .compact .head h3 {
        font-size: var(--text-md);
    }

    .compact .sense-roll {
        min-block-size: 1.75em;
        padding-block: 0;
    }
</style>
