<script lang="ts">
  import type { Place, Resource } from '$lib/resources'
  import ResourceRoll from '$components/campaign/ResourceRoll.svelte'
  import Card from '$components/ui/Card.svelte'
  import Chip from '$components/ui/Chip.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import { putQuery, query } from '$lib/navigation'

  type Order = 'title' | 'tag' | 'area' | 'map'

  const ORDERS: { id: Order; label: string }[] = [
    { id: 'title', label: 'By name' },
    { id: 'tag', label: 'By tag' },
    { id: 'area', label: 'By area' },
    { id: 'map', label: 'By map' }
  ]

  const AREAS = [
    'region', 'city', 'town', 'village', 'keep', 'tower', 'dungeon', 'cave', 'ruin', 'temple', 'inn'
  ]

  const sort = $derived<Order>(ORDERS.find((one) => one.id === $query.get('sort'))?.id ?? 'title')
  const area = $derived(AREAS.find((one) => one === $query.get('area')) ?? '')

  const keep = (one: Resource) => !area || (one as Place).category === area

  const firstTag = (one: Resource) => [...one.tags].sort()[0] ?? ''

  function order(a: Resource, b: Resource) {
    const one = a as Place
    const two = b as Place

    if (sort === 'tag') {
      const held = firstTag(a).localeCompare(firstTag(b))
      if (held !== 0) return firstTag(a) === '' ? 1 : firstTag(b) === '' ? -1 : held
    }

    if (sort === 'area') {
      const held = (one.category ?? '').localeCompare(two.category ?? '')
      if (held !== 0) return held
    }

    if (sort === 'map') {
      const held = (one.map_id ?? '').localeCompare(two.map_id ?? '')
      if (held !== 0) return one.map_id ? (two.map_id ? held : -1) : 1
    }

    return a.title.localeCompare(b.title)
  }
</script>

<ResourceRoll kind="places" {order} {keep}>
  {#snippet tools()}
    <Dropdown label="Order the places" value={sort} options={ORDERS.map((one) => ({ value: one.id, label: one.label }))} onchange={(value) => putQuery({ sort: value === 'title' ? null : value })} />
    <span class="roll-kinds" role="group" aria-label="Filter by kind">
      {#each AREAS as one (one)}
        <Chip on={area === one} onclick={() => putQuery({ area: area === one ? null : one })}>{one}</Chip>
      {/each}
    </span>
  {/snippet}

  {#snippet row(one, under, peek)}
    {@const it = one as unknown as Place}
    <Card title={one.title} sub={one.description} image={one.image} tags={one.tags} badge={it.category || undefined} tone="verdigris" onclick={() => peek(one)} />
  {/snippet}
</ResourceRoll>

<style>
  .roll-kinds {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    min-width: 0;
  }
</style>
