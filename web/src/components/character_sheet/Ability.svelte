<script lang="ts">
  import type {CharacterAbility, CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getHeld, getLeast, rollAbility} from "$lib/engine";
  import {getAttributeId} from "$lib/rules/sheet";
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import Stat from "$components/ui/Stat.svelte";

  let {ability = $bindable()}: { ability: CharacterAbility } = $props()

  const {info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const sign = $derived(ability.modifier >= 0 ? '+' : '')

  function roll() {
    window.dispatchEvent(new CustomEvent('playButtonClick'));
    const least = $rules.system ? getLeast($rules.system, getHeld($info, Date.now()), `check.${getAttributeId(ability.title)}`, $rules.resolved?.scope ?? {}) : 0
    rollAbility(ability.title, ability.modifier, least)
  }
</script>

<Stat
  label={ability.title}
  value="{sign}{ability.modifier}"
  score={ability.score}
  tone="ember"
  frame="corners"
  title="Roll {ability.title}"
  onclick={roll}
/>
