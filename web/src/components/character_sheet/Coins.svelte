<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { CharacterCurrency, Currency } from '$lib/character.types'
  import type { Purse } from '$lib/party.svelte'
  import type { CoinSpec } from '$lib/rules/spec.types'
  import Field from '$components/ui/Field.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import Stat from '$components/ui/Stat.svelte'

  let {
    title,
    id,
    coins,
    held,
    party,
    worth,
    change = $bindable({}),
    onsubmit,
    status = '',
    acts
  }: {
    /** The name written at the head of the coin part. */
    title: string
    /** The mark the coin part is reached by, and what its fields' ids start with, unique on the page. */
    id: string
    /** The coins of the rule system, in the order it lists them. */
    coins: CoinSpec[]
    /** The coin the purse holds now. */
    held: CharacterCurrency
    /** The party's total of each coin, written in grey beside the purse's own; without it no party line is drawn. */
    party?: Purse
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
</script>

<section class="dnd-coins dnd-panel dnd-frame" {id} aria-label={title}>
  <h3 class="dnd-coins-title"><Glyph name="gem" />{title}</h3>
  <ul class="dnd-coins-row">
    {#each coins as coin (coin.id)}
      <li class="dnd-coins-coin">
        <Stat value={held[coin.id as Currency] ?? 0} label={coin.id} sub={party ? `${party[coin.id as Currency] ?? 0} party` : undefined} />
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
  <form class="dnd-coins-adjust" onsubmit={(event) => { event.preventDefault(); onsubmit() }}>
    <span class="dnd-coins-fields">
      {#each coins as coin (coin.id)}
        <Field label={coin.id} id="{id}-{coin.id}">
          <input id="{id}-{coin.id}" class="dnd-num" type="number" min="0" bind:value={change[coin.id as Currency]} />
        </Field>
      {/each}
    </span>
    <span class="dnd-coins-acts">{@render acts()}</span>
  </form>
  {#if status}<span class="dnd-coins-status" role="status">{status}</span>{/if}
</section>

<style>
  .dnd-coins {
    display: grid;
    gap: var(--space-3);
    min-width: 0;
    padding: var(--space-4) var(--space-5);
    scroll-margin-block-start: var(--space-7);
  }

  .dnd-coins-title {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--ink);
  }

  .dnd-coins-title > :global(svg) {
    color: var(--metal);
  }

  .dnd-coins-row,
  .dnd-coins-fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(4rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .dnd-coins-row {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .dnd-coins-coin {
    display: flex;
    min-width: 0;
  }

  .dnd-coins-coin > :global(*) {
    flex: 1 1 auto;
  }

  .dnd-coins-adjust {
    display: grid;
    gap: var(--space-3);
  }

  .dnd-coins-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .dnd-coins-status {
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }
</style>
