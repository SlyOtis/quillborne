<script lang="ts">
  import {getContext} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {Currency} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {getCarriedWeight, getCoinValue, getEncumbrance, getInventoryValue} from "$lib/rules/sheet";
  import {addCurrencies, putCurrency} from "$lib/engine";
  import {getShiftedPurse, type Purse} from "$lib/party.svelte";
  import CoinDrawer from "$components/character_sheet/CoinDrawer.svelte";
  import Button from "$components/ui/Button.svelte";
  import Glyph from "$components/ui/Glyph.svelte";
  import Meter from "$components/ui/Meter.svelte";

  const {inventory, info, currency} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let coins = $derived(($rules.system?.coins ?? []).map(coin => ({...coin, id: coin.id as Currency})))
  let coinIds = $derived(coins.map(coin => coin.id))
  let priced = $derived(coins.find(coin => coin.value === 1)?.id ?? '')
  let capacity = $derived($rules.resolved?.scope['derived.carryCapacity'] ?? $info.carry_capacity)
  let carried = $derived($rules.system ? Number(getCarriedWeight($inventory, $currency, $rules.system).toFixed(2)) : 0)
  let encumbrance = $derived($rules.resolved ? getEncumbrance(carried, $rules.resolved) : null)
  let valuables = $derived(addCurrencies(getInventoryValue($inventory), $currency))
  let held = $derived(coins.filter(coin => ($currency[coin.id] ?? 0) > 0))

  let open = $state(false)
  let adjust = $state<Purse>({})
  let adjusting = $derived(coins.some(coin => (adjust[coin.id] ?? 0) > 0))

  function putAdjusted(sign: 1 | -1) {
    putCurrency({...$currency, ...getShiftedPurse($currency, adjust, sign, coinIds)})
    adjust = {}
  }
</script>

<div class="dnd-carried" class:dnd-carried-heavy={Boolean(encumbrance)} role="group" aria-label="Weight carried and coin">
  <span class="dnd-carried-part" title={encumbrance ? `${encumbrance.title}. ${encumbrance.effect}` : 'Unencumbered'}>
    <Glyph name="scale" size="sm" />
    <span class="dnd-carried-figure">{carried}<span class="dnd-carried-quiet">/{capacity} lb</span></span>
    <span class="dnd-carried-bar"><Meter value={carried} max={capacity} tone={encumbrance ? 'ember' : 'metal'} size="sm" label="Weight carried" /></span>
    <span class="dnd-carried-word">{encumbrance?.title ?? 'Unencumbered'}</span>
  </span>
  {#if $rules.system}
    <span class="dnd-carried-sep" aria-hidden="true"></span>
    <button type="button" class="dnd-carried-part dnd-carried-purse" title="Manage coin" onclick={() => (open = true)}>
      <Glyph name="gem" size="sm" />
      {#each held as coin (coin.id)}
        <span class="dnd-carried-figure">{$currency[coin.id]}<span class="dnd-carried-quiet"> {coin.id}</span></span>
      {:else}
        <span class="dnd-carried-figure">0<span class="dnd-carried-quiet"> {priced}</span></span>
      {/each}
    </button>
  {/if}
</div>

{#if $rules.system}
  <CoinDrawer bind:open bind:change={adjust} title="Manage coin" id="adjust" coins={coins} held={$currency} worth={[{label: 'Coin carried', value: `${getCoinValue($currency, $rules.system)} ${priced}`}, {label: 'Total valuables', value: `${getCoinValue(valuables, $rules.system)} ${priced}`}]} onsubmit={() => putAdjusted(1)}>
    {#snippet acts()}
      <Button type="submit" size="sm" disabled={!adjusting}>Add</Button>
      <Button variant="danger" size="sm" disabled={!adjusting} onclick={() => putAdjusted(-1)}>Remove</Button>
      <Button variant="ghost" size="sm" disabled={!adjusting} onclick={() => (adjust = {})}>Clear</Button>
    {/snippet}
  </CoinDrawer>
{/if}

<style>
  .dnd-carried {
    --carried-rule: linear-gradient(90deg, transparent, color-mix(in srgb, var(--metal) 50%, transparent) 6% 94%, transparent);
    position: relative;
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-3);
    max-inline-size: 100%;
    min-width: 0;
    padding: var(--space-0) var(--space-5);
    background: var(--carried-rule) top / 100% var(--border-hair) no-repeat, var(--carried-rule) bottom / 100% var(--border-hair) no-repeat;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    letter-spacing: var(--tracking-wide);
    color: var(--ink);
  }

  .dnd-carried::before,
  .dnd-carried::after {
    content: '';
    position: absolute;
    inset-block-start: 50%;
    inline-size: 0.4rem;
    block-size: 0.4rem;
    background: var(--metal);
    -webkit-mask: var(--mark-diamond) center / contain no-repeat;
    mask: var(--mark-diamond) center / contain no-repeat;
    transform: translateY(-50%);
    pointer-events: none;
  }

  .dnd-carried::before {
    inset-inline-start: var(--space-1);
  }

  .dnd-carried::after {
    inset-inline-end: var(--space-1);
  }

  .dnd-carried-part {
    display: inline-flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    min-block-size: 2rem;
    color: var(--metal);
  }

  .dnd-carried-purse {
    padding: 0 var(--space-2);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    font: inherit;
    cursor: pointer;
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-carried-purse:hover {
    background: var(--ground-veil);
  }

  .dnd-carried-purse:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-carried-figure {
    font-family: var(--font-figures);
    font-size: var(--text-md);
    font-weight: 600;
    font-variant-numeric: tabular-nums lining-nums;
    white-space: nowrap;
    color: var(--ink);
  }

  .dnd-carried-quiet {
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-faint);
  }

  .dnd-carried-bar {
    display: block;
    inline-size: var(--space-7);
  }

  .dnd-carried-word {
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    white-space: nowrap;
    color: var(--ink-faint);
  }

  .dnd-carried-heavy .dnd-carried-word {
    color: var(--state-warn);
  }

  .dnd-carried-sep {
    align-self: stretch;
    inline-size: var(--border-hair);
    margin-block: var(--space-1);
    background: color-mix(in srgb, var(--metal) 45%, transparent);
  }
</style>
