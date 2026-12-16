<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getSkillId} from "$lib/rules/sheet";
  import {putQuery, query} from "$lib/navigation";
  import Marked from "$components/Marked.svelte";
  import Special from "../Special.svelte";
  import {getFeatLeft, getStatisticLines} from "$lib/engine";
  import Chip from "$components/ui/Chip.svelte";
  import Fold from "$components/ui/Fold.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import Section from "$components/ui/Section.svelte";

  const TYPES = {Action: 'Action', Bonus: 'Bonus action', Reaction: 'Reaction', Other: 'Other'} as const
  const PASSIVE = 'passive'
  const LIMITED = 'limited'

  const filter = $derived($query.get('featureKind') ?? '')
  const asked = $derived($query.get('featureSearch') ?? '')
  let shut = $state<Record<string, boolean>>({})

  const {feats, special, senses} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let orderFeats = $derived([...$feats].sort((a, b) => a.level - b.level));

  const ranged = $derived(($rules.resolved?.senses ?? [])
    .filter((sense) => sense.unit && sense.value > 0)
    .map((sense) => ({...sense, condition: $senses.find((one) => getSkillId(one.title) === sense.id)?.condition})))

  const kinds = $derived([
    ...Object.entries(TYPES).filter(([type]) => $feats.some((feat) => feat.action === type)).map(([id, title]) => ({id, title})),
    ...($feats.some((feat) => !feat.action) ? [{id: PASSIVE, title: 'Passive'}] : []),
    ...($feats.some((feat) => feat.uses) ? [{id: LIMITED, title: 'Limited use'}] : [])
  ])

  const shown = $derived(orderFeats.filter((feat) => {
    if (filter === PASSIVE && feat.action) return false
    if (filter === LIMITED && !feat.uses) return false
    if (filter && filter !== PASSIVE && filter !== LIMITED && feat.action !== filter) return false
    const wanted = asked.trim().toLowerCase()
    return !wanted || [feat.title, feat.description, feat.source].some((text) => text?.toLowerCase().includes(wanted))
  }))

  const groups = $derived([...new Set(shown.map((feat) => feat.source))].map((source) => ({
    source,
    title: source.charAt(0).toUpperCase() + source.slice(1),
    feats: shown.filter((feat) => feat.source === source)
  })))

  const getRecharge = (id: string) => $rules.system?.recharges?.find((one) => one.id === id)?.title ?? id

  function putShut(next: boolean) {
    shut = Object.fromEntries($feats.map((feat) => [feat.id, next]))
  }
</script>

<div class="dnd-features">
    <div class="dnd-features-bar">
        <span class="dnd-features-kinds" role="group" aria-label="Show only">
            <Chip on={!filter} onclick={() => putQuery({featureKind: null})}>All</Chip>
            {#each kinds as one (one.id)}
                <Chip on={filter === one.id} onclick={() => putQuery({featureKind: filter === one.id ? null : one.id})}>{one.title}</Chip>
            {/each}
        </span>
        <span class="dnd-features-search">
            <SearchInput value={asked} placeholder="Search features" onsearch={(next) => putQuery({featureSearch: next || null})} />
        </span>
        <IconBtn title="Open every feature" onclick={() => putShut(false)}><Glyph name="arrowdown" size="sm" /></IconBtn>
        <IconBtn title="Fold every feature" onclick={() => putShut(true)}><Glyph name="arrowup" size="sm" /></IconBtn>
    </div>
    {#if $special.max > 0}
        <Special/>
    {/if}
    {#if ranged.length}
        <Section title="Senses" note={String(ranged.length)}>
            <div class="dnd-features-grid">
                {#each ranged as sense (sense.id)}
                    <Fold title={sense.title} count="{sense.value} {sense.unit}" open={shut[sense.id] !== true} ontoggle={() => (shut = {...shut, [sense.id]: shut[sense.id] !== true})}>
                        {#if sense.condition}<div class="dnd-features-text"><Marked content={sense.condition} /></div>{/if}
                    </Fold>
                {/each}
            </div>
        </Section>
    {/if}
    {#each groups as group (group.source)}
        <Section title={group.title} note={String(group.feats.length)}>
            <div class="dnd-features-grid">
                {#each group.feats as feat (feat.id)}
                    <Fold
                        title={feat.title}
                        count={feat.uses && feat.uses.max > 0 ? `${getFeatLeft($feats, feat)}/${feat.uses.max}` : `Level ${feat.level}`}
                        open={shut[feat.id] !== true}
                        ontoggle={() => (shut = {...shut, [feat.id]: shut[feat.id] !== true})}
                    >
                        <div class="dnd-features-text">
                            <span class="dnd-features-tags">
                                <Chip still>{feat.action ? TYPES[feat.action] : 'Passive'}</Chip>
                                {#if feat.uses}<Chip still>{getRecharge(feat.uses.recharge)}</Chip>{/if}
                                <Chip still>Level {feat.level}</Chip>
                            </span>
                            <Marked content={feat.description} />
                            {#if getStatisticLines(feat).length}
                                <dl class="dnd-facts dnd-features-counts">
                                    {#each getStatisticLines(feat) as line (line.label)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}
                                </dl>
                            {/if}
                        </div>
                    </Fold>
                {/each}
            </div>
        </Section>
    {:else}
        <p class="dnd-features-none">{$feats.length ? 'No features match.' : 'No features yet.'}</p>
    {/each}
</div>

<style>
    .dnd-features {
        display: flex;
        flex-direction: column;
        gap: var(--space-6);
        min-width: 0;
        color: var(--ink);
    }

    .dnd-features-bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
    }

    .dnd-features-kinds {
        display: flex;
        flex: 1 1 16rem;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .dnd-features-search {
        flex: 0 1 16rem;
        min-width: 0;
    }

    .dnd-features-grid {
        columns: 3 20rem;
        column-gap: var(--space-4);
    }

    .dnd-features-grid > :global(*) {
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        break-inside: avoid;
        margin-block-end: var(--space-4);
    }

    .dnd-features-text {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-1) var(--space-5) var(--space-5);
        font-family: var(--font-prose);
        font-size: var(--text-sm);
        line-height: 1.65;
        color: var(--ink-dim);
    }

    .dnd-features-tags {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1);
    }

    .dnd-features-counts {
        font-family: var(--font-body);
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-features-none {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }
</style>
