<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { CharacterCurrency, Currency } from '$lib/character.types'
  import type { Purse } from '$lib/party.svelte'
  import type { CoinSpec } from '$lib/rules/spec.types'
  import Drawer from '$components/ui/Drawer.svelte'
  import Field from '$components/ui/Field.svelte'

  let {
    open = $bindable(false),
    title,
    id,
    coins,
    held,
    worth,
    change = $bindable({}),
    onsubmit,
    status = '',
    acts
  }: {
    /** Whether the drawer is showing. */
    open?: boolean
    /** The name written at the head of the drawer. */
    title: string
    /** What the coin fields' ids start with, unique on the page. */
    id: string
    /** The coins of the rule system, in the order it lists them. */
    coins: CoinSpec[]
    /** The coin the purse holds now. */
    held: CharacterCurrency
    /** Lines of worth under the coins, each a label and an amount already written in the priced coin. */
    worth: { label: string; value: string }[]
    /** The amounts typed into the fields, by coin. */
    change?: Purse
    /** What pressing Enter in a field does. */
    onsubmit: () => void
    /** A line saying what the last act did. */
    status?: string
    /** The buttons that act on the typed amounts. */
    acts: Snippet
  } = $props()

  let priced = $derived(coins.find((coin) => coin.value === 1)?.id ?? '')

  function getRate(value: number): string {
    if (!priced || value === 1) return ''
    const named = coins.find((coin) => coin.value === value)?.id
    return value > 1 ? `1 ${named} = ${value} ${priced}` : `1 ${priced} = ${Math.round(1 / value)} ${named}`
  }
</script>

<Drawer bind:open {title}>
  <div class="dnd-coin-drawer">
    <ul class="coin-row">
      {#each coins as coin (coin.id)}
        <li class="coin" title={getRate(coin.value) || coin.title}>
          <span class="coin-figure">{held[coin.id as Currency] ?? 0}</span>
          <span class="coin-id">{coin.id}</span>
        </li>
      {/each}
    </ul>
    {#if worth.length > 0}
      <dl class="dnd-facts">
        {#each worth as line (line.label)}
          <dt>{line.label}</dt><dd>{line.value}</dd>
        {/each}
      </dl>
    {/if}
    <form class="coin-adjust" onsubmit={(event) => { event.preventDefault(); onsubmit() }}>
      <span class="coin-fields">
        {#each coins as coin (coin.id)}
          <Field label={coin.id} id="{id}-{coin.id}">
            <input id="{id}-{coin.id}" class="dnd-num" type="number" min="0" title={coin.title} bind:value={change[coin.id as Currency]} />
          </Field>
        {/each}
      </span>
      <span class="coin-acts">{@render acts()}</span>
    </form>
    {#if status}<span class="coin-status" role="status">{status}</span>{/if}
  </div>
</Drawer>

<style>
  .dnd-coin-drawer {
    display: grid;
    gap: var(--space-5);
  }

  .coin-row {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(4rem, 100%), 1fr));
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .coin {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-0);
    padding: var(--space-3) var(--space-2);
    border-radius: var(--radius-md);
    background: var(--ground-veil);
  }

  .coin-figure {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-xl);
    font-weight: 600;
    font-variant-numeric: lining-nums tabular-nums;
    line-height: 1.1;
    color: var(--ink);
  }

  .coin-id {
    font-size: var(--text-xs);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink-faint);
  }

  .coin-adjust {
    display: grid;
    gap: var(--space-3);
  }

  .coin-fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(4rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .coin-fields :global(input.dnd-num) {
    font-family: var(--font-figures);
    font-variant-numeric: lining-nums tabular-nums;
  }

  .coin-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .coin-status {
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }
</style>
