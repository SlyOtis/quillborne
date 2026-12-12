<script lang="ts">
  import type {CharacterContext} from "$lib/types";
  import {getContext} from "svelte";
  import Section from "$components/ui/Section.svelte";

  const {proficients} = getContext<CharacterContext>('character')
</script>

<Section title="Proficients">
    <dl class="dnd-facts">
        {#each $proficients as proficiency}
            <dt>{proficiency.title}</dt>
            <dd>{proficiency.value.join(', ')}</dd>
        {/each}
    </dl>
</Section>
