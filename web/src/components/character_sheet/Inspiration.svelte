<script lang="ts">
  import {getContext} from "svelte";
  import type {CharacterContext} from "$lib/types";
  import Stat from "$components/ui/Stat.svelte";

  const {info} = getContext<CharacterContext>('character')
  const inspired = $derived(Boolean($info.inspiration))

  function toggle() {
    const wasInspired = $info.inspiration;

    info.update(state => ({
      ...state,
      inspiration: !state.inspiration
    }))

    window.dispatchEvent(new CustomEvent('playButtonClick'));

    if (!wasInspired) {
      window.dispatchEvent(new CustomEvent('playInspiration'));
      window.dispatchEvent(new CustomEvent('showFunnyText', {
        detail: { text: 'MEGA INSPIRED!!!', category: 'inspiration' }
      }));
    }
  }
</script>

<Stat label="Inspiration" value={Number(inspired)} glyph="sparkles" tone="metal" frame="shield" lit={inspired} title={inspired ? 'Inspired. Press to spend it' : 'Not inspired. Press to grant inspiration'} onclick={toggle} />
