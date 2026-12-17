<script lang="ts">
    import type {RulesState} from "$lib/rules/store";
    import type {CharacterContext} from "$lib/types";
    import {getHeld, getLeast, rollSkill} from "$lib/engine";
    import {getAppliedItems, getRollBreakdown} from "$lib/rules/sheet";
    import Definition from "./Definition.svelte";
    import {getContext} from "svelte";
    import type {Readable} from "svelte/store";

    const rules = getContext<Readable<RulesState>>('rules')
    const {info, inventory} = getContext<CharacterContext>('character')

    let opened = $state<string | null>(null)
    let showing = $state(false)

    const shown = $derived.by(() => {
        const state = $rules.resolved
        const skill = state?.skills.find((one) => one.id === opened)
        if (!state || !skill) return null
        const breakdown = getRollBreakdown('skill', skill.id, getAppliedItems($inventory, state.system), state)
        return {
            title: skill.title,
            kind: `Skill, ${state.attributes.find((one) => one.id === skill.attribute)?.title ?? skill.attribute}`,
            text: state.system.skills.find((one) => one.id === skill.id)?.description,
            sum: breakdown ?? undefined
        }
    })

    function openSkill(id: string) {
        opened = id
        showing = true
    }

    const resolved = $derived.by(() => {
        const state = $rules.resolved
        if (!state) return []
        return state.skills.map((skill) => ({
            id: skill.id,
            name: skill.title,
            attribute: skill.attribute,
            ability: state.attributes.find((entry) => entry.id === skill.attribute)?.short ?? skill.attribute,
            modifier: skill.value,
            proficiency: skill.multiplier
        }))
    })

    async function rollSkillCheck(event: MouseEvent, name: string, modifier: number, proficiency: number, attribute: string) {
        event.preventDefault();
        event.stopPropagation();

        const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
        window.dispatchEvent(new CustomEvent('playButtonClick'));

        const least = $rules.system ? getLeast($rules.system, getHeld($info, Date.now()), `check.${attribute}`, $rules.resolved?.scope ?? {}) : 0
        await rollSkill(name, modifier, proficiency, rect.left + rect.width / 2, rect.top + rect.height / 2, least);
    }


  const {compact = false}: {
    /** Draws the card slimmer, as the One page layout's column wants it. */
    compact?: boolean
  } = $props()
</script>

<div class="root dnd-frame" class:compact={compact}>
    <header class="head">
        <h3 class="dnd-heading">Skills</h3>
    </header>
    <div class="skills">
        {#each resolved as skill (skill.id)}
            <div class="skill">
                <span class="pip" class:pip-lit={skill.proficiency > 0}></span>
                <button type="button" class="name" title="What {skill.name} is" aria-expanded={showing && opened === skill.id} onclick={() => openSkill(skill.id)}>{skill.name}</button>
                <span class="ability">{skill.ability}</span>
                <button
                    type="button"
                    class="bonus"
                    class:bonus-lit={skill.proficiency > 0}
                    title="Roll {skill.name}"
                    onclick={event => rollSkillCheck(event, skill.name, skill.modifier, skill.proficiency, skill.attribute)}
                >{skill.modifier < 0 ? '' : '+'}{skill.modifier}</button>
            </div>
        {/each}
    </div>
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

    .skills {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        column-gap: var(--space-5);
        margin-inline: calc(var(--space-2) * -1);
    }

    .skill {
        display: grid;
        grid-template-columns: auto minmax(0, 1fr) auto auto;
        align-items: center;
        gap: var(--space-3);
        min-width: 0;
        min-block-size: 2.25rem;
        padding: 0 var(--space-2);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
        color: var(--ink);
    }

    .pip {
        inline-size: 0.45rem;
        block-size: 0.45rem;
        border-radius: var(--radius-pill);
        background: var(--stone);
    }

    .pip-lit {
        background: var(--metal);
    }

    .name {
        overflow: hidden;
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        font-size: var(--text-sm);
        text-align: start;
        white-space: nowrap;
        text-overflow: ellipsis;
        color: inherit;
        cursor: pointer;
        transition: color var(--speed) var(--ease);
    }

    .name:hover {
        color: var(--metal-bright);
    }

    .name:focus-visible {
        outline: none;
        border-radius: var(--radius-sm);
        box-shadow: var(--focus-ring);
    }

    .ability {
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .bonus {
        min-inline-size: 2.25rem;
        min-block-size: 2.25rem;
        padding: 0;
        border: none;
        border-radius: var(--radius-md);
        background: none;
        font-family: var(--font-figures);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        line-height: 1.6;
        text-align: center;
        color: var(--ink-dim);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease);
    }

    .bonus:hover {
        background: color-mix(in srgb, var(--ink) 6%, transparent);
    }

    .bonus:active {
        transform: scale(0.98);
    }

    .bonus:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .bonus-lit {
        color: var(--metal-bright);
    }

    @container (min-width: 32rem) {
        .skills {
            grid-template-columns: repeat(2, minmax(0, 1fr));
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

    .compact .skill,
    .compact .bonus {
        min-block-size: 1.75em;
    }
</style>
