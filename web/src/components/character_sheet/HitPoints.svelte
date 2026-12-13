<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {ChangeActions} from "$lib/changelog";
  import {
    putDamage,
    putHealing,
    putTemporaryHitPoints,
    rollDeathSave,
    updateCharacterWithChangeLog
  } from "$lib/engine";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Ornament from "$components/ui/Ornament.svelte";
  import Meter from "$components/ui/Meter.svelte";

  const {onrest, shape = 'card'}: {
    /** Runs when the player asks to roll hit dice, and opens the short rest. */
    onrest?: () => void
    /** A card of its own, or one line that sits in a row beside the sheet's name. */
    shape?: 'card' | 'line'
  } = $props()

  const {info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let amount = $state(1)

  const hp = $derived($info.hp)
  const scope = $derived($rules.resolved?.scope)
  const saves = $derived(hp.deathSaves ?? {successes: 0, failures: 0})
  const successes = $derived(scope?.['derived.deathSaveSuccesses'] ?? 0)
  const failures = $derived(scope?.['derived.deathSaveFailures'] ?? 0)

  function putMax(event: Event) {
    const max = Math.max(1, parseInt((event.target as HTMLInputElement).value) || 1)
    updateCharacterWithChangeLog(
      'info',
      current => ({...current, hp: {...current.hp, max, current: Math.min(current.hp.current, max)}}),
      ChangeActions.HP_CHANGE,
      `Set maximum HP to ${max}`
    )
  }

  function putCurrent(event: Event) {
    const current = Math.max(0, Math.min(hp.max, parseInt((event.target as HTMLInputElement).value) || 0))
    updateCharacterWithChangeLog(
      'info',
      state => ({...state, hp: {...state.hp, current}}),
      ChangeActions.HP_CHANGE,
      `Set current HP to ${current}`
    )
  }

  function putTemp(event: Event) {
    putTemporaryHitPoints(Math.max(0, parseInt((event.target as HTMLInputElement).value) || 0))
  }

  function damage() {
    putDamage(amount)
    window.dispatchEvent(new CustomEvent('playSwordHit'))
  }

  function heal() {
    putHealing(amount)
    window.dispatchEvent(new CustomEvent('playHealSpell'))
  }

  async function deathSave() {
    if (!scope) return
    await rollDeathSave(scope)
  }
</script>

<div class="vitals" class:vitals-line={shape === 'line'} class:vitals-down={hp.current === 0}>
  <div class="vitals-head">
    <span class="dnd-label vitals-title">Hit points</span>
    <IconBtn title="Roll hit dice" disabled={!$rules.resolved} onclick={onrest}><Glyph name="dice" size="sm" /></IconBtn>
  </div>

  <div class="vitals-body">
    <div class="vitals-fields">
      <span class="vitals-field vitals-field-large">
        <span class="vitals-pair">
          <input class="dnd-num vitals-inline vitals-now" type="number" value={hp.current} onchange={putCurrent} min="0" max={hp.max} aria-label="Current hit points" title="Current hit points" />
          <span class="vitals-slash" aria-hidden="true">/</span>
          <input class="dnd-num vitals-inline" type="number" value={hp.max} onchange={putMax} min="1" aria-label="Maximum hit points" title="Maximum hit points" />
        </span>
      </span>

      <label class="vitals-field">
        <span class="vitals-word">Temp</span>
        <input class="dnd-num vitals-inline" type="number" value={hp.temporary} onchange={putTemp} min="0" title="Temporary hit points" />
      </label>
    </div>

    <div class="vitals-acts">
      <span class="vitals-step" role="group" aria-label="Damage and healing">
        <IconBtn title="Take {amount} damage, temporary hit points first" tone="ember" onclick={damage}><Glyph name="minus" size="sm" /></IconBtn>
        <span class="vitals-cell" title="How many hit points the damage or healing is">
          <input class="dnd-num vitals-amount" type="number" min="1" bind:value={amount} aria-label="Hit point amount" />
        </span>
        <IconBtn title="Heal {amount}, up to the maximum" tone="verdigris" onclick={heal}><Glyph name="add" size="sm" /></IconBtn>
      </span>
    </div>
  </div>

  <span class="vitals-bar"><Meter value={hp.current} max={hp.max} tone="life" size="sm" /></span>

  {#if hp.current === 0}
    <div class="vitals-death" role="group" aria-label="Death saves">
      <span class="vitals-tally" role="img" aria-label="{saves.successes} of {successes} successes">
        <span class="vitals-word">Saved</span>
        {#each Array.from({length: successes}, (_, i) => i) as index (index)}
          <Ornament name="quatrefoil" size="xs" tone={index < saves.successes ? 'verdigris' : 'ink'} />
        {/each}
      </span>
      <span class="vitals-tally" role="img" aria-label="{saves.failures} of {failures} failures">
        <span class="vitals-word">Failed</span>
        {#each Array.from({length: failures}, (_, i) => i) as index (index)}
          <Ornament name="quatrefoil" size="xs" tone={index < saves.failures ? 'ember' : 'ink'} />
        {/each}
      </span>
      <IconBtn title="Roll a death save" disabled={!scope || saves.successes >= successes || saves.failures >= failures} onclick={deathSave}><Glyph name="dice" size="sm" /></IconBtn>
    </div>
  {/if}
</div>

<style>
  .vitals {
    container-type: inline-size;
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
    padding: var(--space-4) var(--space-5) var(--space-5);
    border-radius: var(--radius-lg);
    background: radial-gradient(ellipse 90% 80% at 0% 100%, var(--ember-glow), transparent 65%), var(--ground-raised);
  }

  .vitals-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    min-block-size: 2.25rem;
  }

  .vitals-head > :global(.dnd-iconbtn) {
    color: var(--ink-faint);
  }

  .vitals-body {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-3) var(--space-4);
    min-width: 0;
  }

  .vitals-fields {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-5);
    min-width: 0;
  }

  .vitals-pair {
    display: inline-flex;
    align-items: baseline;
    gap: var(--space-1);
  }

  .vitals-field {
    display: inline-flex;
    align-items: baseline;
    gap: var(--space-2);
    min-width: 0;
  }

  .vitals-inline {
    inline-size: calc(3ch + var(--space-3));
    padding: 0 var(--space-1);
    background: none;
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    line-height: 1.1;
    color: var(--ink-dim);
  }

  .vitals-inline:hover {
    background: var(--ground-veil);
  }

  .vitals-field-large .vitals-inline {
    font-size: min(var(--text-3xl), 18cqi);
    letter-spacing: var(--tracking-tight);
  }

  .vitals-field-large .vitals-now {
    color: var(--ink);
  }

  .vitals-slash {
    font-family: var(--font-figures);
    font-size: var(--text-xl);
    color: var(--ink-faint);
  }

  .vitals-word {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .vitals-acts {
    display: flex;
    align-items: center;
  }

  .vitals-step {
    display: inline-flex;
    align-items: center;
    gap: var(--space-0);
    padding: var(--space-0);
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
  }

  .vitals-cell {
    display: flex;
  }

  .vitals-amount {
    inline-size: calc(3ch + var(--space-4));
    padding: var(--space-1);
    background: none;
  }

  .vitals-bar {
    display: block;
  }

  .vitals-down .vitals-now {
    color: var(--state-bad);
  }

  .vitals-death {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-5);
    min-width: 0;
  }

  .vitals-tally {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }

  .vitals-line {
    display: grid;
    grid-template-columns: max-content minmax(2rem, 1fr) auto;
    grid-template-areas: 'body bar head' 'death death death';
    align-items: center;
    gap: var(--space-1) var(--space-4);
    padding: var(--space-1) var(--space-2) var(--space-1) var(--space-5);
    border-radius: var(--radius-pill);
    background: var(--ground-raised);
  }

  .vitals-line .vitals-head {
    grid-area: head;
    min-block-size: 0;
  }

  .vitals-line .vitals-title {
    display: none;
  }

  .vitals-line .vitals-body {
    grid-area: body;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-4);
  }

  .vitals-line .vitals-fields {
    flex: none;
    flex-wrap: nowrap;
    gap: var(--space-4);
  }

  .vitals-line .vitals-pair,
  .vitals-line .vitals-field,
  .vitals-line .vitals-acts {
    flex: none;
  }

  .vitals-line .vitals-field-large .vitals-inline {
    font-size: var(--text-2xl);
  }

  .vitals-line .vitals-inline {
    font-size: var(--text-lg);
  }

  .vitals-line .vitals-bar {
    grid-area: bar;
  }

  .vitals-line .vitals-death {
    grid-area: death;
  }

  @container page (max-width: 36rem) {
    .vitals-line {
      grid-template-columns: max-content minmax(2rem, 1fr) auto;
      grid-template-areas: 'body body head' 'bar bar bar' 'death death death';
      border-radius: var(--radius-lg);
      padding: var(--space-2) var(--space-3) var(--space-3);
    }

    .vitals-line .vitals-body {
      flex-wrap: wrap;
      justify-content: space-between;
      gap: var(--space-2);
    }

    .vitals-line .vitals-fields {
      gap: var(--space-3);
    }
  }

  @media (max-width: 40rem) {
    .vitals-inline,
    .vitals-amount {
      min-block-size: 2.75rem;
    }
  }
</style>
