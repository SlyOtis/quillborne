<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getAppliedItems} from "$lib/rules/sheet";
  import Glyph from "$components/ui/Glyph.svelte";
  import {deleteCondition, putCondition} from "$lib/engine";
  import Chip from "$components/ui/Chip.svelte";

  const {part = 'all', compact = false}: {
    /** Draws the card slimmer, as the One page layout's column wants it. */
    compact?: boolean
    /** Which of the two is drawn: both boxes, the defences alone, or the conditions as chips that set and lift each one the system names. */
    part?: 'all' | 'defences' | 'conditions'
  } = $props()

  const {info, inventory} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const damageTypes = $derived($rules.system?.damageTypes ?? [])
  const defenceKinds = $derived($rules.system?.defences ?? [])

  const getDefenceTitle = (kindId: string, damageId: string) => {
    const kind = defenceKinds.find(entry => entry.id === kindId)?.title ?? kindId
    const damage = damageTypes.find(entry => entry.id === damageId)?.title ?? damageId
    return `${damage} ${kind.toLowerCase()}`
  }

  const worn = $derived.by(() => {
    if (!$rules.system) return []
    const held = new Set(($info.defences ?? []).map(entry => entry.title.toLowerCase()))
    return getAppliedItems($inventory, $rules.system)
      .flatMap(item => item.grants.defences.map(one => ({title: getDefenceTitle(one.id, one.damage), from: item.title})))
      .filter(one => !held.has(one.title.toLowerCase()))
  })

  const held = $derived($info.conditions ?? [])
  const isHeld = (title: string) => held.some(entry => entry.title.toLowerCase() === title.toLowerCase())
  const known = $derived($rules.system?.conditions ?? [])
  const own = $derived(held.filter(entry => !known.some(one => one.title.toLowerCase() === entry.title.toLowerCase())))

  function putHeld(title: string, description?: string) {
    if (isHeld(title)) deleteCondition(title)
    else putCondition({title, effects: description ? [description] : []})
  }
</script>

{#if part === 'conditions'}
<div class="root dnd-frame dnd-conditions" class:compact={compact}>
    <header class="head">
        <h3 class="dnd-heading">Conditions</h3>
    </header>
    <div class="dnd-conditions-body">
        <div class="dnd-conditions-chips" role="group" aria-label="Conditions">
            {#each known as one (one.id)}
                <Chip on={isHeld(one.title)} onclick={() => putHeld(one.title, one.description)}>{one.title}</Chip>
            {/each}
            {#each own as condition (condition.title)}
                <Chip on onclick={() => putHeld(condition.title)}>{condition.title}{condition.level ? ` ${condition.level}` : ''}</Chip>
            {/each}
        </div>
        {#each held as condition (condition.title)}
            <p class="dnd-conditions-line"><b>{condition.title}{condition.level ? ` ${condition.level}` : ''}.</b> {condition.effects?.join(' ') || known.find(one => one.title.toLowerCase() === condition.title.toLowerCase())?.description || ''}</p>
        {:else}
            <p class="dnd-conditions-line dnd-conditions-none">No conditions.</p>
        {/each}
    </div>
</div>
{:else}
<div class="root dnd-frame" class:compact={compact}>
    <div class="boxes">
    <div class="box">
        <header class="head">
            <h3 class="dnd-heading">Defences</h3>
        </header>
        <div class="chips">
            {#each $info.defences ?? [] as defence (defence.title)}
                <span class="chip"><span>{defence.title}</span></span>
            {/each}
            {#each worn as defence (defence.title + defence.from)}
                <span class="chip" title="From {defence.from}">
                    <span>{defence.title}</span>
                    <Glyph name="shield" />
                </span>
            {/each}
            {#if ($info.defences ?? []).length === 0 && worn.length === 0}
                <span class="none">None</span>
            {/if}
        </div>
    </div>
    {#if part === 'all'}
    <div class="box">
        <header class="head">
            <h3 class="dnd-heading">Conditions</h3>
        </header>
        <div class="chips">
            {#each $info.conditions ?? [] as condition (condition.title)}
                <span class="chip" title={condition.effects?.join(' ')}>
                    <span>{condition.title}</span>
                    {#if condition.level}<span class="level">{condition.level}</span>{/if}
                </span>
            {:else}
                <span class="none">None</span>
            {/each}
        </div>
    </div>
    {/if}
    </div>
</div>
{/if}

<style>
    .root {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        color: var(--ink);
    }

    .head {
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    .box {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
    }

    .boxes {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
        gap: var(--space-5);
        min-width: 0;
    }

    .chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
        min-width: 0;
    }

    .chip {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
        max-width: 100%;
        padding: var(--space-1) var(--space-3);
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
        color: var(--ink-dim);
    }

    .chip > span {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        font-size: var(--text-sm);
        white-space: nowrap;
        color: var(--ink);
    }

    .chip > .level {
        font-family: var(--font-figures);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--metal-bright);
    }

    .none {
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .dnd-conditions-body {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .dnd-conditions-chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .dnd-conditions-line {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink);
    }

    .dnd-conditions-none {
        color: var(--ink-faint);
    }

    .compact {
        gap: var(--space-2);
        padding: var(--space-3);
    }

    .compact .boxes {
        gap: var(--space-3);
    }

    .compact .box {
        gap: var(--space-2);
    }

    .compact .head h3 {
        font-size: var(--text-md);
    }

    .compact .chip {
        padding: var(--space-0) var(--space-2);
    }
</style>
