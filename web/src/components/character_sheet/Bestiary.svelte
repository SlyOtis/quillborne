<script lang="ts">
  import { getMonsters } from '$lib/api'
  import type { Monster } from '$lib/api/types'
  import { getChallenge, getEntryName, getMonsterSystems } from '$lib/rules/monster'
  import type { MonsterSystem } from '$lib/rules/monster.types'
  import { navigate } from 'sly-svelte-location-router'
  import Card from '$components/ui/Card.svelte'
  import Ornament from '$components/ui/Ornament.svelte'

  let {
    campaignId
  }: {
    /** The campaign whose bestiary is shown. */
    campaignId: string
  } = $props()

  let monsters = $state<Monster[]>([])
  let systems = $state<MonsterSystem[]>([])
  let loading = $state(false)
  let error = $state<string | null>(null)

  $effect(() => {
    const id = campaignId
    monsters = []
    error = null
    if (!id) return
    let live = true
    loading = true
    Promise.all([getMonsters(id), getMonsterSystems()])
      .then(([found, held]) => {
        if (!live) return
        systems = held
        monsters = found.sort((a, b) => a.name.localeCompare(b.name))
      })
      .catch((reason) => live && (error = reason instanceof Error ? reason.message : String(reason)))
      .finally(() => live && (loading = false))
    return () => {
      live = false
    }
  })

  function getSub(monster: Monster): string {
    const system = systems.find((one) => one.id === monster.system)
    if (!system) return ''
    return `${system.labels.challenge} ${getChallenge(system, monster.challenge)?.name ?? ''}, ${getEntryName(system.sizes, monster.size)} ${getEntryName(system.types, monster.type)}`
  }
</script>

<div class="root">
  <header class="head">
    <h1 class="dnd-heading title">Bestiary</h1>
    <p class="lede">Every creature this character faces is written here, page by page, as the campaign goes on.</p>
  </header>

  {#if error}
    <p class="foot" role="alert">{error}</p>
  {:else if loading}
    <div class="dnd-loading" role="status" aria-label="Opening the bestiary"><span class="dnd-spinner"></span></div>
  {:else if monsters.length}
    <div class="pages">
      {#each monsters as monster (monster.id)}
        <Card layout="tile" title={monster.name} sub={getSub(monster)} image={monster.image || undefined} tone="verdigris" onclick={() => navigate(`/main/monsters/${monster.id}`)} />
      {/each}
    </div>
  {:else}
    <div class="dnd-empty">
      <span class="dnd-empty-mark"><Ornament name="dragon" size="sm" tone="metal" /></span>
      <p class="foot">No creature has crossed this character's path yet.</p>
    </div>
  {/if}
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--space-6);
    min-width: 0;
  }

  .head {
    display: grid;
    gap: var(--space-2);
    max-width: var(--size-read-max);
  }

  .title {
    margin: 0;
    font-size: var(--text-2xl);
  }

  .lede {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .pages {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(calc(var(--space-8) * 2.5), 100%), 1fr));
    gap: var(--space-5);
    width: 100%;
    min-width: 0;
  }

  .pages :global(.dnd-card-tile) {
    width: 100%;
  }

  .foot {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }
</style>
