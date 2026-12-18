<script lang="ts">
  import {getContext, tick} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {Character, Currency} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import {getAttunement, getCarriedWeight, getChargesLeft, getCoinValue, getContainer, getContainerLoad, getContainers, getEncumbrance, getInventoryValue, getItemFilter, getItemSlot, getRecharging, getSlotPins, getWornSlots, isConsumable, isItemApplied} from "$lib/rules/sheet";
  import {getCarriedItem, getCarriedItems, getEmptyItemFilter, getGrantLines, getItemRoom, getRarityInk, isItemShown, type Item} from "$lib/resources";
  import {addCurrencies, counted, deleteItem, getStatisticLines, getUseLine, postItem, postItemUse, postRecharge, putAttunement, putCharges, putCurrency, putEquipped, putIdentified, putInside, putItem, putReplacedAttunement} from "$lib/engine";
  import {navigate} from "sly-svelte-location-router";
  import {Party, getPurseChange, getShiftedPurse, type Purse} from "$lib/party.svelte";
  import {getCampaignId} from "$lib/api";
  import {ACCESS_WRITE} from "$lib/api/generated_auth";
  import type {Owner} from "$lib/api/types";
  import {user, userProfile} from "$lib/stores/auth.store";
  import {currentCampaignId, userCampaigns} from "$lib/stores/campaign.store";
  import {postNotice} from "$lib/stores/ui.store";
  import BaseDialog from "$components/BaseDialog.svelte";
  import GalleryDialog from "$components/GalleryDialog.svelte";
  import ItemFilters from "$components/campaign/ItemFilters.svelte";
  import ItemRow from "$components/campaign/ItemRow.svelte";
  import ResourceAccess from "$components/campaign/ResourceAccess.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Drawer from "$components/ui/Drawer.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import {unfold} from "$lib/unfold";
  import ItemCard from "$components/campaign/ItemCard.svelte";
  import CoinDrawer from "$components/character_sheet/CoinDrawer.svelte";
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
  let filteredItems = $derived($inventory.filter(isAsked))
  let filters = $derived(($rules.system?.items?.filters ?? []).filter(one => $inventory.some(item => getItemFilter(item, $rules.system!) === one.id)))
  let quick = $state('')
  let narrowed = $derived(quick && !quick.startsWith('in:') && $rules.system && filters.some(one => one.id === quick) ? filteredItems.filter(item => getItemFilter(item, $rules.system!) === quick) : filteredItems)
  let stores = $derived($inventory.filter(store => $inventory.some(item => getContainer($inventory, item)?.id === store.id)))
  let storeQuick = $derived(quick.startsWith('in:') && stores.some(store => quick === `in:${store.id}`))
  let shownStores = $derived(stores.filter(store => (!storeQuick || quick === `in:${store.id}`) && getHeld(store).length > 0))
  let equipment = $derived(storeQuick ? [] : narrowed.filter(item => !getContainer($inventory, item) && !stores.includes(item)))
  let gear = $derived(equipment.filter(item => item.equipped))
  let loose = $derived(equipment.filter(item => !item.equipped))
  let sorted = $derived([
    ...categories.map(one => ({id: `category/${one.id}`, title: one.title, items: loose.filter(item => item.type === one.id)})),
    {id: 'category/', title: 'Other', items: loose.filter(item => !categories.some(one => one.id === item.type))}
  ].filter(one => one.items.length))
  let folded = $state<string[]>([])

  let slots = $derived($rules.system?.items?.slots ?? [])
  let worn = $derived($rules.system ? getWornSlots($inventory, $rules.system) : [])
  let pins = $derived(getSlotPins(slots))
  let chosen = $state(new URLSearchParams(location.search).get('slot') ?? '')
  let gearList = $state<HTMLElement>()

  function getSlot(item: InventoryItem): string {
    return $rules.system ? getItemSlot(item, $rules.system) : ''
  }

  function getSlotOptions(item: InventoryItem): {value: string, label: string}[] {
    return [...(getSlot(item) ? [] : [{value: '', label: 'No slot'}]), ...slots.map(one => ({value: one.id, label: one.title}))]
  }

  function isChosen(item: InventoryItem): boolean {
    return Boolean(chosen) && item.equipped && getSlot(item) === chosen
  }

  function putChosen(id: string) {
    chosen = id && id !== chosen ? id : ''
    const next = new URLSearchParams(location.search)
    if (chosen) next.set('slot', chosen)
    else next.delete('slot')
    const search = next.toString()
    history.replaceState(history.state, '', `${location.pathname}${search ? `?${search}` : ''}`)
  }

  async function pickPin(id: string) {
    putChosen(id)
    await tick()
    gearList?.querySelector('.item-on .name')?.scrollIntoView({block: 'nearest'})
  }

  function keyPin(event: KeyboardEvent, id: string) {
    if (event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    void pickPin(id)
  }

  function getPin(id: string, at: number) {
    const pin = pins.find(one => one.id === id)
    const start = pin?.start ?? at % 2 === 0
    const box = {x: start ? 8 : 296, y: 30 + (pin && pin.rows > 1 ? pin.row * 420 / (pin.rows - 1) : 0)}
    return {box, lead: {x: start ? box.x + 56 : box.x, y: box.y + 28}, mark: {x: start ? box.x + 8 : box.x + 48, y: box.y + 6}}
  }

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

  function openRoom() {
    pickedId = ''
    adding = true
    added = ''
    if (room) return
    roomError = ''
    getItemRoom()
      .then(items => (room = items))
      .catch(reason => (roomError = reason instanceof Error ? reason.message : String(reason)))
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

  function isAsked(item: InventoryItem): boolean {
    return !asked || [
      ...item.attributes,
      item.description,
      ...(item.enchantments ?? []).flatMap(one => [one.name, one.description]),
      item.rarity,
      item.subtype,
      item.type,
      item.title
    ].some(text => text?.toLowerCase().includes(asked))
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
  let drawn = $derived($inventory.find(item => item.id === drawnId) ?? null)
  let face = $derived(drawn ? getFace(drawn) : '')
  let pictured = $state<InventoryItem | null>(null)
  let galleryOpen = $state(false)
  let galleryAt = $state(0)

  let sharing = $state<Item | null>(null)
  let accessOpen = $state(false)
  let sharingOwner = $derived<Owner>(sharing && getCampaignId(sharing, $userProfile) ? {at: 'campaign', id: sharing.owner_id} : {at: 'user', id: $user?.user_id ?? ''})

  function getOrigin(item: InventoryItem): Item | undefined {
    return item.origin && !item.unidentified ? room?.find(one => one.id === item.origin?.id) : undefined
  }

  function getShared(item: InventoryItem): Item | undefined {
    const origin = getOrigin(item)
    return origin && ((origin.access?.access ?? 0) & ACCESS_WRITE) !== 0 ? origin : undefined
  }

  function openShare(item: InventoryItem) {
    sharing = getShared(item) ?? null
    accessOpen = Boolean(sharing)
  }

  function putShared() {
    getItemRoom()
      .then(items => (room = items))
      .catch(reason => (roomError = reason instanceof Error ? reason.message : String(reason)))
  }

  function getFace(item: InventoryItem): string {
    return getOrigin(item)?.image || categories.find(one => one.id === item.type)?.art || ''
  }

  function getPictures(item: InventoryItem): string[] {
    const held = getOrigin(item)?.images ?? []
    return held.length ? held : [getFace(item)]
  }

  function openPicture(item: InventoryItem) {
    pictured = item
    galleryAt = Math.max(0, getPictures(item).indexOf(getFace(item)))
    galleryOpen = true
  }

  $effect(() => {
    if (room || !$inventory.some(item => item.origin && !item.unidentified)) return
    getItemRoom()
      .then(items => (room = items))
      .catch(reason => (roomError = reason instanceof Error ? reason.message : String(reason)))
  })

  function openDrawer(item: InventoryItem) {
    drawnId = item.id
    drawerOpen = true
    if (!item.origin || item.unidentified || room) return
    getItemRoom()
      .then(items => (room = items))
      .catch(() => undefined)
  }

  function getOrdinal(level: number): string {
    const tail = level % 100 >= 11 && level % 100 <= 13 ? 'th' : ['th', 'st', 'nd', 'rd'][level % 10] ?? 'th'
    return `${level}${tail}`
  }

  function getPlaces(item: InventoryItem): {value: string, label: string}[] {
    return [{value: '', label: 'Carried loose'}, ...getContainers($inventory, item).map(one => ({value: one.id, label: `In ${one.title}`})), ...($currentCampaignId ? [{value: PARTY, label: 'Party inventory'}] : [])]
  }

  const PARTY = 'party'
  let side = $state('mine')
  let party = $state<Party | null>(null)
  let stash = $derived(party?.stash ?? null)
  let told = $derived(party?.told ?? '')
  let moving = $derived(party?.moving ?? false)
  let partyName = $derived($userCampaigns.find(one => one.id === $currentCampaignId)?.name ?? '')
  let partyItems = $derived((stash?.items ?? []).filter(isAsked))
  let partyWeight = $derived(getWeight(stash?.items ?? []))
  let partyOpen = $state(false)
  let partyId = $state('')
  let partyCount = $state(1)
  let partyDrawn = $derived(stash?.items.find(item => item.id === partyId) ?? null)
  let partyCoinOpen = $state(false)
  let partyAdjust = $state<Purse>({})
  let partyAdjusting = $derived(coins.some(coin => (partyAdjust[coin.id] ?? 0) > 0))

  let pickedId = $state('')
  let seenIds = $state<string[]>([])
  let addPlaces = $derived([
    {value: '', label: 'Carried loose'},
    ...$inventory.filter(one => (one.properties?.capacity ?? 0) > 0).map(one => ({value: one.id, label: `In ${one.title}`})),
    ...($currentCampaignId && party ? [{value: PARTY, label: 'Party inventory'}] : [])
  ])

  function pick(one: Item) {
    pickedId = pickedId === one.id ? '' : one.id
    if (pickedId && !seenIds.includes(one.id)) seenIds = [...seenIds, one.id]
    if (pickedId) setTimeout(() => document.getElementById(`pick-${one.id}`)?.scrollIntoView({behavior: 'smooth', block: 'nearest'}), 300)
  }

  let addGroups = $derived([
    {title: 'Add to', items: addPlaces.filter(place => place.value !== PARTY)},
    ...(addPlaces.some(place => place.value === PARTY) ? [{title: 'Party', items: addPlaces.filter(place => place.value === PARTY)}] : [])
  ])

  async function addFromRoom(one: Item, where: string) {
    const id = $currentCampaignId
    if (where === PARTY && id && party) {
      const done = `${one.title} is in the party inventory.`
      const went = await party.add(getCarriedItems(one, room ?? [], id), done)
      added = went ? '' : party.told
      if (went) postNotice(done, 'good')
      return
    }
    const carried = getCarriedItems(one, room ?? [])
    const holder = $inventory.find(place => place.id === where)
    for (const item of carried) postItem(holder && !item.inside ? {...item, inside: holder.id} : item)
    added = ''
    postNotice(holder ? `${one.title} is in ${holder.title}.` : `${one.title} is in your inventory.`, 'good')
  }

  $effect(() => {
    const id = $currentCampaignId
    if (!id) {
      party = null
      side = 'mine'
      return
    }
    const held = new Party(id)
    party = held
    return held.listen()
  })

  function give(item: InventoryItem) {
    drawerOpen = false
    void party?.give(item)
  }

  function putPlace(item: InventoryItem, value: string) {
    if (value === PARTY) give(item)
    else putInside(item, value)
  }

  function openParty(item: InventoryItem) {
    partyId = item.id
    partyCount = 1
    if (party) party.told = ''
    partyOpen = true
  }

  function openPartyCoin() {
    if (party) party.told = ''
    partyCoinOpen = true
  }

  async function take(item: InventoryItem, quantity: number): Promise<boolean> {
    if (!party) return false
    const done = await party.take(item, quantity)
    if (done && !party.stash?.items.some(one => one.id === item.id)) partyOpen = false
    return done
  }

  async function removeParty(item: InventoryItem) {
    if (await party?.remove(item)) partyOpen = false
  }

  async function useParty(item: InventoryItem) {
    if (!(await take(item, 1))) return
    const held = $inventory.find(one => one.id === item.id)
    if (held) useItem(held)
    if (party) party.told = `Used ${item.title} from the party inventory.`
  }

  async function equipParty(item: InventoryItem) {
    if (!(await take(item, 1))) return
    const held = $inventory.find(one => one.id === item.id)
    if (held) putEquipped(held, true, getSlot(held))
    if (party) party.told = `${item.title} came out of the party inventory and is equipped.`
  }

  let coinIds = $derived(coins.map(coin => coin.id))

  async function moveCoin(takeCoin: boolean) {
    if (await party?.moveCoin(takeCoin, getPurseChange(partyAdjust, coinIds))) partyAdjust = {}
  }

  async function putPartyCoin(sign: 1 | -1) {
    if (await party?.shiftCoin(partyAdjust, sign, coinIds)) partyAdjust = {}
  }

  let coinOpen = $state(false)
  let adjust = $state<Purse>({})
  let adjusting = $derived(coins.some(coin => (adjust[coin.id] ?? 0) > 0))

  function putAdjusted(sign: 1 | -1) {
    putCurrency({...$currency, ...getShiftedPurse($currency, adjust, sign, coinIds)})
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
            {@render purse(stash.coin, "Manage the party's coin", openPartyCoin)}
        {/if}
    </div>
    {#if told}<span class="picker-note" role="status">{told}</span>{/if}
    <div class="search">
        <SearchInput bind:value={searchInput} placeholder="Search the party inventory..." label="Search the party inventory" />
        <Button variant="secondary" size="sm" title="Add an item to the party inventory" onclick={() => openRoom()}>Add item</Button>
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
                                <Sigil size="sm" tone="verdigris" title="Take {item.title} and use it" disabled={moving} onclick={() => useParty(item)}>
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
                        <div class="weight center"><span>{#if item.weight > 0}<b>{getWeight([item])}</b> lb{:else}–{/if}</span></div>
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
            {@render purse($currency, 'Manage coin', () => (coinOpen = true))}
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
    <div class="scroll" class:gear={worn.length > 0} bind:this={gearList}>
        {#if worn.length}
            {@render figure()}
        {/if}
        <ul>
            <li class="items-header">
                <span>Active</span>
                <span>Name</span>
                <span>Weight</span>
                <span>Qty</span>
                <span>Cost</span>
                <span>Notes</span>
            </li>
            {#if gear.length}
                {@render group('equipment', 'Equipment', gear, '')}
            {/if}
            {#each sorted as one (one.id)}
                {@render group(one.id, one.title, one.items, '')}
            {/each}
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

<BaseDialog bind:isOpen={adding} title="Add an item" width="min(56rem, 94vw)" maxHeight="88vh">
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
                    {@const open = one.id === pickedId}
                    <div class="picker-item" id="pick-{one.id}">
                        <ItemRow item={one} room on={open} onclick={() => pick(one)}>
                            {#snippet acts()}
                                {#if addPlaces.length === 1}
                                    <Button variant="secondary" size="sm" title="Add {one.title} to your inventory" onclick={() => addFromRoom(one, addPlaces[0].value)}>Add</Button>
                                {:else}
                                    <Menu label="Add" title="Choose where {one.title} goes" groups={addGroups} onpick={value => addFromRoom(one, value)} />
                                {/if}
                            {/snippet}
                        </ItemRow>
                        <div class="picker-fold" use:unfold={open}>
                            {#if seenIds.includes(one.id)}
                                {@const carried = getCarriedItem(one)}
                                <div class="picker-open">
                                    <ItemCard item={carried} system={$rules.system} type={carried.subtype ?? carried.type} />
                                </div>
                            {/if}
                        </div>
                    </div>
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
        <ItemCard item={partyDrawn} system={$rules.system} type={getTypeLine(partyDrawn)}>
            {#snippet facts()}
                <dt>Held by</dt><dd>The party</dd>
                <dt>Quantity</dt><dd>{partyDrawn?.quantity}</dd>
            {/snippet}
            {#snippet acts()}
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
                <Button variant="danger" size="sm" disabled={moving} title="Remove {partyDrawn.title} from the party inventory, as loot lost or spent" onclick={() => partyDrawn && removeParty(partyDrawn)}>Remove</Button>
            {/snippet}
        </ItemCard>
        {#if told}<span class="picker-note" role="status">{told}</span>{/if}
    {/if}
</Drawer>

{#if $rules.system && stash}
    <CoinDrawer bind:open={partyCoinOpen} bind:change={partyAdjust} title="The party's coin" id="party-adjust" coins={coins} held={stash.coin} worth={[{label: 'Coin held', value: `${getCoinValue(stash.coin, $rules.system)} ${priced}`}]} onsubmit={() => moveCoin(true)} status={told}>
        {#snippet acts()}
            <Button type="submit" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from the party into your purse">Take</Button>
            <Button variant="secondary" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from your purse to the party" onclick={() => moveCoin(false)}>Give</Button>
            <Button variant="ghost" size="sm" disabled={!partyAdjusting || moving} title="Add this coin to the party, as loot found" onclick={() => putPartyCoin(1)}>Add</Button>
            <Button variant="danger" size="sm" disabled={!partyAdjusting || moving} title="Take this coin out of the party, as coin spent" onclick={() => putPartyCoin(-1)}>Remove</Button>
        {/snippet}
    </CoinDrawer>
{/if}

{#if $rules.system}
    <CoinDrawer bind:open={coinOpen} bind:change={adjust} title="Manage coin" id="adjust" coins={coins} held={$currency} worth={[{label: 'Coin carried', value: `${getCoinValue($currency, $rules.system)} ${priced}`}, {label: 'Total valuables', value: `${getCoinValue(totalValuables, $rules.system)} ${priced}`}]} onsubmit={() => putAdjusted(1)}>
        {#snippet acts()}
            <Button type="submit" size="sm" disabled={!adjusting}>Add</Button>
            <Button variant="danger" size="sm" disabled={!adjusting} onclick={() => putAdjusted(-1)}>Remove</Button>
            <Button variant="ghost" size="sm" disabled={!adjusting} onclick={() => (adjust = {})}>Clear</Button>
        {/snippet}
    </CoinDrawer>
{/if}

<Drawer bind:open={drawerOpen} title={drawn?.title ?? ''}>
    {#if drawn}
        <ItemCard item={drawn} system={$rules.system} type={getTypeLine(drawn)} {face}>
            {#snippet charges()}
                {#if drawn?.grants}
                    {@const max = drawn.grants.charges.max}
                    <span class="stepper">
                        <b class="sheet-item-label">Charges</b>
                        <IconBtn title="Spend a charge of {drawn.title}" disabled={getChargesLeft(drawn) === 0} onclick={() => drawn && putCharges(drawn, (drawn.spent ?? 0) + 1)}>
                            <Glyph name="minus" size="sm" />
                        </IconBtn>
                        <b>{getChargesLeft(drawn)}</b> <span class="sheet-item-quiet">of {max}</span>
                        <IconBtn title="Regain a charge of {drawn.title}" disabled={getChargesLeft(drawn) === max} onclick={() => drawn && putCharges(drawn, (drawn.spent ?? 0) - 1)}>
                            <Glyph name="add" size="sm" />
                        </IconBtn>
                    </span>
                {/if}
            {/snippet}
            {#snippet facts()}
                {#if drawn}
                    <dt>State</dt><dd>{drawn.equipped ? 'Equipped' : getContainer($inventory, drawn) ? `In ${getContainer($inventory, drawn)?.title}` : 'Carried loose'}</dd>
                    <dt>Quantity</dt><dd>{drawn.quantity}</dd>
                    {#if getPlaces(drawn).length > 1}
                        <dt>Stored in</dt>
                        <dd><Dropdown label="Put {drawn.title} in a container" value={drawn.inside && getPlaces(drawn).some(one => one.value === drawn?.inside) ? drawn.inside : ''} options={getPlaces(drawn)} glyph="chest" onchange={value => drawn && putPlace(drawn, value)} /></dd>
                    {/if}
                    {#if drawn.equippable && slots.length}
                        <dt>Slot</dt>
                        <dd><Dropdown label="Wear {drawn.title} in a body slot" value={getSlot(drawn)} options={getSlotOptions(drawn)} glyph="armor" onchange={value => drawn && putItem({...drawn, slot: value || undefined})} /></dd>
                    {/if}
                    {#if (drawn.properties?.capacity ?? 0) > 0}<dt>Holds</dt><dd>{getContainerLoad($inventory, drawn)}/{drawn.properties?.capacity} lb{drawn.properties?.weightless ? ', weighing nothing' : ''}</dd>{/if}
                    {#each getStatisticLines(drawn) as stat (stat.label)}<dt>{stat.label}</dt><dd>{stat.value}</dd>{/each}
                {/if}
            {/snippet}
            {#snippet acts()}
                {#if isUsed(drawn)}
                    <Button variant="secondary" size="sm" title="Use {drawn.title}" onclick={() => drawn && useItem(drawn)}>Use</Button>
                {:else if drawn.equippable}
                    <Button variant="secondary" size="sm" title="{drawn.equipped ? 'Unequip' : 'Equip'} {drawn.title}" onclick={() => drawn && putEquipped(drawn, !drawn.equipped, getSlot(drawn))}>{drawn.equipped ? 'Unequip' : 'Equip'}</Button>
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
                {#if getShared(drawn)}
                    <Button variant="ghost" size="sm" title="Share {drawn.title}" onclick={() => drawn && openShare(drawn)}>Share</Button>
                {/if}
                <Button variant="danger" size="sm" title="Remove {drawn.title}" onclick={() => { if (drawn) deleteItem(drawn.id); drawerOpen = false }}>Remove</Button>
            {/snippet}
        </ItemCard>
    {/if}
</Drawer>

{#if pictured}
    <GalleryDialog bind:isOpen={galleryOpen} bind:at={galleryAt} images={getPictures(pictured)} main={getFace(pictured)} alt={pictured.title} />
{/if}

{#if accessOpen && sharing}
    <ResourceAccess bind:isOpen={accessOpen} owner={sharingOwner} campaign={$userCampaigns.find(one => one.id === $currentCampaignId) ?? null} kind="items" bind:one={sharing} onChange={putShared} />
{/if}

{#snippet figure()}
    <svg class="figure" viewBox="0 0 360 560" role="group" aria-label="Equipment slots around a figure">
        <g class="figure-body">
            <ellipse cx="180" cy="66" rx="23" ry="28" />
            <rect x="168" y="86" width="24" height="26" rx="6" />
            <path d="M168 104 C158 106 142 112 130 124 C116 128 110 142 108 164 L101 290 Q100 304 113 304 Q125 304 126 290 L130 196 C132 240 146 262 148 292 L146 336 L156 530 L176 530 L180 366 L184 530 L204 530 L214 336 L212 292 C214 262 228 240 230 196 L234 290 Q235 304 247 304 Q260 304 259 290 L252 164 C250 142 244 128 230 124 C218 112 202 106 192 104 Z" />
        </g>
        {#each worn as one, at (one.slot.id)}
            {@const pin = getPin(one.slot.id, at)}
            {@const on = chosen === one.slot.id}
            {@const names = one.items.map(item => item.title).join(', ')}
            <g
                class="figure-slot"
                class:figure-slot-held={one.items.length > 0}
                class:figure-slot-on={on}
                role="button"
                tabindex="0"
                aria-pressed={on}
                aria-label="{one.slot.title}: {names || 'empty'}"
                data-slot={one.slot.id}
                onclick={() => pickPin(one.slot.id)}
                onkeydown={event => keyPin(event, one.slot.id)}
            >
                <title>{one.slot.title}: {names || 'empty'}</title>
                <path class="figure-lead" d="M{pin.lead.x} {pin.lead.y} L{one.slot.x * 360} {one.slot.y * 560}" stroke-width="1.5" />
                <circle class="figure-dot" cx={one.slot.x * 360} cy={one.slot.y * 560} r="4" />
                <rect class="figure-box" x={pin.box.x} y={pin.box.y} width="56" height="56" rx="14" />
                <foreignObject class="figure-glyph" x={pin.box.x + 15} y={pin.box.y + 15} width="26" height="26"><Glyph name={(one.slot.glyph ?? 'armor') as GlyphName} size="lg" /></foreignObject>
                <g class="figure-pin" transform="translate({pin.mark.x} {pin.mark.y})">
                    <circle r="10" />
                    <text font-size="12" text-anchor="middle" dominant-baseline="central">{at + 1}</text>
                </g>
            </g>
        {/each}
    </svg>
{/snippet}

{#snippet purse(held: Partial<Record<Currency, number>>, title: string, onclick: () => void)}
    <button type="button" class="purse" {title} {onclick}>
        {#each coins.filter(coin => (held[coin.id] ?? 0) > 0) as coin (coin.id)}
            <span class="purse-coin"><b>{held[coin.id]}</b> {coin.id}</span>
        {:else}
            <span class="purse-coin"><b>0</b> {priced}</span>
        {/each}
    </button>
{/snippet}

{#snippet row(item: InventoryItem, depth: number)}
    {@const gives = getGives(item)}
    {@const thumb = getFace(item)}
    {@const wornIn = item.equipped ? getSlot(item) : ''}
    <li class="item" class:item-on={isChosen(item)} aria-current={isChosen(item) || undefined} use:counted={{part: 'inventory', id: item.id}}>
        <div class="equippable center">
            {#if isUsed(item)}
                <Sigil
                    size="sm"
                    tone="verdigris"
                    title="Use {item.title}"
                    onclick={() => useItem(item)}
                >
                    <Glyph name={getEquipIcon(item.type)} size="sm" />
                </Sigil>
            {:else if item.equippable}
                <input class="equip" type="checkbox" checked={item.equipped} aria-label="{item.equipped ? 'Unequip' : 'Equip'} {item.title}" title="{item.equipped ? 'Equipped' : 'Not equipped'}" onchange={() => putEquipped(item, !item.equipped, getSlot(item))} />
            {:else}
                <span class="unequippable" aria-label="{item.title} is not equipped">–</span>
            {/if}
        </div>
        <div class="name" class:name-pictured={Boolean(thumb)} style:padding-inline-start="calc(var(--space-4) * {depth})">
            {#if thumb}
                <button type="button" class="thumb" title="Show the picture of {item.title}" onclick={() => openPicture(item)}>
                    <StoredImage src={thumb} alt={item.title} />
                </button>
            {/if}
            <h4 title={item.title}>
                <Button variant="plain" size="sm" rarity={item.rarity} label="Show {item.title}" onclick={() => openDrawer(item)}>{item.title}</Button>
            </h4>
            <span class="kind">
                <span class="kind-type">{getTypeLine(item)}</span>
                {#if wornIn}
                    <Chip on={chosen === wornIn} glyph={(slots.find(one => one.id === wornIn)?.glyph ?? 'armor') as GlyphName} onclick={() => putChosen(wornIn)}>{slots.find(one => one.id === wornIn)?.title}</Chip>
                {/if}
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
            {#if item.last_used_at}
                <span class="stamp">{getUseLine(item)}</span>
            {/if}
            {#if item.grants && item.grants.charges.max > 0}
                <Pool title="Charges" max={item.grants.charges.max} current={getChargesLeft(item)} view="pips" onput={current => putCharges(item, (item.grants?.charges.max ?? 0) - current)} />
            {/if}
        </div>
        <div class="weight center">
            <span>{#if item.weight > 0}<b>{getWeight([item])}</b> lb{:else}–{/if}</span>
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
        gap: var(--space-3);
        padding: var(--space-4) var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .weight {
        font-size: var(--text-sm);
        font-variant-numeric: lining-nums tabular-nums;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        gap: var(--space-1);
        color: var(--ink-dim);
    }

    .header b {
        font-weight: 600;
        color: var(--ink-faint);
    }

    .encumbered {
        display: inline-flex;
        padding: var(--space-0) var(--space-3);
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
        font-size: var(--text-xs);
        font-weight: 600;
        color: var(--ink);
    }

    .purse {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        justify-content: end;
        gap: var(--space-1) var(--space-4);
        min-width: 0;
        min-height: 2.25rem;
        padding: var(--space-1) var(--space-4);
        border: none;
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
    }

    .purse:hover {
        background-color: color-mix(in srgb, var(--ink) 10%, transparent);
    }

    .purse:active {
        transform: scale(0.98);
    }

    .purse:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .purse-coin b {
        margin-inline-end: var(--space-0);
        font-family: var(--font-figures);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        letter-spacing: 0;
        color: var(--ink);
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
        padding: 0;
        margin: 0;
        list-style: none;
        display: grid;
        align-items: center;
        grid-template-columns: auto 3fr auto auto auto 2fr;
        grid-auto-rows: auto;
        grid-column-gap: 0;
        grid-row-gap: 0;
    }

    li {
        position: relative;
        width: 100%;
        height: auto;
        display: contents;
    }

    .items-header span {
        align-self: stretch;
        padding: var(--space-2);
        border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .item > div {
        align-self: stretch;
        padding: var(--space-2) var(--space-2);
        border-bottom: var(--border-hair) solid color-mix(in srgb, var(--ink) 8%, transparent);
        transition: background-color var(--speed) var(--ease);
    }

    .item:hover > div {
        background-color: color-mix(in srgb, var(--ink) 4%, transparent);
    }

    .item b {
        font-size: var(--text-sm);
        font-family: var(--font-figures);
        font-weight: 600;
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

    .name-pictured {
        display: grid;
        grid-template-columns: auto minmax(0, 1fr);
        align-content: center;
        column-gap: var(--space-3);
        padding-block: var(--space-1);
    }

    .name-pictured > :not(.thumb) {
        grid-column: 2;
    }

    .name > .thumb {
        grid-column: 1;
        grid-row: 1 / span 6;
        align-self: center;
        inline-size: var(--space-7);
        aspect-ratio: 1;
        border: none;
        border-radius: var(--radius-md);
        background: var(--ground-veil);
        cursor: zoom-in;
        transition: background-color var(--speed) var(--ease);
    }

    .name > .thumb:hover {
        background: color-mix(in srgb, var(--ink) 10%, transparent);
    }

    .name > .thumb:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .thumb :global(img) {
        display: block;
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }

    .name h4 {
        font-family: var(--font-body);
        font-size: var(--text-sm);
        font-weight: 600;
        color: var(--item-ink);
    }

    .name span {
        font-size: var(--text-xs);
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

    .name .stamp {
        font-style: normal;
        color: var(--ink-faint);
    }

    .name .gives-on {
        color: var(--ember-core);
    }

    .group {
        display: flex;
        align-items: baseline;
        flex-wrap: wrap;
        gap: var(--space-1) var(--space-2);
        grid-column: 1 / -1;
        padding: var(--space-5) var(--space-2) var(--space-2);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .group > b {
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-lg);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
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
        accent-color: var(--metal);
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
        margin-top: var(--space-6);
        padding: var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        scroll-margin: var(--space-3);
    }

    .bonds-ask {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-md);
        background: color-mix(in srgb, var(--state-bad) 14%, transparent);
        font-size: var(--text-sm);
        color: var(--ink);
    }

    .bonds-ask b,
    .bond-name b {
        font-weight: 600;
        color: var(--item-ink);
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
        padding: var(--space-2);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .bond:last-child {
        background: none;
    }

    .bond-on {
        border-radius: var(--radius-md);
        background-color: var(--metal-wash);
    }

    .bond-waiting {
        border-radius: var(--radius-md);
        background: color-mix(in srgb, var(--ink) 6%, transparent);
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
        color: var(--ink-faint);
    }

    .bond-state {
        flex: none;
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .bond-on .bond-state {
        color: var(--metal-bright);
    }

    .bonds-none {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .quick {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
        width: 100%;
    }

    .sheet-item-label {
        font-weight: 600;
        color: var(--ink-faint);
    }

    .sheet-item-quiet {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-dim);
    }

    @container page (max-width: 760px) {
        ul {
            grid-template-columns: auto minmax(0, 1fr) auto auto;
        }

        .items-header span:nth-child(3),
        .items-header span:nth-child(n + 5) {
            display: none;
        }

        .items-header span:nth-child(4) {
            grid-column: span 2;
        }

        .item > .cost,
        .item > .weight {
            display: none;
        }

        .name > h4 {
            white-space: normal;
        }

        .name > .thumb {
            inline-size: var(--space-6);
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

    .picker-open {
        padding: var(--space-3) var(--space-4) var(--space-4);
        border-radius: var(--radius-md);
        background: var(--ground-veil);
    }

    .picker-item {
        display: grid;
        gap: var(--space-2);
    }

    .picker-fold {
        --unfold-time: 0.28s;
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
        color: var(--ink-dim);
    }


    .gear {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
        align-items: start;
        column-gap: var(--space-6);
    }

    .gear > .bonds {
        grid-column: 1 / -1;
    }

    .figure {
        display: block;
        inline-size: 100%;
        block-size: auto;
        max-block-size: 78vh;
        justify-self: center;
        max-inline-size: min(100%, 26rem);
    }

    .figure-body {
        fill: var(--ground-lift);
    }

    .figure-slot {
        cursor: pointer;
        outline: none;
    }

    .figure-lead {
        fill: none;
        stroke: var(--stone-light);
        opacity: 0.6;
        transition: stroke var(--speed) var(--ease), opacity var(--speed) var(--ease);
    }

    .figure-dot {
        fill: var(--stone-light);
    }

    .figure-box {
        fill: var(--ground-raised);
        stroke: none;
        transition: fill var(--speed) var(--ease);
    }

    .figure-glyph {
        color: var(--ink-faint);
        pointer-events: none;
    }

    .figure-pin circle {
        fill: var(--ground-lift);
        stroke: none;
    }

    .figure-pin text {
        fill: var(--ink-dim);
        font-family: var(--font-body);
        font-weight: 600;
        pointer-events: none;
    }

    .figure-slot-held .figure-box {
        fill: var(--ground-lift);
    }

    .figure-slot-held .figure-lead {
        stroke: var(--metal-dim);
        opacity: 1;
    }

    .figure-slot-held .figure-dot {
        fill: var(--metal);
    }

    .figure-slot-held .figure-glyph {
        color: var(--ink);
    }

    .figure-slot:hover .figure-box {
        fill: color-mix(in srgb, var(--ink) 12%, var(--ground-raised));
    }

    .figure-slot-on .figure-box,
    .figure-slot-on:hover .figure-box {
        fill: color-mix(in srgb, var(--metal) 22%, var(--ground-raised));
    }

    .figure-slot-on .figure-glyph,
    .figure-slot-on .figure-pin text {
        color: var(--metal-bright);
        fill: var(--metal-bright);
    }

    .figure-slot-on .figure-lead {
        stroke: var(--metal);
        opacity: 1;
    }

    .figure-slot:focus-visible .figure-box {
        stroke: var(--metal);
        stroke-width: 3;
    }

    .item-on > div {
        background-color: var(--metal-wash);
    }

    @container page (max-width: 760px) {
        .gear {
            grid-template-columns: minmax(0, 1fr);
            justify-items: center;
        }

        .gear > ul,
        .gear > .bonds {
            justify-self: stretch;
        }

        .figure {
            max-inline-size: min(100%, 24rem);
        }
    }
</style>
