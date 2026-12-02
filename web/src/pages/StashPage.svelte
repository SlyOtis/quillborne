<script lang="ts">
  import { onMount } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import {
    ApiError,
    getCampaign,
    getCampaignCharacters,
    getCharacter,
    getStash,
    isNpc,
    postStashGive,
    postStashTake,
    putStash,
    type PartyStash
  } from '$lib/api'
  import type { Campaign, Character } from '$lib/api/types'
  import type { CharacterCurrency, CharacterInventoryItem, Currency } from '$lib/character.types'
  import { getCoinValue } from '$lib/rules/sheet'
  import type { RuleSystem } from '$lib/rules/spec.types'
  import { getCarriedItems, getItemRoom, getItemSystem, getRarityInk, type Item } from '$lib/resources'
  import { user } from '$lib/stores/auth.store'
  import BaseDialog from '$components/BaseDialog.svelte'
  import CampaignBar, { SECTIONS, getSection } from '$components/campaign/CampaignBar.svelte'
  import ItemRow from '$components/campaign/ItemRow.svelte'
  import Button from '$components/ui/Button.svelte'
  import Chip from '$components/ui/Chip.svelte'
  import Drawer from '$components/ui/Drawer.svelte'
  import Dropdown from '$components/ui/Dropdown.svelte'
  import Field from '$components/ui/Field.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import Stops from '$components/ui/Stops.svelte'
  import StoredImage from '$components/ui/StoredImage.svelte'

  const campaignId = $derived($resolvedRoute.path.split('/').filter(Boolean)[2] ?? '')

  let campaign = $state<Campaign | null>(null)
  let stash = $state<PartyStash | null>(null)
  let party = $state<Character[]>([])
  let system = $state<RuleSystem | null>(null)
  let error = $state('')
  let told = $state('')
  let busy = $state(false)

  let drawnId = $state('')
  let drawerOpen = $state(false)
  let to = $state('')
  let count = $state(1)

  let putting = $state(false)
  let room = $state<Item[] | null>(null)
  let hunt = $state('')

  let coinOpen = $state(false)
  let coin = $state<CharacterCurrency>({})
  let coinTo = $state('')

  const isDm = $derived(Boolean($user && campaign?.dm_id === $user.user_id))
  const mine = $derived(party.filter((one) => one.user_id === $user?.user_id))
  const takers = $derived(isDm ? party : mine)
  const coins = $derived((system?.coins ?? []).map((one) => ({ ...one, id: one.id as Currency })))
  const drawn = $derived(stash?.items.find((one) => one.id === drawnId) ?? null)
  const face = $derived(system?.items?.categories?.find((one) => one.id === drawn?.type)?.art ?? '')
  const shown = $derived(
    (room ?? []).filter((one) => !one.locked && one.title.toLowerCase().includes(hunt.trim().toLowerCase())).sort((a, b) => a.title.localeCompare(b.title))
  )

  onMount(() => {
    void load()
  })

  async function load() {
    error = ''
    try {
      const [found, held, characters, rules] = await Promise.all([getCampaign(campaignId), getStash(campaignId), getCampaignCharacters(campaignId), getItemSystem()])
      campaign = found
      stash = held
      party = characters.filter((one) => !isNpc(one))
      system = rules
      if (!takers.some((one) => one.id === to)) to = takers[0]?.id ?? ''
      if (!takers.some((one) => one.id === coinTo)) coinTo = takers[0]?.id ?? ''
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    }
  }

  async function write(send: () => Promise<PartyStash>, done: string) {
    busy = true
    told = ''
    try {
      stash = await send()
      told = done
    } catch (reason) {
      if (reason instanceof ApiError && reason.status === 409) {
        await load()
        told = 'The stash or the sheet changed while it was open. It is read again; try once more.'
      } else {
        told = reason instanceof Error ? reason.message : String(reason)
      }
    } finally {
      busy = false
    }
  }

  async function sheetRevision(characterId: string): Promise<number> {
    const held = await getCharacter(characterId)
    if (!held) throw new Error('That character is gone.')
    return held.revision
  }

  function open(one: CharacterInventoryItem) {
    drawnId = one.id
    count = 1
    drawerOpen = true
  }

  async function take(one: CharacterInventoryItem) {
    const taker = party.find((entry) => entry.id === to)
    if (!stash || !taker) return
    const held = stash
    await write(
      async () => postStashTake(campaignId, { character_id: taker.id, character_revision: await sheetRevision(taker.id), item_id: one.id, quantity: count }, held.revision),
      `${count} ${one.title} went to ${taker.name}.`
    )
    if (!stash?.items.some((entry) => entry.id === one.id)) drawerOpen = false
  }

  async function takeCoin() {
    const taker = party.find((entry) => entry.id === coinTo)
    if (!stash || !taker) return
    const held = stash
    await write(
      async () => postStashTake(campaignId, { character_id: taker.id, character_revision: await sheetRevision(taker.id), coin }, held.revision),
      `The coin went to ${taker.name}.`
    )
    coin = {}
    coinOpen = false
  }

  async function openRoom() {
    putting = true
    if (room) return
    try {
      room = await getItemRoom()
    } catch (reason) {
      told = reason instanceof Error ? reason.message : String(reason)
    }
  }

  async function put(one: Item) {
    if (!stash) return
    const held = stash
    const added = getCarriedItems(one, room ?? [])
    await write(() => putStash(campaignId, { items: [...held.items, ...added], coin: held.coin }, held.revision), `${one.title} is in the stash.`)
  }

  async function putCoin(id: Currency, event: Event) {
    if (!stash) return
    const held = stash
    const value = Math.max(0, parseInt((event.target as HTMLInputElement).value) || 0)
    await write(() => putStash(campaignId, { items: held.items, coin: { ...held.coin, [id]: value } }, held.revision), 'The coin is set.')
  }

  function openStop(where: string) {
    if (where === 'stash') return
    if (where === 'vehicles' || where === 'items' || where === 'entries' || where === 'places' || where === 'maps' || where === 'sessions') {
      navigate(`/main/campaign/${campaignId}/${where}`)
      return
    }
    navigate(where === 'overview' ? `/main/campaign/${campaignId}` : `/main/campaign/${campaignId}?tab=${where}`)
  }

  function openSection(id: string) {
    openStop(SECTIONS.find((entry) => entry.id === id)?.under[0]?.id ?? id)
  }
</script>

<Shell drawers title={campaign ? `${campaign.name} · Stash` : 'Stash'} width="wide">
  {#snippet nav()}
    <Stops stops={SECTIONS} stop={getSection('stash')} onopen={openSection} />
  {/snippet}

  {#snippet band()}
    <CampaignBar stop="stash" onopen={openStop} />
  {/snippet}

  <div class="stash">
    {#if error}
      <p class="stash-note" role="alert">{error}</p>
    {:else if !stash}
      <div class="dnd-loading"><span class="dnd-spinner"></span></div>
    {:else}
      <section class="stash-coin" aria-label="Coin">
        <span class="coins">
          {#each coins as one (one.id)}
            <Field label={one.id} id="stash-coin-{one.id}">
              <input id="stash-coin-{one.id}" class="dnd-num" type="number" min="0" title={one.title} value={stash.coin[one.id] ?? 0} disabled={busy} onchange={(event) => putCoin(one.id, event)} />
            </Field>
          {/each}
        </span>
        <span class="stash-worth">{system ? `${getCoinValue(stash.coin, system)} gp in all` : ''}</span>
        <span class="stash-acts">
          {#if takers.length}
            <Button variant="secondary" size="sm" title="Take coin from the stash into a sheet" onclick={() => (coinOpen = true)}>Take coin</Button>
          {/if}
          <Button variant="secondary" size="sm" title="Put an item into the stash" onclick={openRoom}>Put in stash</Button>
        </span>
      </section>

      <span class="stash-note" role="status">{told}</span>

      <ul class="stash-items">
        {#each stash.items as one (one.id)}
          <li>
            <button type="button" class="stash-row" title="Show {one.title}" onclick={() => open(one)}>
              <b style:--item-ink={getRarityInk(one.rarity)}>{one.title}</b>
              <span>{one.subtype ?? one.type}</span>
              {#if one.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
              <span class="stash-count">{one.quantity}</span>
            </button>
          </li>
        {:else}
          <li class="stash-note">The stash is empty.</li>
        {/each}
      </ul>
    {/if}
  </div>
</Shell>

<Drawer bind:open={drawerOpen} title={drawn?.title ?? ''}>
  {#if drawn}
    <div class="stash-drawn">
      {#if face}
        <span class="stash-drawn-face"><StoredImage src={face} alt={drawn.title} /></span>
      {/if}
      <span class="stash-drawn-line">
        <span>{drawn.subtype ?? drawn.type}</span>
        <Chip still rarity={drawn.rarity}>{drawn.rarity}</Chip>
        {#if drawn.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
      </span>
      <dl class="dnd-facts">
        <dt>Quantity</dt><dd>{drawn.quantity}</dd>
        <dt>Weight</dt><dd>{drawn.weight} lb</dd>
        <dt>Worth</dt><dd>{drawn.value.amount} {drawn.value.currency}</dd>
      </dl>
      {#if drawn.description}<p class="stash-drawn-prose">{drawn.description}</p>{/if}
      {#if takers.length}
        <span class="stash-drawn-acts">
          <Dropdown label="Take into" value={to} options={takers.map((one) => ({ value: one.id, label: one.name }))} glyph="character" onchange={(value) => (to = value)} />
          {#if drawn.quantity > 1}
            <Field label="How many" id="stash-count">
              <input id="stash-count" class="dnd-num" type="number" min="1" max={drawn.quantity} bind:value={count} />
            </Field>
          {/if}
          <Button variant="secondary" size="sm" loading={busy} disabled={busy || !to} title="Take {drawn.title} into the sheet" onclick={() => drawn && take(drawn)}>Take</Button>
        </span>
      {:else}
        <p class="stash-note">Seat a character at the table to take from the stash.</p>
      {/if}
    </div>
  {/if}
</Drawer>

<BaseDialog bind:isOpen={coinOpen} title="Take coin" width="min(36rem, 94vw)">
  <form class="stash-form" onsubmit={(event) => { event.preventDefault(); void takeCoin() }}>
    <Dropdown label="Take into" value={coinTo} options={takers.map((one) => ({ value: one.id, label: one.name }))} glyph="character" onchange={(value) => (coinTo = value)} />
    <span class="coins">
      {#each coins as one (one.id)}
        <Field label={one.id} id="take-coin-{one.id}">
          <input
            id="take-coin-{one.id}"
            class="dnd-num"
            type="number"
            min="0"
            max={stash?.coin[one.id] ?? 0}
            title={one.title}
            value={coin[one.id] ?? 0}
            onchange={(event) => (coin = { ...coin, [one.id]: Math.max(0, parseInt((event.target as HTMLInputElement).value) || 0) })}
          />
        </Field>
      {/each}
    </span>
    <span class="stash-acts">
      <Button type="submit" size="sm" loading={busy} disabled={busy || !coinTo}>Take coin</Button>
    </span>
  </form>
</BaseDialog>

<BaseDialog bind:isOpen={putting} title="Put in stash" width="min(56rem, 94vw)" maxHeight="88vh">
  <div class="stash-form">
    <SearchInput bind:value={hunt} placeholder="Search the items you reach..." label="Search the items you reach" />
    {#if room === null}
      <div class="dnd-loading"><span class="dnd-spinner"></span></div>
    {:else}
      <div class="stash-room">
        {#each shown as one (one.id)}
          <ItemRow item={one} room mark="Put" onclick={busy ? undefined : () => put(one)} />
        {:else}
          <span class="stash-note">No item you reach answers to that.</span>
        {/each}
      </div>
    {/if}
    <span class="stash-acts">
      <span class="stash-note" role="status">{told}</span>
      <Button variant="secondary" size="sm" onclick={() => (putting = false)}>Done</Button>
    </span>
  </div>
</BaseDialog>

<style>
  .stash {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    width: 100%;
  }

  .stash-coin {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    background: var(--texture-noise), linear-gradient(180deg, var(--ground-deep) 0%, var(--ground) 100%);
    border: var(--border-hair) solid color-mix(in srgb, var(--metal-dim) 60%, transparent);
    border-radius: var(--radius-sm);
    box-shadow: var(--bevel-down);
  }

  .coins {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: var(--space-2);
    min-width: 0;
  }

  .stash-worth {
    font-family: var(--font-figures);
    font-size: var(--text-xs);
    color: var(--ink-dim);
  }

  .stash-acts,
  .stash-drawn-acts,
  .stash-drawn-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }

  .stash-items {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .stash-row {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-2) var(--space-3);
    width: 100%;
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    box-shadow: inset 0 -1px 0 color-mix(in srgb, var(--metal-dim) 40%, transparent);
    color: var(--ink-dim);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }

  .stash-row:hover,
  .stash-row:focus-visible {
    background-color: color-mix(in srgb, var(--ember) 9%, transparent);
  }

  .stash-row b {
    font-family: var(--font-display);
    color: var(--item-ink);
  }

  .stash-count {
    margin-inline-start: auto;
    font-family: var(--font-figures);
    color: var(--ink);
  }

  .stash-drawn,
  .stash-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .stash-form {
    padding: var(--space-4) var(--space-5) var(--space-5);
  }

  .stash-drawn-face {
    display: block;
    aspect-ratio: 1;
    overflow: hidden;
    border-radius: var(--radius-md);
    box-shadow: var(--bevel-down);
  }

  .stash-drawn-face :global(img) {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .stash-drawn-line {
    font-style: italic;
    color: var(--ink-dim);
  }

  .stash-drawn-prose {
    margin: 0;
    color: var(--ink);
  }

  .stash-room {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    max-height: min(32rem, 52vh);
    overflow-y: auto;
    padding: var(--space-1);
  }

  .stash-note {
    font-size: var(--text-xs);
    font-style: italic;
    color: var(--ink-dim);
  }
</style>
