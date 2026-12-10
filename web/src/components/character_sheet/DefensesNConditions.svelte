<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getAppliedItems} from "$lib/rules/sheet";
  import Glyph from "$components/ui/Glyph.svelte";
  import {deleteCondition, putCondition} from "$lib/engine";
  import Chip from "$components/ui/Chip.svelte";

  const {part = 'all'}: {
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
<div class="root dnd-panel dnd-keyline dnd-conditions">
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
    <span class="dnd-caption">Conditions</span>
</div>
{:else}
<div class="root dnd-panel dnd-keyline">
    <div class="boxes">
    <div class="box">
        <span class="title">Defences</span>
        {#each $info.defences ?? [] as defence (defence.title)}
            <span class="chip"><span>{defence.title}</span></span>
        {/each}
        {#each worn as defence (defence.title + defence.from)}
            <span class="chip" title="From {defence.from}">
                <span>{defence.title}</span>
                <Glyph name="shield" size="sm" />
            </span>
        {/each}
        {#if ($info.defences ?? []).length === 0 && worn.length === 0}
            <span class="none">None</span>
        {/if}
    </div>
    {#if part === 'all'}
    <div class="box">
        <span class="title">Conditions</span>
        {#each $info.conditions ?? [] as condition (condition.title)}
            <span class="chip" title={condition.effects?.join(' ')}>
                <span>{condition.title}</span>
                {#if condition.level}<span class="level">{condition.level}</span>{/if}
            </span>
        {:else}
            <span class="none">None</span>
        {/each}
    </div>
    {/if}
    </div>
</div>

{/if}

<style>
    .root {
        position: relative;
        display: flex;
        flex-direction: column;
        min-width: 0;
        gap: var(--space-3);
        padding: 0 0 var(--space-2);
        z-index: 1;
        color: var(--ink);
        background: var(--texture-noise), linear-gradient(180deg, var(--ground-raised), var(--ground-deep));
        box-shadow: var(--rim-thin), inset 0 0 16px 2px var(--shade-hard), var(--shadow-md);
    }

    .boxes {
        display: grid;
        flex: 1 1 auto;
        grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
        align-items: stretch;
        gap: var(--space-3);
        min-width: 0;
    }

    .box {
        position: relative;
        display: flex;
        flex-wrap: wrap;
        justify-content: start;
        align-content: start;
        align-items: center;
        flex-direction: row;
        gap: var(--space-1) var(--space-2);
        min-width: 0;
        padding-inline: var(--space-3);
    }

    .title {
        flex: 1 0 100%;
        margin-inline: calc(var(--space-3) * -1);
        padding: var(--space-1) var(--space-3);
        border-block-end: var(--border-hair) solid var(--metal-dim);
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--metal-bright);
    }

    .chip {
        display: inline-flex;
        align-items: center;
        gap: var(--space-0);
        min-width: 0;
        max-width: 100%;
        padding: 0;
    }

    .chip > span {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        font-family: var(--font-display);
        font-size: var(--text-xs);
        letter-spacing: var(--tracking-wide);
        white-space: nowrap;
        color: var(--ink);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .none {
        font-size: var(--text-xs);
        font-style: italic;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .chip > .level {
        font-family: var(--font-figures);
        font-size: var(--text-xs);
        font-weight: 700;
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--metal-bright);
    }



    .dnd-conditions {
        gap: var(--space-2);
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-md);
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
        color: var(--ink-dim);
    }

    :global(:root[data-design='plain']) .root {
        border-radius: var(--radius-md);
    }

    :global(:root[data-design='plain']) .title {
        border-block-end: var(--border-width) solid var(--metal);
        font-size: var(--text-md);
        font-weight: 600;
        letter-spacing: var(--tracking-wide);
        text-transform: none;
        color: var(--ink);
    }

    :global(:root[data-design='plain']) .chip > span {
        text-shadow: none;
    }
</style>
