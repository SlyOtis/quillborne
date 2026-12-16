<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {RulesState} from "$lib/rules/store";
  import {ChangeActions} from "$lib/changelog";
  import {
    putDamage,
    putHealing,
    putDeathSaves,
    putTemporaryHitPoints,
    rollDeathSave,
    updateCharacterWithChangeLog
  } from "$lib/engine";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import Button from "$components/ui/Button.svelte";
  import Field from "$components/ui/Field.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Ornament from "$components/ui/Ornament.svelte";
  import Meter from "$components/ui/Meter.svelte";
  import BaseDialog from "$components/BaseDialog.svelte";

  const {onrest}: {
    /** Runs when the player asks to roll hit dice, and opens the short rest. */
    onrest?: () => void
  } = $props()

  const {info} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let amount = $state<number | null>(null)
  let changing = $state(false)

  const hp = $derived($info.hp)
  const scope = $derived($rules.resolved?.scope)
  const saves = $derived(hp.deathSaves ?? {successes: 0, failures: 0})
  const successes = $derived(scope?.['derived.deathSaveSuccesses'] ?? 0)
  const failures = $derived(scope?.['derived.deathSaveFailures'] ?? 0)
  const hitDice = $derived($rules.resolved?.pools.find((pool) => pool.id === 'hitDice'))
  const die = $derived($info.class?.hitDice?.die || 8)
  const told = $derived(Math.max(0, Math.floor(Number(amount) || 0)))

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

  function close() {
    changing = false
    amount = null
  }

  function damage() {
    if (told > 0) {
      putDamage(told)
      window.dispatchEvent(new CustomEvent('playSwordHit'))
    }
    close()
  }

  function heal() {
    if (told > 0) {
      putHealing(told)
      window.dispatchEvent(new CustomEvent('playHealSpell'))
    }
    close()
  }

  function temp() {
    if (told > hp.temporary) putTemporaryHitPoints(told)
    close()
  }

  function getMarked(index: number, count: number): number {
    return index < count ? index : index + 1
  }

  async function deathSave() {
    if (!scope) return
    await rollDeathSave(scope)
  }
</script>

<div class="vitals dnd-frame" class:vitals-down={hp.current === 0}>
  <span class="dnd-label vitals-title">Hit points</span>

  <div class="vitals-body">
    <div class="vitals-fields">
      <span class="vitals-pair">
        <input class="dnd-num vitals-inline vitals-now" type="number" value={hp.current} onchange={putCurrent} min="0" max={hp.max} aria-label="Current hit points" title="Current hit points" />
        <span class="vitals-slash" aria-hidden="true">/</span>
        <input class="dnd-num vitals-inline" type="number" value={hp.max} onchange={putMax} min="1" aria-label="Maximum hit points" title="Maximum hit points" />
      </span>
      {#if hp.temporary}
        <span class="vitals-temp">+{hp.temporary} temp</span>
      {/if}
    </div>

    <div class="vitals-acts">
      <FrameBtn title="Change hit points" size="sm" onclick={() => (changing = true)}><Glyph name="heart" /></FrameBtn>
    </div>
  </div>

  <span class="vitals-bar"><Meter value={hp.current} max={hp.max} tone="life" size="sm" /></span>

  <div class="vitals-dice">
    <span class="dnd-label">Hit dice</span>
    <span class="vitals-dice-figure">{hitDice?.remaining ?? 0} / {hitDice?.max ?? 0} d{die}</span>
    <IconBtn title="Roll hit dice" tone="ink" disabled={!$rules.resolved} onclick={onrest}><Glyph name="dice" size="sm" /></IconBtn>
  </div>

  {#if hp.current === 0}
    <div class="vitals-death" role="group" aria-label="Death saves">
      <span class="vitals-tally" role="group" aria-label="{saves.successes} of {successes} successes">
        <span class="vitals-word">Saved</span>
        {#each Array.from({length: successes}, (_, i) => i) as index (index)}
          <IconBtn title="{index < saves.successes ? 'Clear' : 'Mark'} success {index + 1}" tone="verdigris" active={index < saves.successes} disabled={!scope} onclick={() => scope && putDeathSaves(getMarked(index, saves.successes), saves.failures, scope)}>
            <Ornament name="quatrefoil" size="xs" tone={index < saves.successes ? 'verdigris' : 'ink'} />
          </IconBtn>
        {/each}
      </span>
      <span class="vitals-tally" role="group" aria-label="{saves.failures} of {failures} failures">
        <span class="vitals-word">Failed</span>
        {#each Array.from({length: failures}, (_, i) => i) as index (index)}
          <IconBtn title="{index < saves.failures ? 'Clear' : 'Mark'} failure {index + 1}" tone="ember" active={index < saves.failures} disabled={!scope} onclick={() => scope && putDeathSaves(saves.successes, getMarked(index, saves.failures), scope)}>
            <Ornament name="quatrefoil" size="xs" tone={index < saves.failures ? 'ember' : 'ink'} />
          </IconBtn>
        {/each}
      </span>
      <IconBtn title="Roll a death save" disabled={!scope || saves.successes >= successes || saves.failures >= failures} onclick={deathSave}><Glyph name="dice" size="sm" /></IconBtn>
    </div>
  {/if}
</div>

<BaseDialog isOpen={changing} onClose={close} title="Change hit points" width="min(22.5rem, 100%)">
  <form class="vitals-change" onsubmit={(event) => { event.preventDefault(); damage() }}>
    <span class="vitals-change-now">
      <span class="vitals-change-figure">{hp.current}</span>
      <span class="vitals-change-max">/ {hp.max}{hp.temporary ? ` +${hp.temporary} temp` : ''}</span>
    </span>
    <Field label="Amount" id="hit-point-amount">
      <input id="hit-point-amount" type="number" min="0" inputmode="numeric" placeholder="Amount" bind:value={amount} />
    </Field>
    <div class="vitals-change-acts">
      <Button variant="danger" fill onclick={damage}>Damage</Button>
      <Button variant="secondary" fill onclick={heal}>Heal</Button>
      <Button variant="secondary" fill onclick={temp}>Temp HP</Button>
    </div>
    <Button variant="plain" fill onclick={close}>Close</Button>
  </form>
</BaseDialog>

<style>
  .vitals {
    container-type: inline-size;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-4) var(--space-5);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
  }

  .vitals-body {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-width: 0;
  }

  .vitals-fields {
    display: flex;
    flex: 1 1 auto;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-3);
    min-width: 0;
  }

  .vitals-pair {
    display: inline-flex;
    align-items: baseline;
    gap: var(--space-1);
  }

  .vitals-inline {
    inline-size: calc(3ch + var(--space-3));
    padding: 0 var(--space-1);
    background: none;
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    line-height: 1.1;
    color: var(--ink-dim);
  }

  .vitals-inline:hover {
    background: var(--ground-veil);
  }

  .vitals-now {
    font-size: min(var(--text-2xl), 16cqi);
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .vitals-slash {
    font-family: var(--font-figures);
    font-size: var(--text-lg);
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
    flex: none;
    align-items: center;
  }

  .vitals-temp {
    font-size: var(--text-sm);
    font-weight: 600;
    white-space: nowrap;
    color: var(--verdigris);
  }

  .vitals-change {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-5);
  }

  .vitals-change-now {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
  }

  .vitals-change-figure {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-2xl);
    font-weight: 700;
    color: var(--ink);
  }

  .vitals-change-max {
    color: var(--ink-faint);
  }

  .vitals-change-acts {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--space-2);
  }

  .vitals-bar {
    display: block;
  }

  .vitals-dice {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    padding-block-start: var(--space-2);
    background: var(--rule-fade) top / 100% var(--border-hair) no-repeat;
  }

  .vitals-dice-figure {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    color: var(--ink);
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

  @media (max-width: 40rem) {
    .vitals-inline {
      min-block-size: 2.75rem;
    }

    .vitals-change-acts {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
