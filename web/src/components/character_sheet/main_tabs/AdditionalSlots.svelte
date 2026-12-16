<script lang="ts">
  import {getContext} from "svelte";
  import type {CharacterContext} from "$lib/types";
  import {putSlots} from "$lib/engine";
  import Pool from "$components/ui/Pool.svelte";

  let {level, view = 'pips'}: {
    /** The spell slot level drawn; without one the character's own slot pool is drawn. */
    level?: number
    /** The design the slots are drawn in: a row of the level, its pips and the count, or the level's figure and a short run of dots. */
    view?: 'pips' | 'dots'
  } = $props()

  const {info} = getContext<CharacterContext>('character')

  const title = $derived(level === undefined ? $info.slots?.title ?? 'Slots' : view === 'dots' ? String(level) : `Level ${level}`)
  const max = $derived(level === undefined ? $info.slots?.amount ?? 0 : $info.spells?.slots?.[level] ?? 0)
  const spent = $derived(level === undefined ? $info.slots?.expended ?? 0 : $info.spells?.expended?.[level] ?? 0)
  const left = $derived(Math.max(0, max - spent))
</script>

{#if max > 0}
  <Pool {title} {max} current={left} {view} onput={(current) => putSlots(max - current, level)} />
{/if}
