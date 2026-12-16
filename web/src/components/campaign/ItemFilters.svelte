<script lang="ts">
  import type { Snippet } from 'svelte'
  import { putQuery, query } from '$lib/navigation'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import { getChoices, getEmptyItemFilter, getItemSystem, type ItemFilter, type Rarity } from '$lib/resources'
  import type { ItemCategorySpec } from '$lib/rules/spec.types'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Panel from '$components/ui/Panel.svelte'
  import ToggleGroup from '$components/ui/ToggleGroup.svelte'

  type Facet = 'source' | 'lock' | 'table'

  let {
    filter = $bindable(),
    place = $bindable(''),
    kinds,
    places = [],
    facets = [],
    advanced = [],
    views
  }: {
    /** What the items are narrowed by, written as the reader picks. */
    filter: ItemFilter
    /** The container the items are narrowed to, written as the reader picks; empty for every place. */
    place?: string
    /** The types offered in place of the rule system's item categories, for the items a sheet carries. */
    kinds?: { id: string; title: string }[]
    /** The containers the items can be narrowed to; without any no container filter is drawn. */
    places?: { id: string; title: string }[]
    /** The filters drawn in the group after type, rarity and attunement. */
    facets?: Facet[]
    /** The filters drawn in the advanced filters card the sliders button opens, held open in the address. */
    advanced?: Facet[]
    /** The view toggles drawn at the end of the group. */
    views?: Snippet
  } = $props()

  const RARITIES = getChoices('items', 'rarity') as readonly Rarity[]

  let types = $state<ItemCategorySpec[]>([])

  $effect(() => {
    let live = true
    getItemSystem()
      .then((system) => live && (types = system.items?.categories ?? []))
      .catch(() => live && (types = []))
    return () => {
      live = false
    }
  })

  const open = $derived($query.get('filters') === 'advanced')
  const narrowed = $derived(Boolean(place || filter.type || filter.rarities.length > 0 || filter.bond || filter.source || filter.lock || filter.table))
  const held = $derived(advanced.filter((key) => Boolean(filter[key])).length)

  const FACETS = $derived<Record<Facet, { label: string; options: DropdownOption[] }>>({
    source: {
      label: 'Filter by source',
      options: [
        { value: '', label: 'General and homebrew' },
        { value: 'general', label: 'General' },
        { value: 'homebrew', label: 'Homebrew' }
      ]
    },
    lock: {
      label: 'Filter by lock',
      options: [
        { value: '', label: 'Locked or not' },
        { value: 'open', label: 'Unlocked' },
        { value: 'locked', label: 'Locked' }
      ]
    },
    table: {
      label: 'Filter by campaign',
      options: [{ value: '', label: 'Every campaign' }, ...$userCampaigns.map((one) => ({ value: one.id, label: one.name }))]
    }
  })

  function reset() {
    filter = { ...getEmptyItemFilter(), name: filter.name }
    place = ''
  }
</script>

{#snippet facet(key: Facet)}
  <Dropdown label={FACETS[key].label} value={filter[key]} options={FACETS[key].options} onchange={(value) => (filter = { ...filter, [key]: value })} />
{/snippet}

<ToggleGroup label="Filter the items">
  {#snippet actions()}
    <Dropdown
      label="Filter by type"
      value={filter.type}
      options={[{ value: '', label: 'Every type' }, ...(kinds ?? types).map((one) => ({ value: one.id, label: one.title }))]}
      onchange={(value) => (filter = { ...filter, type: value })}
    />
    {#if places.length > 0}
      <Dropdown
        label="Filter by container"
        value={place}
        options={[{ value: '', label: 'Every place' }, ...places.map((one) => ({ value: one.id, label: `In ${one.title}` }))]}
        onchange={(value) => (place = value)}
      />
    {/if}
    <Dropdown
      label="Rarity"
      values={filter.rarities}
      options={RARITIES.map((one) => ({ value: one, label: one }))}
      onpick={(picked) => (filter = { ...filter, rarities: picked as Rarity[] })}
    />
    <Dropdown
      label="Filter by attunement"
      value={filter.bond}
      options={[
        { value: '', label: 'Any attunement' },
        { value: 'required', label: 'Requires attunement' },
        { value: 'free', label: 'No attunement' }
      ]}
      onchange={(value) => (filter = { ...filter, bond: value as ItemFilter['bond'] })}
    />
    {#each facets as key (key)}
      {@render facet(key)}
    {/each}
    {#if advanced.length > 0}
      <IconBtn
        title={open ? 'Hide advanced filters' : 'Show advanced filters'}
        active={open}
        expanded={open}
        count={held > 0 ? held : undefined}
        onclick={() => putQuery({ filters: open ? null : 'advanced' })}
      >
        <Glyph name="slidersh" />
      </IconBtn>
    {/if}
    <IconBtn title="Reset all filters" disabled={!narrowed} onclick={reset}>
      <Glyph name="revert" />
    </IconBtn>
  {/snippet}
  {@render views?.()}
</ToggleGroup>

{#if advanced.length > 0}
  <div class="dnd-item-filters-fold" class:dnd-item-filters-fold-open={open} inert={!open}>
    <Panel title="Advanced filters" pad="sm">
      <div class="dnd-item-filters-more">
        {#each advanced as key (key)}
          {@render facet(key)}
        {/each}
      </div>
    </Panel>
  </div>
{/if}

<style>
  .dnd-item-filters-fold {
    --fold-open: 0;
    flex: 1 1 100%;
    min-width: 0;
    max-height: calc(var(--fold-open) * var(--space-8) * 8);
    overflow: hidden;
    transition: max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .dnd-item-filters-fold-open {
    --fold-open: 1;
  }

  .dnd-item-filters-more {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    min-width: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    .dnd-item-filters-fold {
      transition: none;
    }
  }
</style>
