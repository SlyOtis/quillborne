<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { CharacterCurrency, Currency } from '$lib/character.types'
  import type { Purse } from '$lib/party.svelte'
  import type { CoinSpec } from '$lib/rules/spec.types'
  import Field from '$components/ui/Field.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'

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

  let changing = $state(false)
</script>

<section class="dnd-purse dnd-panel dnd-frame" {id} aria-label={title}>
  <header class="dnd-purse-head">
    <h3 class="dnd-purse-title"><Glyph name="gem" />{title}</h3>
    <IconBtn title="Change the coin" onclick={() => (changing = true)}><Glyph name="add" /></IconBtn>
  </header>
  <ul class="dnd-purse-row">
    {#each coins as coin (coin.id)}
      <li class="dnd-purse-coin" style:--purse-tone="var(--{coin.tone ?? 'metal'})" aria-label="{held[coin.id as Currency] ?? 0} {coin.title}{party ? `, the party ${party[coin.id as Currency] ?? 0}` : ''}">
        <Glyph name="coin" />
        <span class="dnd-purse-figure">{held[coin.id as Currency] ?? 0}</span>
        {#if party}<span class="dnd-purse-party">/ {party[coin.id as Currency] ?? 0}</span>{/if}
        <span class="dnd-purse-id">{coin.id}</span>
      </li>
    {/each}
  </ul>
  {#if worth.length > 0}
    <p class="dnd-purse-worth">{worth.map((line) => `${line.label} ${line.value}`).join(' · ')}</p>
  {/if}
  {#if status}<span class="dnd-purse-status" role="status">{status}</span>{/if}
</section>

<BaseDialog isOpen={changing} onClose={() => (changing = false)} {title} description="Type the coin to add or remove, then press the act; nothing changes until you do." width="min(30rem, 100%)">
  <form class="dnd-purse-adjust" onsubmit={(event) => { event.preventDefault(); onsubmit() }}>
    <span class="dnd-purse-fields">
      {#each coins as coin (coin.id)}
        <Field label={coin.title} id="{id}-{coin.id}">
          <input id="{id}-{coin.id}" class="dnd-num" type="number" min="0" bind:value={change[coin.id as Currency]} />
        </Field>
      {/each}
    </span>
    <span class="dnd-purse-acts">{@render acts()}</span>
    {#if status}<span class="dnd-purse-status" role="status">{status}</span>{/if}
  </form>
</BaseDialog>

<style>
  .dnd-purse {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
    padding: var(--space-3) var(--space-5);
    scroll-margin-block-start: var(--space-7);
  }

  .dnd-purse-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    min-width: 0;
  }

  .dnd-purse-title {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-md);
    font-weight: 600;
    color: var(--ink);
  }

  .dnd-purse-title > :global(svg) {
    color: var(--metal);
  }

  .dnd-purse-row {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-4);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .dnd-purse-coin {
    display: inline-flex;
    align-items: baseline;
    gap: var(--space-1);
    white-space: nowrap;
  }

  .dnd-purse-coin > :global(svg) {
    align-self: center;
    color: var(--purse-tone);
  }

  .dnd-purse-figure {
    font-family: var(--font-figures);
    font-variation-settings: var(--font-display-axes);
    font-size: var(--text-lg);
    font-weight: 600;
    font-variant-numeric: lining-nums tabular-nums;
    color: var(--ink);
  }

  .dnd-purse-party,
  .dnd-purse-id {
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-purse-worth {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-purse-adjust {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-5);
  }

  .dnd-purse-fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(5rem, 100%), 1fr));
    gap: var(--space-2);
  }

  .dnd-purse-acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .dnd-purse-status {
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }
</style>
