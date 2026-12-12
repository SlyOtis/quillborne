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


<Section title="Senses">
    <div class="senses">
        {#each resolved as sense}
            <div class="sense">
                <Button
                    variant="secondary"
                    size="sm"
                    title="Roll {sense.title}"
                    onclick={event => rollSense(event, sense.title, sense.score)}
                >
                    {sense.score}
                </Button>
                <span class="title">{sense.title}</span>
            </div>
        {/each}
    </div>
</Section>

<style>
    .senses {
        position: relative;
        display: flex;
        align-items: center;
        flex-direction: column;
        gap: var(--space-2);
        width: 100%;
        height: auto;
    }

    .sense {
        position: relative;
        display: flex;
        align-items: center;
        flex-direction: row;
        gap: var(--space-3);
        width: 100%;
        height: auto;
    }

    .sense:hover .title {
        color: var(--metal-bright);
        text-shadow: var(--glow-text);
    }

    .title {
        position: relative;
        min-width: 0;
        font-family: var(--font-display);
        font-size: var(--text-sm);
        letter-spacing: var(--tracking-wide);
        color: var(--ink);
        text-shadow: 0 1px 0 var(--shadow-ink);
        transition: color 0.15s ease, text-shadow 0.15s ease;
    }
</style>
