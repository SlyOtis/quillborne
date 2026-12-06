<script lang="ts">
  import {getContext, tick} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {Character, Currency} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {getAttunement, getCarriedWeight, getChargesLeft, getCoinValue, getContainer, getContainerLoad, getContainers, getEncumbrance, getInventoryValue, getItemFilter, getRecharging, isConsumable, isItemApplied} from "$lib/rules/sheet";
  import {getCarriedItems, getEmptyItemFilter, getGrantLines, getItemRoom, getRarityInk, isItemShown, type Item} from "$lib/resources";
  import {addCurrencies, deleteItem, postItem, postItemUse, postRecharge, postStashMove, putAttunement, putCharges, putCurrency, putEquipped, putIdentified, putInside, putItem, putReplacedAttunement} from "$lib/engine";
  import {navigate} from "sly-svelte-location-router";
  import {ApiError, getStashStream, putStash, type PartyStash} from "$lib/api";
  import {user} from "$lib/stores/auth.store";
  import {currentCampaignId, userCampaigns} from "$lib/stores/campaign.store";
  import BaseDialog from "$components/BaseDialog.svelte";
  import ItemFilters from "$components/campaign/ItemFilters.svelte";
  import ItemRow from "$components/campaign/ItemRow.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Drawer from "$components/ui/Drawer.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import Field from "$components/ui/Field.svelte";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import PillTabs from "$components/ui/PillTabs.svelte";
  import Pool from "$components/ui/Pool.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import Sigil from "$components/ui/Sigil.svelte";
  import StoredImage from "$components/ui/StoredImage.svelte";

  type InventoryItem = Character['inventory'][number]

  const {inventory, info, currency} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let coins = $derived(($rules.system?.coins ?? []).map(coin => ({...coin, id: coin.id as Currency})))
  let priced = $derived(coins.find(coin => coin.value === 1)?.id ?? '')
  let categories = $derived($rules.system?.items?.categories ?? [])
  let isDm = $derived(Boolean($currentCampaignId && $user && $userCampaigns.find(one => one.id === $currentCampaignId)?.dm_id === $user.user_id))
  let identifyError = $state('')
  let calls = $derived(($rules.system?.recharges ?? []).filter(one => !one.rests?.length && getRecharging($inventory, [one.id]).length > 0))

  let carryCapacity = $derived($rules.resolved?.scope['derived.carryCapacity'] ?? $info.carry_capacity)
  let carriedWeight = $derived($rules.system ? Number(getCarriedWeight($inventory, $currency, $rules.system).toFixed(2)) : 0)
  let encumbrance = $derived($rules.resolved ? getEncumbrance(carriedWeight, $rules.resolved) : null)
  let inventoryValue = $derived(getInventoryValue($inventory))

  let totalValuables = $derived(addCurrencies(inventoryValue, $currency))
  let searchInput = $state('')

  let asked = $derived(searchInput.trim().toLowerCase())
  let filteredItems = $derived($inventory.filter(val => !asked || [
    ...val.attributes,
    val.description,
    ...(val.enchantments ?? []).flatMap(ench => [ench.name, ench.description]),
    val.rarity,
    val.subtype,
    val.type,
    val.title
  ].some(text => text?.toLowerCase().includes(asked))))
  let filters = $derived(($rules.system?.items?.filters ?? []).filter(one => $inventory.some(item => getItemFilter(item, $rules.system!) === one.id)))
  let quick = $state('')
  let narrowed = $derived(quick && !quick.startsWith('in:') && $rules.system && filters.some(one => one.id === quick) ? filteredItems.filter(item => getItemFilter(item, $rules.system!) === quick) : filteredItems)
  let stores = $derived($inventory.filter(store => $inventory.some(item => getContainer($inventory, item)?.id === store.id)))
  let storeQuick = $derived(quick.startsWith('in:') && stores.some(store => quick === `in:${store.id}`))
  let shownStores = $derived(stores.filter(store => (!storeQuick || quick === `in:${store.id}`) && getHeld(store).length > 0))
  let equipment = $derived(storeQuick ? [] : narrowed.filter(item => !getContainer($inventory, item) && !stores.includes(item)))
  let folded = $state<string[]>([])

  let attunement = $derived($rules.resolved?.system.items ? getAttunement($inventory, $rules.resolved) : null)
  let attunable = $derived($inventory.filter(item => item.attunement?.required))
  let waitingId = $state('')
  let waiting = $derived($inventory.find(item => item.id === waitingId && item.attunement?.required && !item.attunement.attuned) ?? null)
  let bonds = $state<HTMLElement>()

  let adding = $state(false)
  let room = $state<Item[] | null>(null)
  let roomError = $state('')
  let filter = $state(getEmptyItemFilter())
  let added = $state('')
  let reached = $derived((room ?? []).filter(one => !one.locked))
  let found = $derived(reached.filter(one => isItemShown(one, filter)).sort((a, b) => a.title.localeCompare(b.title)))

  function openRoom(to = 'mine') {
    addingTo = to
    adding = true
    added = ''
    if (room) return
    roomError = ''
    getItemRoom()
      .then(items => (room = items))
      .catch(reason => (roomError = reason instanceof Error ? reason.message : String(reason)))
  }

  function addFromRoom(one: Item) {
    const id = $currentCampaignId
    if (addingTo === PARTY && id) {
      void postMove(held => putStash(id, {items: [...held.items, ...getCarriedItems(one, room ?? [])], coin: held.coin}, held.revision), '').then(done => (added = done ? `${one.title} is in the party inventory.` : told))
      return
    }
    for (const carried of getCarriedItems(one, room ?? [])) postItem(carried)
    added = `${one.title} is in the pack.`
  }

  function writeOwn() {
    adding = false
    navigate($currentCampaignId ? `/main/campaign/${$currentCampaignId}/items/create` : '/main/items/create')
  }

  function openPage(item: InventoryItem) {
    if (item.origin) navigate(`/main/items/${item.origin.id}`)
  }

  function getGives(item: InventoryItem): string {
    if (!item.grants || !$rules.system) return ''
    return getGrantLines(item.grants, $rules.system).map(line => `${line.label} ${line.value}`).join(' · ')
  }

  function getTypeLine(item: InventoryItem): string {
    return item.origin ? item.subtype ?? item.type : item.type
  }

  async function attune(item: InventoryItem) {
    if (putAttunement(item, true, attunement?.slots ?? 0)) {
      waitingId = ''
      return
    }
    waitingId = item.id
    await tick()
    bonds?.scrollIntoView({behavior: 'smooth', block: 'nearest'})
  }

  function endAttunement(item: InventoryItem) {
    putAttunement(item, false, attunement?.slots ?? 0)
  }

  function replace(item: InventoryItem) {
    if (waiting && putReplacedAttunement(item, waiting, attunement?.slots ?? 0)) waitingId = ''
  }

  function getEquipIcon(itemType: string): GlyphName {
    return (categories.find(one => one.id === itemType)?.glyph as GlyphName | undefined) ?? 'gear'
  }

  function isUsed(item: InventoryItem): boolean {
    return Boolean($rules.system && (item.properties?.use || isConsumable(item, $rules.system)))
  }

  function identify(item: InventoryItem) {
    identifyError = ''
    if ($currentCampaignId) putIdentified(item, $currentCampaignId).catch(reason => (identifyError = reason instanceof Error ? reason.message : String(reason)))
  }

  function useItem(item: InventoryItem) {
    if ($rules.system) void postItemUse(item, $rules.system)
  }


  function getHeld(container: InventoryItem): InventoryItem[] {
    return narrowed.filter(item => getContainer($inventory, item)?.id === container.id && !stores.includes(item))
  }

  function getWeight(items: InventoryItem[]): number {
    return Number(items.reduce((all, item) => all + item.weight * item.quantity, 0).toFixed(2))
  }

  function putFolded(id: string) {
    folded = folded.includes(id) ? folded.filter(one => one !== id) : [...folded, id]
  }

  function putFilter(id: string) {
    quick = id === quick ? '' : id
  }

  let drawerOpen = $state(false)
  let drawnId = $state('')
  let picture = $state('')
  let drawn = $derived($inventory.find(item => item.id === drawnId) ?? null)
  let face = $derived(picture || categories.find(one => one.id === drawn?.type)?.art || '')

  function openDrawer(item: InventoryItem) {
    drawnId = item.id
    picture = ''
    drawerOpen = true
    if (!item.origin || item.unidentified) return
    const origin = item.origin.id
    ;(room ? Promise.resolve(room) : getItemRoom().then(items => (room = items)))
      .then(items => {
        if (drawnId === item.id) picture = items.find(one => one.id === origin)?.image ?? ''
      })
      .catch(() => (picture = ''))
  }

  function getDamageLine(damage: {amount: number, dice: number, type: string}): string {
    const type = $rules.system?.damageTypes?.find(one => one.id === damage.type)?.title ?? damage.type
    return `${damage.amount}d${damage.dice}${type ? ` ${type.toLowerCase()}` : ''}`
  }

  function getPlaces(item: InventoryItem): {value: string, label: string}[] {
    return [{value: '', label: 'Carried loose'}, ...getContainers($inventory, item).map(one => ({value: one.id, label: `In ${one.title}`})), ...($currentCampaignId ? [{value: PARTY, label: 'Party inventory'}] : [])]
  }

  const PARTY = 'party'
  let side = $state('mine')
  let stash = $state<PartyStash | null>(null)
  let told = $state('')
  let moving = $state(false)
  let partyName = $derived($userCampaigns.find(one => one.id === $currentCampaignId)?.name ?? '')
  let partyItems = $derived((stash?.items ?? []).filter(item => !asked || [item.title, item.type, item.subtype, item.rarity, item.description, ...item.attributes].some(text => text?.toLowerCase().includes(asked))))
  let partyWeight = $derived(Number((stash?.items ?? []).reduce((all, item) => all + item.weight * item.quantity, 0).toFixed(2)))
  let partyOpen = $state(false)
  let partyId = $state('')
  let partyCount = $state(1)
  let partyDrawn = $derived(stash?.items.find(item => item.id === partyId) ?? null)
  let partyCoinOpen = $state(false)
  let partyAdjust = $state<Partial<Record<Currency, number>>>({})
  let partyAdjusting = $derived(coins.some(coin => (partyAdjust[coin.id] ?? 0) > 0))
  let addingTo = $state('mine')

  $effect(() => {
    const id = $currentCampaignId
    stash = null
    if (!id) {
      side = 'mine'
      return
    }
    return getStashStream(id, held => (stash = held))
  })

  async function postMove(send: (held: PartyStash) => Promise<PartyStash>, done: string): Promise<boolean> {
    const id = $currentCampaignId
    if (!id || !stash) return false
    moving = true
    told = ''
    try {
      const held = stash.revision === 0 ? await putStash(id, {items: stash.items, coin: stash.coin}, 0) : stash
      stash = await send(held)
      told = done
      return true
    } catch (reason) {
      told = reason instanceof ApiError && reason.status === 409 ? 'The party inventory changed while it was open. It is read again; try once more.' : reason instanceof Error ? reason.message : String(reason)
      return false
    } finally {
      moving = false
    }
  }

  function getAdjusted(adjust: Partial<Record<Currency, number>>): Partial<Record<Currency, number>> {
    return Object.fromEntries(coins.map(coin => [coin.id, Math.max(0, Math.floor(adjust[coin.id] ?? 0))]).filter(([, amount]) => Number(amount) > 0))
  }

  function give(item: InventoryItem) {
    const id = $currentCampaignId
    if (!id) return
    drawerOpen = false
    void postMove(held => postStashMove(id, false, {item_id: item.id}, held.revision), `${item.title} is in the party inventory.`)
  }

  function putPlace(item: InventoryItem, value: string) {
    if (value === PARTY) give(item)
    else putInside(item, value)
  }

  function openParty(item: InventoryItem) {
    partyId = item.id
    partyCount = 1
    partyOpen = true
  }

  async function take(item: InventoryItem, quantity: number): Promise<boolean> {
    const id = $currentCampaignId
    if (!id) return false
    const count = Math.min(item.quantity, Math.max(1, Math.floor(quantity) || 1))
    const done = await postMove(held => postStashMove(id, true, {item_id: item.id, quantity: count}, held.revision), `${count} ${item.title} went into your inventory.`)
    if (done && !stash?.items.some(one => one.id === item.id)) partyOpen = false
    return done
  }

  async function useParty(item: InventoryItem) {
    if (!(await take(item, 1))) return
    const held = $inventory.find(one => one.id === item.id)
    if (held) useItem(held)
    told = `Used ${item.title} from the party inventory.`
  }

  async function equipParty(item: InventoryItem) {
    if (!(await take(item, 1))) return
    const held = $inventory.find(one => one.id === item.id)
    if (held) putEquipped(held, true)
    told = `${item.title} came out of the party inventory and is equipped.`
  }

  async function moveCoin(takeCoin: boolean) {
    const id = $currentCampaignId
    const coin = getAdjusted(partyAdjust)
    if (!id) return
    if (await postMove(held => postStashMove(id, takeCoin, {coin}, held.revision), takeCoin ? 'The coin went into your purse.' : 'The coin went to the party.')) partyAdjust = {}
  }

  async function putPartyCoin(sign: 1 | -1) {
    const id = $currentCampaignId
    const coin = getAdjusted(partyAdjust)
    if (!id) return
    if (await postMove(held => putStash(id, {items: held.items, coin: Object.fromEntries(coins.map(one => [one.id, Math.max(0, (held.coin[one.id] ?? 0) + sign * (coin[one.id] ?? 0))]))}, held.revision), sign > 0 ? 'The coin is in the party inventory.' : 'The coin is out of the party inventory.')) partyAdjust = {}
  }

  let coinOpen = $state(false)
  let adjust = $state<Partial<Record<Currency, number>>>({})
  let adjusting = $derived(coins.some(coin => (adjust[coin.id] ?? 0) > 0))

  function getRate(value: number): string {
    if (!priced || value === 1) return ''
    return value > 1 ? `1 ${coins.find(coin => coin.value === value)?.id} = ${value} ${priced}` : `1 ${priced} = ${Math.round(1 / value)} ${coins.find(coin => coin.value === value)?.id}`
  }

  function putAdjusted(sign: 1 | -1) {
    const next = {...$currency}
    for (const coin of coins) next[coin.id] = Math.max(0, (next[coin.id] ?? 0) + sign * Math.max(0, Math.floor(adjust[coin.id] ?? 0)))
    putCurrency(next)
    adjust = {}
  }
</script>

<div class="root">
    {#if $currentCampaignId}
        <PillTabs bind:value={side} even name="inventory-side" options={[{value: 'mine', label: 'My inventory'}, {value: PARTY, label: 'Party inventory'}]} />
    {/if}
    {#if side === PARTY}
    <div class="header">
        <div class="weight">
            <span><b>Campaign:</b> {partyName}</span>
            <span><b>Weight:</b> {partyWeight} lb.</span>
        </div>
        {#if $rules.system && stash}
            <button type="button" class="purse" title="Manage the party's coin" onclick={() => (partyCoinOpen = true)}>
                {#each coins.filter(coin => (stash?.coin[coin.id] ?? 0) > 0) as coin (coin.id)}
                    <span class="purse-coin"><b>{stash?.coin[coin.id]}</b> {coin.id}</span>
                {:else}
                    <span class="purse-coin"><b>0</b> {priced}</span>
                {/each}
            </button>
        {/if}
    </div>
    {#if told}<span class="picker-note" role="status">{told}</span>{/if}
    <div class="search">
        <SearchInput bind:value={searchInput} placeholder="Search the party inventory..." label="Search the party inventory" />
        <Button variant="secondary" size="sm" title="Add an item to the party inventory" onclick={() => openRoom(PARTY)}>Add item</Button>
    </div>
    <div class="scroll">
        {#if !stash}
            <div class="dnd-loading"><span class="dnd-spinner"></span></div>
        {:else}
            <ul>
                <li class="items-header">
                    <span>Active</span>
                    <span>Name</span>
                    <span>Weight</span>
                    <span>Qty</span>
                    <span>Cost</span>
                    <span>Notes</span>
                </li>
                <li class="group">
                    <b>Party equipment</b>
                    <span class="group-count">({partyItems.length})</span>
                    <span class="group-weight"><b>{getWeight(partyItems)}</b> lb</span>
                </li>
                {#each partyItems as item (item.id)}
                    <li class="item">
                        <div class="equippable center">
                            {#if isUsed(item)}
                                <Sigil frame="ring" size="sm" tone="verdigris" title="Take {item.title} and use it" disabled={moving} onclick={() => useParty(item)}>
                                    <Glyph name={getEquipIcon(item.type)} size="sm" />
                                </Sigil>
                            {:else if item.equippable}
                                <input class="equip" type="checkbox" checked={false} disabled={moving} aria-label="Take and equip {item.title}" title="Take and equip" onchange={event => { event.currentTarget.checked = false; void equipParty(item) }} />
                            {:else}
                                <span class="unequippable" aria-hidden="true">–</span>
                            {/if}
                        </div>
                        <div class="name">
                            <h4 title={item.title}>
                                <Button variant="plain" size="sm" rarity={item.rarity} label="Show {item.title}" onclick={() => openParty(item)}>{item.title}</Button>
                            </h4>
                            <span class="kind">
                                <span class="kind-type">{getTypeLine(item)}</span>
                                {#if item.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
                            </span>
                        </div>
                        <div class="weight center"><span>{#if item.weight > 0}<b>{Number((item.weight * item.quantity).toFixed(2))}</b> lb{:else}–{/if}</span></div>
                        <div class="qty center"><b>{item.quantity}</b></div>
                        <div class="cost center"><span>{#if item.value.amount > 0}<b>{item.value.amount}</b> {item.value.currency}{:else}–{/if}</span></div>
                        <div class="notes">
                            <p title={item.description}>{item.description}</p>
                            <Button variant="ghost" size="sm" title="Take {item.title} into your inventory" disabled={moving} onclick={() => take(item, item.quantity)}>Take</Button>
                        </div>
                    </li>
                {:else}
                    <li class="party-empty">{asked ? 'Nothing in the party inventory answers to that.' : 'The party inventory is empty. Add an item, or move one here from your own under Stored in.'}</li>
                {/each}
            </ul>
        {/if}
    </div>
    {:else}
    <div class="header">
        <div class="weight">
            <span><b>Weight carried:</b> {carriedWeight}/{carryCapacity} lb.</span>
            <span class="encumbered">{encumbrance?.title ?? 'Unencumbered'}</span>
            {#if encumbrance}<span>{encumbrance.effect}</span>{/if}
        </div>
        {#if $rules.system}
            <button type="button" class="purse" title="Manage coin" onclick={() => (coinOpen = true)}>
                {#each coins.filter(coin => ($currency[coin.id] ?? 0) > 0) as coin (coin.id)}
                    <span class="purse-coin"><b>{$currency[coin.id]}</b> {coin.id}</span>
                {:else}
                    <span class="purse-coin"><b>0</b> {priced}</span>
                {/each}
            </button>
        {/if}
    </div>
    {#if identifyError}
        <span class="picker-note" role="alert">{identifyError}</span>
    {/if}
    <div class="search">
        <SearchInput bind:value={searchInput} placeholder="Search the inventory..." label="Search the inventory" />
        {#each calls as call (call.id)}
            <Button variant="ghost" size="sm" title="Regain the charges that come back at {call.title.toLowerCase()}" onclick={() => postRecharge([call.id])}>{call.title}</Button>
        {/each}
        <Button variant="secondary" size="sm" title="Add an item to the inventory" onclick={() => openRoom()}>Add item</Button>
    </div>
    {#if filters.length || stores.length}
        <div class="quick" role="group" aria-label="Show only">
            {#each stores as store (store.id)}
                <Chip on={quick === `in:${store.id}`} glyph="chest" onclick={() => putFilter(`in:${store.id}`)}>{store.title}</Chip>
            {/each}
            {#each filters as one (one.id)}
                <Chip on={quick === one.id} onclick={() => putFilter(one.id)}>{one.title}</Chip>
            {/each}
        </div>
    {/if}
    <div class="scroll">
        <ul>
            <li class="items-header">
                <span>Active</span>
                <span>Name</span>
                <span>Weight</span>
                <span>Qty</span>
                <span>Cost</span>
                <span>Notes</span>
            </li>
            {#if equipment.length}
                {@render group('equipment', 'Equipment', equipment, '')}
            {/if}
            {#each shownStores as store (store.id)}
                {@const held = getHeld(store)}
                {@render group(store.id, store.title, held, `(${getContainerLoad($inventory, store)}/${store.properties?.capacity} lb${store.properties?.weightless ? ', weighing nothing' : ''})`, store)}
            {/each}
        </ul>
        {#if attunement}
            <section class="bonds" aria-label="Attunement" bind:this={bonds}>
                <Pool title="Attunement" note="{Math.max(0, attunement.slots - attunement.used)} free" max={attunement.slots} current={attunement.used} view="pips" />
                {#if waiting}
                    <div class="bonds-ask" role="alert">
                        <span>All {attunement.slots} attunement slots are taken. Replace one to attune to <b style:--item-ink={getRarityInk(waiting.rarity)}>{waiting.title}</b>.</span>
                        <Button variant="ghost" size="sm" onclick={() => (waitingId = '')}>Cancel</Button>
                    </div>
                {/if}
                <ul class="bonds-list">
                    {#each attunable as item (item.id)}
                        {@const attuned = Boolean(item.attunement?.attuned)}
                        <li class="bond" class:bond-on={attuned} class:bond-waiting={item.id === waiting?.id}>
                            <span class="bond-name">
                                <b style:--item-ink={getRarityInk(item.rarity)}>{item.title}</b>
                                <span>{getTypeLine(item)}</span>
                            </span>
                            <span class="bond-state">{attuned ? 'Attuned' : item.id === waiting?.id ? 'Needs a slot' : 'Not attuned'}</span>
                            {#if attuned && waiting}
                                <Button variant="primary" size="sm" title="End attunement to {item.title} and attune to {waiting.title}" label="Replace {item.title}" onclick={() => replace(item)}>Replace</Button>
                            {:else if attuned}
                                <Button variant="ghost" size="sm" title="End attunement to {item.title}" label="End attunement to {item.title}" onclick={() => endAttunement(item)}>End attunement</Button>
                            {:else if item.id !== waiting?.id}
                                <Button variant="secondary" size="sm" title="Attune to {item.title}" label="Attune to {item.title}" onclick={() => attune(item)}>Attune</Button>
                            {/if}
                        </li>
                    {:else}
                        <li class="bond bonds-none">Nothing in the inventory requires attunement.</li>
                    {/each}
                </ul>
            </section>
        {/if}
    </div>
    {/if}
</div>

<BaseDialog bind:isOpen={adding} title={addingTo === PARTY ? 'Add an item to the party' : 'Add an item'} width="min(56rem, 94vw)" maxHeight="88vh">
    <div class="picker">
        <SearchInput bind:value={filter.name} placeholder="Search the items you reach..." label="Search the items you reach" autofocus />
        <ItemFilters bind:filter facets={['source']} />
        {#if roomError}
            <span class="picker-note" role="alert">{roomError}</span>
        {:else if !room}
            <div class="dnd-loading"><span class="dnd-spinner"></span></div>
        {:else}
            <span class="picker-count">{found.length} of {reached.length}</span>
            <div class="picker-list">
                {#each found as one (one.id)}
                    <ItemRow item={one} room mark="Add" onclick={() => addFromRoom(one)} />
                {:else}
                    <span class="picker-note">No item you reach answers to that.</span>
                {/each}
            </div>
        {/if}
        <div class="picker-foot">
            <span class="picker-note" role="status">{added}</span>
            <Button variant="ghost" size="sm" title="Write an item of your own" onclick={writeOwn}>Write your own</Button>
            <Button variant="secondary" size="sm" onclick={() => (adding = false)}>Done</Button>
        </div>
    </div>
</BaseDialog>

<Drawer bind:open={partyOpen} title={partyDrawn?.title ?? ''}>
    {#if partyDrawn}
        <div class="sheet-item">
            <span class="sheet-item-line">
                <span>{getTypeLine(partyDrawn)}</span>
                <Chip still rarity={partyDrawn.rarity}>{partyDrawn.rarity}</Chip>
                {#if partyDrawn.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
            </span>
            <dl class="dnd-facts">
                <dt>Held by</dt><dd>The party</dd>
                <dt>Quantity</dt><dd>{partyDrawn.quantity}</dd>
                <dt>Weight</dt><dd>{partyDrawn.weight} lb</dd>
                <dt>Worth</dt><dd>{partyDrawn.value.amount} {partyDrawn.value.currency}</dd>
            </dl>
            {#if partyDrawn.description}<p class="sheet-item-prose">{partyDrawn.description}</p>{/if}
            <span class="sheet-item-acts">
                {#if partyDrawn.quantity > 1}
                    <Field label="How many" id="party-count">
                        <input id="party-count" class="dnd-num" type="number" min="1" max={partyDrawn.quantity} bind:value={partyCount} />
                    </Field>
                {/if}
                {#if isUsed(partyDrawn)}
                    <Button variant="secondary" size="sm" disabled={moving} title="Take {partyDrawn.title} and use it" onclick={() => partyDrawn && useParty(partyDrawn)}>Use</Button>
                {:else if partyDrawn.equippable}
                    <Button variant="secondary" size="sm" disabled={moving} title="Take {partyDrawn.title} and equip it" onclick={() => partyDrawn && equipParty(partyDrawn)}>Equip</Button>
                {/if}
                <Button variant="secondary" size="sm" loading={moving} disabled={moving} title="Take {partyDrawn.title} into your inventory" onclick={() => partyDrawn && take(partyDrawn, partyCount)}>Take</Button>
            </span>
            {#if told}<span class="picker-note" role="status">{told}</span>{/if}
        </div>
    {/if}
</Drawer>

<Drawer bind:open={partyCoinOpen} title="The party's coin">
    {#if $rules.system && stash}
        <div class="coin-sheet">
            <dl class="dnd-facts">
                {#each coins as coin (coin.id)}
                    <dt>{coin.title} ({coin.id}){#if getRate(coin.value)}<span class="coin-rate">{getRate(coin.value)}</span>{/if}</dt>
                    <dd>{stash.coin[coin.id] ?? 0}</dd>
                {/each}
                <dt>Coin held</dt><dd>{getCoinValue(stash.coin, $rules.system)} {priced}</dd>
            </dl>
            <form class="coin-adjust" onsubmit={event => { event.preventDefault(); void moveCoin(true) }}>
                <span class="coin-fields">
                    {#each coins as coin (coin.id)}
                        <Field label={coin.id} id="party-adjust-{coin.id}">
                            <input id="party-adjust-{coin.id}" class="dnd-num" type="number" min="0" title={coin.title} bind:value={partyAdjust[coin.id]} />
                        </Field>
                    {/each}
                </span>
                <span class="coin-acts">
                    <Button type="submit" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from the party into your purse">Take</Button>
                    <Button variant="secondary" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from your purse to the party" onclick={() => moveCoin(false)}>Give</Button>
                    <Button variant="ghost" size="sm" disabled={!partyAdjusting || moving} title="Add this coin to the party, as loot found" onclick={() => putPartyCoin(1)}>Add</Button>
                    <Button variant="danger" size="sm" disabled={!partyAdjusting || moving} title="Take this coin out of the party, as coin spent" onclick={() => putPartyCoin(-1)}>Remove</Button>
                </span>
            </form>
            {#if told}<span class="picker-note" role="status">{told}</span>{/if}
        </div>
    {/if}
</Drawer>

<Drawer bind:open={coinOpen} title="Manage coin">
    {#if $rules.system}
        <div class="coin-sheet">
            <dl class="dnd-facts">
                {#each coins as coin (coin.id)}
                    <dt>{coin.title} ({coin.id}){#if getRate(coin.value)}<span class="coin-rate">{getRate(coin.value)}</span>{/if}</dt>
                    <dd>{$currency[coin.id] ?? 0}</dd>
                {/each}
                <dt>Coin carried</dt><dd>{getCoinValue($currency, $rules.system)} {priced}</dd>
                <dt>Total valuables</dt><dd>{getCoinValue(totalValuables, $rules.system)} {priced}</dd>
            </dl>
            <form class="coin-adjust" onsubmit={event => { event.preventDefault(); putAdjusted(1) }}>
                <span class="coin-fields">
                    {#each coins as coin (coin.id)}
                        <Field label={coin.id} id="adjust-{coin.id}">
                            <input id="adjust-{coin.id}" class="dnd-num" type="number" min="0" title={coin.title} bind:value={adjust[coin.id]} />
                        </Field>
                    {/each}
                </span>
                <span class="coin-acts">
                    <Button type="submit" size="sm" disabled={!adjusting}>Add</Button>
                    <Button variant="danger" size="sm" disabled={!adjusting} onclick={() => putAdjusted(-1)}>Remove</Button>
                    <Button variant="ghost" size="sm" disabled={!adjusting} onclick={() => (adjust = {})}>Clear</Button>
                </span>
            </form>
        </div>
    {/if}
</Drawer>

<Drawer bind:open={drawerOpen} title={drawn?.title ?? ''}>
    {#if drawn}
        {@const lines = drawn.grants && $rules.system ? getGrantLines(drawn.grants, $rules.system) : []}
        {@const props = drawn.properties}
        <div class="sheet-item">
            {#if face}
                <span class="sheet-item-face"><StoredImage src={face} alt={drawn.title} /></span>
            {/if}
            <span class="sheet-item-line">
                <span>{getTypeLine(drawn)}</span>
                <Chip still rarity={drawn.rarity}>{drawn.rarity}</Chip>
                {#if drawn.unidentified}<Chip still glyph="conceal">Unidentified</Chip>{/if}
            </span>
            <dl class="dnd-facts">
                {#if drawn.attunement?.required}<dt>Attunement</dt><dd>{drawn.attunement.attuned ? 'Attuned' : 'Required, not attuned'}</dd>{/if}
                <dt>State</dt><dd>{drawn.equipped ? 'Equipped' : getContainer($inventory, drawn) ? `In ${getContainer($inventory, drawn)?.title}` : 'Carried loose'}</dd>
                <dt>Quantity</dt><dd>{drawn.quantity}</dd>
                {#if props?.damage}<dt>Damage</dt><dd>{getDamageLine(props.damage)}{props.magic ? `, +${props.magic} magic` : ''}</dd>{/if}
                {#if props?.versatile}<dt>Two hands</dt><dd>{getDamageLine(props.versatile)}</dd>{/if}
                {#if props?.range}<dt>Range</dt><dd>{props.range.normal}/{props.range.max} ft</dd>{/if}
                {#if props?.ac}<dt>Armor class</dt><dd>{props.ac.base}{props.ac.bonus ? ` + ${props.ac.bonus}` : ''}</dd>{/if}
                {#if props?.strength}<dt>Strength</dt><dd>{props.strength} or slowed</dd>{/if}
                {#if props?.stealth}<dt>Stealth</dt><dd>Disadvantage while worn</dd>{/if}
                {#if props?.use}<dt>When used</dt><dd>{$rules.system?.items?.uses?.find(one => one.id === props.use?.effect)?.title ?? props.use.effect} {props.use.roll}</dd>{/if}
                {#if getPlaces(drawn).length > 1}
                    <dt>Stored in</dt>
                    <dd><Dropdown label="Put {drawn.title} in a container" value={drawn.inside && getPlaces(drawn).some(one => one.value === drawn?.inside) ? drawn.inside : ''} options={getPlaces(drawn)} glyph="chest" onchange={value => drawn && putPlace(drawn, value)} /></dd>
                {/if}
                {#if (props?.capacity ?? 0) > 0}<dt>Holds</dt><dd>{getContainerLoad($inventory, drawn)}/{props?.capacity} lb{props?.weightless ? ', weighing nothing' : ''}</dd>{/if}
                {#if drawn.grants && drawn.grants.charges.max > 0}<dt>Charges</dt><dd>{getChargesLeft(drawn)} of {drawn.grants.charges.max}</dd>{/if}
                {#each lines as line, index (index)}<dt>{line.label}</dt><dd>{line.value}</dd>{/each}
                <dt>Weight</dt><dd>{drawn.weight} lb</dd>
                <dt>Worth</dt><dd>{drawn.value.amount} {drawn.value.currency}</dd>
            </dl>
            {#if drawn.description}<p class="sheet-item-prose">{drawn.description}</p>{/if}
            <span class="sheet-item-acts">
                {#if isUsed(drawn)}
                    <Button variant="secondary" size="sm" title="Use {drawn.title}" onclick={() => drawn && useItem(drawn)}>Use</Button>
                {:else if drawn.equippable}
                    <Button variant="secondary" size="sm" title="{drawn.equipped ? 'Unequip' : 'Equip'} {drawn.title}" onclick={() => drawn && putEquipped(drawn, !drawn.equipped)}>{drawn.equipped ? 'Unequip' : 'Equip'}</Button>
                {/if}
                {#if attunement && drawn.attunement?.required}
                    {#if drawn.attunement.attuned}
                        <Button variant="ghost" size="sm" title="End attunement to {drawn.title}" onclick={() => drawn && endAttunement(drawn)}>End attunement</Button>
                    {:else}
                        <Button variant="secondary" size="sm" title="Attune to {drawn.title}" onclick={() => drawn && attune(drawn)}>Attune</Button>
                    {/if}
                {/if}
                {#if drawn.origin && !drawn.unidentified}
                    <Button variant="ghost" size="sm" title="Open the page of {drawn.title}" onclick={() => { if (drawn) openPage(drawn); drawerOpen = false }}>Open</Button>
                {/if}
                <Button variant="danger" size="sm" title="Remove {drawn.title}" onclick={() => { if (drawn) deleteItem(drawn.id); drawerOpen = false }}>Remove</Button>
            </span>
        </div>
    {/if}
</Drawer>

{#snippet row(item: InventoryItem, depth: number)}
    {@const gives = getGives(item)}
    <li class="item">
        <div class="equippable center">
            {#if isUsed(item)}
                <Sigil
                    frame="ring"
                    size="sm"
                    tone="verdigris"
                    title="Use {item.title}"
                    onclick={() => useItem(item)}
                >
                    <Glyph name={getEquipIcon(item.type)} size="sm" />
                </Sigil>
            {:else if item.equippable}
                <input class="equip" type="checkbox" checked={item.equipped} aria-label="{item.equipped ? 'Unequip' : 'Equip'} {item.title}" title="{item.equipped ? 'Equipped' : 'Not equipped'}" onchange={() => putEquipped(item, !item.equipped)} />
            {:else}
                <span class="unequippable" aria-label="{item.title} is not equipped">–</span>
            {/if}
        </div>
        <div class="name" style:padding-inline-start="calc(var(--space-4) * {depth})">
            <h4 title={item.title}>
                <Button variant="plain" size="sm" rarity={item.rarity} label="Show {item.title}" onclick={() => openDrawer(item)}>{item.title}</Button>
            </h4>
            <span class="kind">
                <span class="kind-type">{getTypeLine(item)}</span>
                {#if item.unidentified}
                    <Chip still glyph="conceal">Unidentified</Chip>
                    {#if isDm && item.origin}
                        <Button variant="plain" size="sm" title="Identify {item.title} for the table" label="Identify {item.title}" onclick={() => identify(item)}>Identify</Button>
                    {/if}
                {/if}
                {#if attunement && item.attunement?.required}
                    {#if item.attunement.attuned}
                        <Chip still glyph="sparkles">Attuned</Chip>
                    {:else}
                        <Button variant="plain" size="sm" title="Attune to {item.title}" label="Attune to {item.title}" onclick={() => attune(item)}>Attune</Button>
                    {/if}
                {/if}
            </span>
            {#if gives}
                <span class="gives" class:gives-on={$rules.system && isItemApplied(item, $rules.system)} title={gives}>{gives}</span>
            {/if}
            {#if (item.properties?.capacity ?? 0) > 0}
                <span class="gives">Holds {getContainerLoad($inventory, item)}/{item.properties?.capacity} lb{item.properties?.weightless ? ', weighing nothing' : ''}</span>
            {/if}
            {#if item.grants && item.grants.charges.max > 0}
                <Pool title="Charges" max={item.grants.charges.max} current={getChargesLeft(item)} view="pips" onput={current => putCharges(item, (item.grants?.charges.max ?? 0) - current)} />
            {/if}
        </div>
        <div class="weight center">
            <span>{#if item.weight > 0}<b>{Number((item.weight * item.quantity).toFixed(2))}</b> lb{:else}–{/if}</span>
        </div>
        <div class="qty center">
            <span class="stepper">
                <IconBtn title="One fewer {item.title}" onclick={() => putItem({...item, quantity: item.quantity - 1})}>
                    <Glyph name="minus" size="sm" />
                </IconBtn>
                <b>{item.quantity}</b>
                <IconBtn title="One more {item.title}" onclick={() => putItem({...item, quantity: item.quantity + 1})}>
                    <Glyph name="add" size="sm" />
                </IconBtn>
            </span>
        </div>
        <div class="cost center">
            <span>{#if item.value.amount > 0}<b>{item.value.amount}</b> {item.value.currency}{:else}–{/if}</span>
        </div>
        <div class="notes">
            <p title={item.description}>{item.description}</p>
            <IconBtn title="Remove {item.title}" onclick={() => deleteItem(item.id)}>
                <Glyph name="remove" size="sm" />
            </IconBtn>
        </div>
    </li>
{/snippet}

{#snippet group(id: string, title: string, items: InventoryItem[], load: string, store?: InventoryItem)}
    {@const shut = folded.includes(id)}
    <li class="group">
        {#if store}
            <Button variant="plain" size="sm" rarity={store.rarity} label="Show {store.title}" onclick={() => openDrawer(store)}>{title}</Button>
        {:else}
            <b>{title}</b>
        {/if}
        <span class="group-count">({items.length})</span>
        <span class="group-weight"><b>{getWeight(items)}</b> lb {load}</span>
        <Button variant="ghost" size="sm" title="{shut ? 'Show' : 'Hide'} what is in {title}" onclick={() => putFolded(id)}>{shut ? 'Show contents' : 'Hide contents'}</Button>
    </li>
    {#if !shut}
        {#each items as item (item.id)}
            {@render row(item, 0)}
        {/each}
    {/if}
{/snippet}

<style>
    .root {
        position: relative;
        width: 100%;
        height: 100%;
        max-height: 100%;
        display: flex;
        justify-content: start;
        align-items: start;
        flex-direction: column;
        gap: var(--space-2);
        overflow: hidden;
    }

    .header {
        position: relative;
        width: 100%;
        height: auto;
        display: flex;
        justify-content: space-between;
        align-items: center;
        flex-direction: row;
        flex-wrap: wrap;
        gap: var(--space-2);
        padding: var(--space-2) var(--space-4);
        background: var(--texture-noise), linear-gradient(180deg, var(--ground-deep) 0%, var(--ground) 100%);
        border: var(--border-hair) solid color-mix(in srgb, var(--metal-dim) 60%, transparent);
        border-radius: var(--radius-sm);
        box-shadow: var(--bevel-down);
    }

    .weight {
        font-size: var(--text-xs);
        font-family: var(--font-figures);
        font-variant-numeric: lining-nums tabular-nums;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        gap: var(--space-1);
        color: var(--ink-dim);
    }

    .header b {
        font-family: var(--font-display);
        font-weight: 700;
        letter-spacing: var(--tracking-wide);
        color: var(--metal);
    }

    .encumbered {
        font-family: var(--font-display);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--metal-bright);
        text-shadow: 0 1px 0 var(--shadow-ink), 0 0 0.5rem var(--ember-glow);
    }

    .purse {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        justify-content: end;
        gap: var(--space-1) var(--space-3);
        min-width: 0;
        padding: var(--space-1) var(--space-2);
        border: none;
        border-radius: var(--radius-sm);
        background: none;
        font-family: var(--font-figures);
        font-size: var(--text-xs);
        font-variant-numeric: lining-nums tabular-nums;
        text-transform: uppercase;
        color: var(--ink-dim);
        cursor: pointer;
    }

    .purse:hover,
    .purse:focus-visible {
        background-color: color-mix(in srgb, var(--ember) 9%, transparent);
    }

    .purse:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .purse-coin b {
        font-size: var(--text-md);
        color: var(--metal-bright);
    }

    .coin-sheet {
        display: grid;
        gap: var(--space-5);
    }

    .coin-rate {
        display: block;
        font-size: var(--text-xs);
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

    .stepper {
        display: inline-flex;
        align-items: center;
        gap: var(--space-0);
    }

    .search {
        position: relative;
        width: 100%;
        height: auto;
        display: flex;
        justify-content: center;
        align-items: center;
        flex-direction: row;
        gap: var(--space-2);
    }

    ul {
        position: relative;
        width: 100%;
        height: auto;
        padding: var(--space-2) var(--space-3);
        margin: 0;
        list-style: none;
        display: grid;
        align-items: center;
        grid-template-columns: auto 3fr auto auto auto 2fr;
        grid-auto-rows: auto;
        grid-column-gap: 0;
        grid-row-gap: var(--space-1);
    }

    li {
        position: relative;
        width: 100%;
        height: auto;
        display: contents;
    }

    .items-header {
        position: sticky;
        top: 0;
    }

    .items-header span {
        align-self: stretch;
        padding: var(--space-1) var(--space-2);
        border-bottom: var(--border-hair) solid var(--metal-dim);
        font-family: var(--font-display);
        font-size: var(--text-xs);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        white-space: nowrap;
        color: var(--metal);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .item > div {
        align-self: stretch;
        padding-inline: var(--space-1);
        box-shadow: inset 0 -1px 0 color-mix(in srgb, var(--metal-dim) 40%, transparent);
        transition: background-color 0.15s ease;
    }

    .item:hover > div {
        background-color: color-mix(in srgb, var(--ember) 9%, transparent);
    }

    .item:hover h4 {
        text-shadow: var(--glow-text);
    }

    .item b {
        font-size: var(--text-sm);
        font-family: var(--font-figures);
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--ink);
    }

    .scroll {
        position: relative;
        width: 100%;
        flex: 1;
        min-height: 0;
        overflow: hidden;
        overflow-y: auto;
    }

    .center {
        position: relative;
        display: flex;
        justify-content: center;
        align-items: center;
        flex-direction: column;
        width: 100%;
        height: 100%;
        white-space: nowrap;
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .name {
        position: relative;
        min-width: 0;
        overflow: hidden;
        display: flex;
        flex-direction: column;
        justify-content: center;
    }

    .name > * {
        display: block;
        margin: 0;
        padding: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .name h4 {
        font-family: var(--font-display);
        font-size: var(--text-sm);
        font-weight: 700;
        color: var(--item-ink);
        text-shadow: 0 1px 0 var(--shadow-ink);
        transition: color 0.15s ease, text-shadow 0.15s ease;
    }

    .name span {
        font-size: var(--text-xs);
        font-style: italic;
        color: var(--ink-faint);
    }

    .name .kind {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0 var(--space-2);
        overflow: visible;
        font-style: normal;
    }

    .kind-type {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    .notes {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-xs);
        color: var(--ink-dim);
    }

    .notes > p {
        flex: 1;
        min-width: 0;
        margin: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .equippable {
        flex-direction: row;
        gap: var(--space-1);
    }

    .name .gives {
        font-style: normal;
        color: var(--ink-faint);
    }

    .name .gives-on {
        color: var(--ember-core);
    }

    .group {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        grid-column: 1 / -1;
        padding: var(--space-3) var(--space-2) var(--space-1);
        border-bottom: var(--border-hair) solid color-mix(in srgb, var(--metal-dim) 60%, transparent);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .group > b {
        font-family: var(--font-display);
        font-weight: 700;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--metal);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .group-weight {
        flex: 1 1 auto;
    }

    .group-weight b {
        color: var(--ink);
    }

    .party-empty {
        display: block;
        grid-column: 1 / -1;
        padding: var(--space-3) var(--space-2);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .equip {
        inline-size: var(--space-4);
        block-size: var(--space-4);
        margin: 0;
        cursor: pointer;
    }

    .equip:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .unequippable {
        color: var(--ink-faint);
    }

    .bonds {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin-top: var(--space-5);
        padding: var(--space-3);
        scroll-margin: var(--space-3);
    }

    .bonds-ask {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        padding: var(--space-2) var(--space-3);
        border: var(--border-hair) solid var(--state-bad);
        border-radius: var(--radius-sm);
        background: var(--texture-noise), linear-gradient(180deg, color-mix(in srgb, var(--state-bad) 14%, var(--ground-raised)), var(--ground-deep));
        box-shadow: var(--bevel-down);
        font-size: var(--text-sm);
        color: var(--ink);
    }

    .bonds-ask b,
    .bond-name b {
        font-family: var(--font-display);
        font-weight: 700;
        color: var(--item-ink);
        text-shadow: 0 1px 0 var(--shadow-ink);
    }

    .bonds-list {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        padding: 0;
    }

    .bond {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        min-height: var(--space-7);
        padding: var(--space-1) var(--space-2);
        border-radius: var(--radius-sm);
        box-shadow: inset 0 -1px 0 color-mix(in srgb, var(--metal-dim) 40%, transparent);
    }

    .bond-on {
        background: linear-gradient(90deg, color-mix(in srgb, var(--ember) 12%, transparent) 0%, transparent 85%);
    }

    .bond-waiting {
        box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--metal-dim) 70%, transparent), inset 0 0 0.75rem var(--ember-glow);
    }

    .bond-name {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .bond-name > * {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .bond-name b {
        font-size: var(--text-sm);
    }

    .bond-name span {
        font-size: var(--text-xs);
        font-style: italic;
        color: var(--ink-faint);
    }

    .bond-state {
        flex: none;
        font-family: var(--font-display);
        font-size: var(--text-xs);
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .bond-on .bond-state {
        color: var(--ember-core);
        text-shadow: 0 0 0.5rem var(--ember-glow);
    }

    .bonds-none {
        font-size: var(--text-xs);
        font-style: italic;
        color: var(--ink-faint);
    }

    .quick {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
        width: 100%;
    }

    .sheet-item {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    .sheet-item-face {
        display: block;
        aspect-ratio: 1;
        overflow: hidden;
        border-radius: var(--radius-md);
        box-shadow: var(--bevel-down);
    }

    .sheet-item-face :global(img) {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .sheet-item-line {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        font-style: italic;
        color: var(--ink-dim);
    }

    .sheet-item-prose {
        margin: 0;
        color: var(--ink);
    }

    .sheet-item-acts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    @container page (max-width: 760px) {
        ul {
            grid-template-columns: auto minmax(0, 1fr) auto;
        }

        .items-header span:nth-child(3),
        .items-header span:nth-child(n + 5) {
            display: none;
        }

        .item > .cost,
        .item > .weight {
            display: none;
        }

        .item > .notes {
            grid-column: 2 / -1;
            padding-block-end: var(--space-1);
        }

        .notes > p {
            display: none;
        }
    }

    .picker {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-4) var(--space-5) var(--space-5);
    }

    .picker-count {
        font-family: var(--font-figures);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .picker-list {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        max-height: min(32rem, 52vh);
        overflow-y: auto;
        padding: var(--space-1);
    }

    .picker-foot {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: flex-end;
        gap: var(--space-2);
    }

    .picker-foot > .picker-note {
        flex: 1;
        min-width: 0;
    }

    .picker-note {
        font-size: var(--text-xs);
        font-style: italic;
        color: var(--ink-dim);
    }

</style>
