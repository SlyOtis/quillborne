<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {deleteHeld, getConcentrationDc, getHeld, rollConcentration} from "$lib/engine";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";

  const {info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let now = $state(Date.now())

  $effect(() => {
    const tick = setInterval(() => (now = Date.now()), 15000)
    return () => clearInterval(tick)
  })

  const held = $derived(getHeld($info, now))
  const KINDS = {concentration: 'Concentration', spell: 'Active', form: 'Form', omen: 'Omen'} as const
  const GLYPHS = {concentration: 'eye', spell: 'sparkles', form: 'star', omen: 'moon'} as const

  const left = (until: number) => Math.max(1, Math.round((until - now) / 60000))

  async function save() {
    if ($rules.resolved) await rollConcentration($rules.resolved)
  }
</script>

{#if held.length}
    <section class="dnd-held" aria-label="Held">
        {#each held as one (one.id)}
            <span class="dnd-held-one">
                <Chip still glyph={GLYPHS[one.kind]}>{KINDS[one.kind]}: {one.title}{one.until ? `, ${left(one.until)} min` : ''}</Chip>
                {#if one.note}
                    <span class="dnd-held-note" class:dnd-held-note-good={one.tone === 'good'} class:dnd-held-note-bad={one.tone === 'bad'}>{one.note}</span>
                {/if}
                {#if one.kind === 'concentration' && one.damage !== undefined && $rules.system}
                    <span class="dnd-held-save">Took {one.damage}, save DC {getConcentrationDc($rules.system, one.damage)}</span>
                    <Button variant="secondary" size="sm" disabled={!$rules.resolved} onclick={save}>Roll save</Button>
                {/if}
                <IconBtn title="Drop {one.title}" tone="ink" onclick={() => deleteHeld(one.id)}>
                    <Glyph name="close" size="sm" />
                </IconBtn>
            </span>
        {/each}
    </section>
{/if}

<style>
    .dnd-held {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-4);
        min-width: 0;
    }

    .dnd-held-one {
        display: inline-flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        font-size: var(--text-sm);
    }

    .dnd-held-note {
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .dnd-held-note-good {
        color: var(--state-good);
    }

    .dnd-held-note-bad {
        color: var(--state-bad);
    }

    .dnd-held-save {
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }
</style>
