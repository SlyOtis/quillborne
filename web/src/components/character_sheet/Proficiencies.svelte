<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import {getContext} from "svelte";
  import Section from "$components/ui/Section.svelte";

  const {proficients} = getContext<CharacterContext>('character')
</script>

<div class="root dnd-frame">
<Section title="Proficiencies">
    <dl class="dnd-facts">
        {#each $proficients as proficiency}
            <dt>{proficiency.title}</dt>
            <dd>{proficiency.value.join(', ')}</dd>
        {/each}
    </dl>
</Section>
</div>

<style>
    .root {
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }
</style>
