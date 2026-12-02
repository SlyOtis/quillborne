<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {getCastingLines, getFeatLeft, getHeld, postFeatureUse, postTurn} from "$lib/engine";
  import {getAttackActions} from "$lib/rules/sheet";
  import ActionAttack from "./ActionAttack.svelte";
  import ActionSpecial from "./ActionSpecial.svelte";
  import FeatureUses from "./FeatureUses.svelte";
  import Button from "$components/ui/Button.svelte";
  import Row from "$components/ui/Row.svelte";

  const {actions, info, feats, inventory, proficients} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  const ORDER = ['Action', 'Bonus', 'Reaction', 'Other']

  let now = $state(Date.now())

  $effect(() => {
    const tick = setInterval(() => (now = Date.now()), 15000)
    return () => clearInterval(tick)
  })

  const held = $derived(getHeld($info, now))
  const cards = $derived(getAttackActions($actions, $inventory, $proficients, $rules.resolved).filter(a => a.layout === 'Attack').toSorted((a, b) => ORDER.indexOf(a.type) - ORDER.indexOf(b.type)))
  const specials = $derived($actions.filter(a => a.layout !== 'Attack'))
  const shaping = $derived($feats.filter(feat => feat.uses?.options?.length && feat.uses.options.every(one => one.form)))
  const limited = $derived($feats.filter(feat => feat.uses && !shaping.includes(feat)))
  const casting = $derived.by(() => {
    if (!$rules.resolved) return ''
    const lines = getCastingLines($info.spells, $rules.resolved)
    if (lines.length) return lines.map(line => `${line.title} ${line.attack >= 0 ? '+' : ''}${line.attack}, DC ${line.saveDc}`).join(' · ')
    if (!$info.spells?.modifier) return ''
    const attack = $rules.resolved.scope['derived.spellAttack'] ?? 0
    return `Spell attack ${attack >= 0 ? '+' : ''}${attack}, spell save DC ${$rules.resolved.scope['derived.spellSaveDc'] ?? 0}`
  })
  const formOf = (id?: string) => id ? $rules.system?.forms?.find(one => id === one.id) : undefined
</script>

<div class="root">
    <header class="head">
        <span class="casting">{casting}</span>
        <Button variant="ghost" size="sm" title="Start a new turn: no action taken yet" onclick={postTurn}>New turn</Button>
    </header>

    <div class="main">
        <ul class="cards">
            {#each cards as action (action.name)}
                <ActionAttack {action} {now} />
            {:else}
                <li class="note">No actions yet.</li>
            {/each}
        </ul>

        {#if shaping.length}
            <aside class="forms">
                {#each shaping as feat (feat.id)}
                    {@const left = getFeatLeft($feats, feat)}
                    {@const pool = $feats.find(one => one.id === feat.uses?.pool)}
                    <section class="form-group" aria-label={feat.title}>
                        <h3 class="dnd-heading form-title">{feat.title}</h3>
                        <p class="form-note">Costs one {pool?.title ?? feat.title} use, {left} left. Pick one.</p>
                        {#each feat.uses?.options ?? [] as option (option.id)}
                            {@const form = formOf(option.form)}
                            {@const on = held.some(one => one.kind === 'form' && one.id === option.form)}
                            <Row
                                title={option.title}
                                sub={option.description ?? form?.description}
                                mark={on ? 'Held' : undefined}
                                tone="ember"
                                {on}
                                onclick={() => { if (!on && left > 0) postFeatureUse(feat.id, option.id, $rules.system) }}
                            />
                        {/each}
                    </section>
                {/each}
            </aside>
        {/if}
    </div>

    {#if limited.length}
        <div class="divider"><span>Limited use features</span></div>
        <ul class="uses">
            {#each limited as feat (feat.id)}
                <FeatureUses {feat} />
            {/each}
        </ul>
    {/if}

    {#if specials.length}
        <div class="divider"><span>Other actions</span></div>
        <ul class="special">
            {#each specials as action (action.name)}
                <ActionSpecial {action}/>
            {/each}
        </ul>
    {/if}
</div>

<style>
    .root {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        width: 100%;
        min-width: 0;
        padding: 0 var(--space-3);
    }

    .head {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .casting {
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .main {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(min(16rem, 100%), 30%);
        align-items: start;
        gap: var(--space-4);
    }

    .main:not(:has(.forms)) {
        grid-template-columns: minmax(0, 1fr);
    }

    .cards, .uses, .special {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(15rem, 100%), 1fr));
        gap: var(--space-3);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .uses {
        grid-template-columns: repeat(auto-fill, minmax(min(18rem, 100%), 1fr));
    }

    .forms {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .form-group {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .form-title {
        margin: 0;
        font-size: var(--text-lg);
    }

    .form-note {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    .note {
        font-size: var(--text-sm);
        font-style: italic;
        color: var(--ink-dim);
    }

    .divider {
        padding: var(--space-1) var(--space-3);
        background:
            linear-gradient(180deg, color-mix(in srgb, var(--stone-light) 20%, transparent) 0%, color-mix(in srgb, var(--shadow-ink) 45%, transparent) 60%, color-mix(in srgb, var(--shadow-ink) 65%, transparent) 100%),
            var(--texture-noise),
            var(--stone);
        border-radius: var(--radius-sm);
        box-shadow: var(--bevel-up), inset 0 0 0 1px var(--metal-dim), inset 0 -1px 0 1px var(--keyline), 0 2px 4px var(--shade);
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--metal-bright);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    @container page (max-width: 760px) {
        .main {
            grid-template-columns: minmax(0, 1fr);
        }
    }
</style>
