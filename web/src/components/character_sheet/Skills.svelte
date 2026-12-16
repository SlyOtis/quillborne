<script lang="ts">
    import type {RulesState} from "$lib/rules/store";
    import type {CharacterContext} from "$lib/types";
    import {getHeld, getLeast, rollSkill} from "$lib/engine";
    import {getContext} from "svelte";
    import type {Readable} from "svelte/store";
    import Section from "$components/ui/Section.svelte";

    const rules = getContext<Readable<RulesState>>('rules')
    const {info} = getContext<CharacterContext>('character')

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

</script>

<div class="root dnd-frame">
    <Section title="Skills">
        <div class="skills">
            {#each resolved as skill (skill.id)}
                <div class="skill">
                    <span class="pip" class:pip-lit={skill.proficiency > 0}></span>
                    <span class="name">{skill.name}</span>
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
    </Section>
</div>

<style>
    .root {
        container-type: inline-size;
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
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
        font-size: var(--text-sm);
        white-space: nowrap;
        text-overflow: ellipsis;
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
</style>
