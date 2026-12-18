<script lang="ts">
  import { getCampaignsQuery } from '$lib/api'
  import { getItemType, type Item } from '$lib/resources'
  import type { Snippet } from 'svelte'
  import Row from '$components/ui/Row.svelte'

  const campaignList = getCampaignsQuery()

  const {
    item,
    room = false,
    mark,
    on = false,
    onclick,
    onopen,
    acts
  }: {
    /** The item the row is for. */
    item: Item
    /** Says whether it is general or homebrew and which campaign keeps it, as the item room reads it. */
    room?: boolean
    /** Short word set at the end of the row. */
    mark?: string
    /** Marks the row as the one open below it. */
    on?: boolean
    /** Runs when the row is pressed. */
    onclick?: () => void
    /** Draws an Open action at the end of the row and runs when it is pressed. */
    onopen?: () => void
    /** Controls drawn at the end of the row, before Open. */
    acts?: Snippet
  } = $props()

  const table = $derived(room ? (campaignList.data.value.find((one) => one.id === item.owner_id)?.name ?? '') : '')
</script>

<Row
  title={item.title}
  sub={getItemType(item)}
  rarity={item.rarity}
  tone={item.source === 'general' ? 'verdigris' : 'metal'}
  image={item.image}
  {mark}
  {on}
  {onclick}
  {onopen}
  {acts}
>
  {#if room}<span>{item.source === 'general' ? 'General' : 'Homebrew'}</span>{/if}
  {#if item.locked}<span>Locked</span>{/if}
  <span>{item.rarity}</span>
  {#if item.attunement}<span>Requires attunement</span>{/if}
  {#if item.consumable}<span>Consumable</span>{/if}
  {#if item.properties?.magic}<span>+{item.properties?.magic}</span>{/if}
  {#if item.grants.charges.max > 0}<span>{item.grants.charges.max} {item.grants.charges.max === 1 ? 'charge' : 'charges'}</span>{/if}
  {#if item.weight}<span>{item.weight} lb</span>{/if}
  {#if item.value}<span>{item.value} gp</span>{/if}
  {#if table}<span>{table}</span>{/if}
  {#if item.tags.length > 0}
    <span class="dnd-item-row-tags">
      {#each item.tags as tag (tag)}<span class="dnd-item-row-tag">#{tag}</span>{/each}
    </span>
  {/if}
</Row>

<style>
  .dnd-item-row-tags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .dnd-item-row-tag {
    color: var(--ink-dim);
  }
</style>
