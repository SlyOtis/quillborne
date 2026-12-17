<script lang="ts">
  import { clock, getWhenTitle } from "$lib/dates";
  import {getContext, tick} from "svelte";
  import type {Readable} from "svelte/store";
  import type {CharacterContext} from "$lib/types";
  import type {Character, Currency} from "$lib/character.types";
  import type {RulesState} from "$lib/rules/store";
  import type {ItemSpell} from "$lib/rules/item.types";
  import type {MarMediaAsset} from "@nimling/marblocks/core";
  import {getAssets, getCampaignCharactersStream, postFile} from "$lib/api";
  import type {Character as SheetRow} from "$lib/api/types";
  import {getArmorClassBreakdown, getAttunement, getInventoryValue, getChargesLeft, getCoinValue, getContainer, getContainerLoad, getContainers, getItemFilter, getItemSlot, getRecharging, getSlotPins, getWornSlots, isConsumable, isItemApplied} from "$lib/rules/sheet";
  import {getCarriedItem, getCarriedItems, getEmptyItemFilter, getGrantLines, getItemRoom, getRarityInk, isItemShown, type Item, type ItemFilter} from "$lib/resources";
  import {addCurrencies, counted, deleteItem, getHighestSlot, getScrollDc, getStatisticLines, getUseLine, postItem, postItemUse, postRecharge, postScrollRead, postTrinketRoll, putTrinkets, putAttunement, putCharges, putEquipped, putIdentified, putInside, putCurrency, putItem, putReplacedAttunement} from "$lib/engine";
  import {navigate} from "sly-svelte-location-router";
  import {putHash, putQuery, query} from "$lib/navigation";
  import {getTagMarks} from "$lib/tags";
  import {currentCharacterId} from "$lib/stores/character.store";
  import {Party, getPurseChange, getShiftedPurse, type Purse as PurseChange} from "$lib/party.svelte";
  import {user} from "$lib/stores/auth.store";
  import {currentCampaignId, userCampaigns} from "$lib/stores/campaign.store";
  import {postNotice} from "$lib/stores/ui.store";
  import BaseDialog from "$components/BaseDialog.svelte";
  import GalleryDialog from "$components/GalleryDialog.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";
  import ItemFilters from "$components/campaign/ItemFilters.svelte";
  import ItemRow from "$components/campaign/ItemRow.svelte";
  import Button from "$components/ui/Button.svelte";
  import Chip from "$components/ui/Chip.svelte";
  import Drawer from "$components/ui/Drawer.svelte";
  import Menu from "$components/ui/Menu.svelte";
  import ItemCard from "$components/campaign/ItemCard.svelte";
  import Purse from "$components/character_sheet/Purse.svelte";
  import Dropdown from "$components/ui/Dropdown.svelte";
  import Field from "$components/ui/Field.svelte";
  import Glyph, {type GlyphName} from "$components/ui/Glyph.svelte";
  import FrameBtn from "$components/ui/FrameBtn.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import ToggleGroup from "$components/ui/ToggleGroup.svelte";
  import Switch from "$components/ui/Switch.svelte";
  import Pool from "$components/ui/Pool.svelte";
  import Section from "$components/ui/Section.svelte";
  import Table, {type TableColumn, type TableRow} from "$components/ui/Table.svelte";
  import SearchInput from "$components/ui/SearchInput.svelte";
  import Sigil from "$components/ui/Sigil.svelte";
  import StoredImage from "$components/ui/StoredImage.svelte";

  type InventoryItem = Character['inventory'][number]

  const {inventory, info, currency} = getContext<CharacterContext>('character')
  const rules = getContext<Readable<RulesState>>('rules')

  let coins = $derived(($rules.system?.coins ?? []).map(coin => ({...coin, id: coin.id as Currency})))
  let priced = $derived(coins.find(coin => coin.value === 1)?.id ?? '')
  let weaponProperties = $derived(($rules.system?.items?.weaponProperties ?? []).map(property => property.id))
  let categories = $derived($rules.system?.items?.categories ?? [])
  let isDm = $derived(Boolean($currentCampaignId && $user && $userCampaigns.find(one => one.id === $currentCampaignId)?.dm_id === $user.user_id))
  let identifyError = $state('')
  let calls = $derived(($rules.system?.recharges ?? []).filter(one => !one.rests?.length && getRecharging($inventory, [one.id]).length > 0))

  let searchInput = $derived($query.get('itemSearch') ?? '')

  let asked = $derived(searchInput.trim().toLowerCase())
  let filteredItems = $derived($inventory.filter(isAsked))
  let filters = $derived(($rules.system?.items?.filters ?? []).filter(one => $inventory.some(item => getItemFilter(item, $rules.system!) === one.id)))
  let quick = $derived($query.get('itemFilter') ?? '')
  let storeId = $derived($query.get('itemStore') ?? '')
  let rarities = $derived(($query.get('itemRarity') ?? '').split(',').filter(Boolean))
  let bond = $derived(($query.get('itemBond') ?? '') as ItemFilter['bond'])
  let carriedFilter = $derived<ItemFilter>({...getEmptyItemFilter(), type: quick, rarities: rarities as ItemFilter['rarities'], bond})
  let view = $derived((['grid', 'table'] as const).find(one => one === $query.get('itemView')) ?? '')
  let narrowed = $derived(filteredItems.filter(isPicked))
  let stores = $derived($inventory.filter(store => $inventory.some(item => getContainer($inventory, item)?.id === store.id)))
  function isPicked(item: InventoryItem): boolean {
    return (!quick || !$rules.system || getItemFilter(item, $rules.system) === quick) && (rarities.length === 0 || rarities.includes(item.rarity)) && (!bond || Boolean(item.attunement?.required) === (bond === 'required'))
  }

  let storeQuick = $derived(Boolean(storeId) && stores.some(store => store.id === storeId))
  let shownStores = $derived(stores.filter(store => (!storeQuick || store.id === storeId) && getHeld(store).length > 0))
  let equipment = $derived(storeQuick ? [] : narrowed.filter(item => !getContainer($inventory, item) && !stores.includes(item)))
  let gear = $derived(equipment.filter(item => item.equipped))
  let loose = $derived(equipment.filter(item => !item.equipped))
  let sorted = $derived([
    ...categories.map(one => ({id: `category/${one.id}`, title: one.title, items: loose.filter(item => item.type === one.id)})),
    {id: 'category/', title: 'Other', items: loose.filter(item => !categories.some(one => one.id === item.type))}
  ].filter(one => one.items.length))
  let listed = $derived(storeQuick ? shownStores.flatMap(getHeld) : narrowed)
  let folded = $state<string[]>([])
  let opened = $state<string[]>([])
  let armor = $derived($rules.resolved ? getArmorClassBreakdown($inventory, $rules.resolved) : null)

  let slots = $derived($rules.system?.items?.slots ?? [])
  let worn = $derived($rules.system ? getWornSlots($inventory, $rules.system) : [])
  let pins = $derived(getSlotPins(slots))
  let chosen = $derived($query.get('slot') ?? '')
  let picked = $derived(worn.find(one => one.slot.id === chosen) ?? worn.find(one => one.items.length > 0) ?? worn[0])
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
    putQuery({slot: id && id !== chosen ? id : null})
  }

  async function pickPin(id: string) {
    putChosen(id)
    await tick()
    gearList?.querySelector('.card-on')?.scrollIntoView({block: 'nearest'})
  }

  function keyPin(event: KeyboardEvent, id: string) {
    if (event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    void pickPin(id)
  }

  function getPin(id: string, at: number) {
    const pin = pins.find(one => one.id === id)
    const start = pin?.start ?? at % 2 === 0
    const box = {x: start ? 4 : 312, y: 60 + (pin && pin.rows > 1 ? pin.row * 430 / (pin.rows - 1) : 0)}
    return {box, lead: {x: start ? box.x + 44 : box.x, y: box.y + 22}, mark: {x: box.x + 2, y: box.y + 2}}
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
  let origins = $derived(new Map((room ?? []).map(one => [one.id, one.tags])))

  $effect(() => {
    if (room || !$inventory.some(item => item.origin)) return
    getItemRoom()
      .then(items => (room = items))
      .catch(() => undefined)
  })

  function getItemTags(item: InventoryItem): string[] {
    return [...(item.attributes ?? []), ...(item.origin ? origins.get(item.origin.id) ?? [] : [])]
  }

  const COLUMNS: TableColumn[] = [
    {key: 'name', label: 'Name', width: 'minmax(10em, 2fr)', sortable: true},
    {key: 'type', label: 'Type', width: 'minmax(6em, 1fr)', sortable: true},
    {key: 'quantity', label: 'Qty', width: 'max-content', sortable: true},
    {key: 'weight', label: 'Weight', width: 'max-content', sortable: true},
    {key: 'value', label: 'Value', width: 'max-content', sortable: true},
    {key: 'tags', label: 'Tags', width: 'minmax(6em, 1fr)'}
  ]

  function getRows(items: InventoryItem[]): TableRow[] {
    return items.map(item => ({id: item.id, name: item.title, type: getTypeLine(item), quantity: item.quantity, weight: item.weight > 0 ? `${getWeight([item])} lb` : '', value: item.value.amount > 0 ? `${item.value.amount} ${item.value.currency}` : '', tags: getItemTags(item)}))
  }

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
    const scroll = getScrollSpell(item)
    if (scroll && $rules.resolved) void postScrollRead(item, scroll, $rules.resolved)
    else if ($rules.system) void postItemUse(item, $rules.system)
  }

  function getScrollSpell(item: InventoryItem): ItemSpell | undefined {
    return item.type === 'scroll' ? item.grants?.spells[0] : undefined
  }

  function getScrollLine(spell: ItemSpell): string {
    const dc = getScrollDc(spell.level, getHighestSlot($info.spells))
    return dc ? `a check against DC ${dc}, as level ${spell.level} is above your highest slot; it crumbles on a miss` : 'no check, the spell is within your slots'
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

  function putOpened(id: string) {
    opened = opened.includes(id) ? opened.filter(one => one !== id) : [...opened, id]
  }

  function putFolded(id: string) {
    folded = folded.includes(id) ? folded.filter(one => one !== id) : [...folded, id]
  }

  function putCarriedFilter(next: ItemFilter) {
    putQuery({itemFilter: next.type || null, itemRarity: next.rarities.join(',') || null, itemBond: next.bond || null})
  }

  function putSearch(text: string) {
    putQuery({itemSearch: text || null})
  }

  let drawerOpen = $state(false)
  let drawnId = $state('')
  let drawn = $derived($inventory.find(item => item.id === drawnId) ?? null)
  let face = $derived(drawn ? getFace(drawn) : '')
  let pictured = $state<InventoryItem | null>(null)
  let galleryOpen = $state(false)
  let galleryAt = $state(0)

  function getOrigin(item: InventoryItem): Item | undefined {
    return item.origin && !item.unidentified ? room?.find(one => one.id === item.origin?.id) : undefined
  }

  function getFace(item: InventoryItem): string {
    return item.image || getOrigin(item)?.image || categories.find(one => one.id === item.type)?.art || ''
  }

  function getPictures(item: InventoryItem): string[] {
    const held = [item.image ?? '', ...(getOrigin(item)?.images ?? [])].filter(Boolean)
    return held.length ? [...new Set(held)] : [getFace(item)]
  }

  const ITEM_STYLE = ' Hyper realistic product photograph, single subject centered on a dark weathered wooden surface, soft warm side light, shallow depth of field, earthy brown, rust and moss tones, dirt and wear clearly visible, no grey tones, square 1:1, no people, no text, no watermark.'
  let imagingId = $state('')
  let imaged = $derived($inventory.find(item => item.id === imagingId) ?? null)
  let choosing = $state(false)
  let prompting = $state(false)
  let copied = $state(false)
  let draftTrinket = $state('')
  let draftNote = $state('')
  let draftRolled = $state(false)
  let trinketing = $state(false)
  let trinkets = $derived($info.trinkets ?? [])

  function getPrompt(item: InventoryItem): string {
    return `${item.title}. ${item.description ?? ''}`.trim() + ITEM_STYLE
  }

  function openImaging(item: InventoryItem) {
    imagingId = item.id
    prompting = false
    copied = false
  }

  async function copyPrompt(item: InventoryItem) {
    try {
      await navigator.clipboard.writeText(getPrompt(item))
      copied = true
      setTimeout(() => (copied = false), 1500)
    } catch {
      prompting = true
    }
  }

  function putImage(asset: MarMediaAsset | null) {
    choosing = false
    if (asset && imaged) putItem({...imaged, image: asset.url})
  }

  function postTrinket(event: SubmitEvent) {
    event.preventDefault()
    const name = draftTrinket.trim()
    const note = draftNote.trim()
    const rolled = draftRolled
    draftTrinket = ''
    draftNote = ''
    draftRolled = false
    trinketing = false
    if (name) putTrinkets([...trinkets, note ? {name, note} : {name}], rolled ? trinkets.length : undefined)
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
  let side = $derived($currentCampaignId && $query.get('inventory') === PARTY ? PARTY : 'mine')
  let party = $state<Party | null>(null)
  let stash = $derived(party?.stash ?? null)
  let told = $derived(party?.told ?? '')
  let moving = $derived(party?.moving ?? false)
  let partyName = $derived($userCampaigns.find(one => one.id === $currentCampaignId)?.name ?? '')
  let partyKinds = $derived(($rules.system?.items?.filters ?? []).filter(one => (stash?.items ?? []).some(item => getItemFilter(item, $rules.system!) === one.id)))
  let partyItems = $derived((stash?.items ?? []).filter(item => isAsked(item) && isPicked(item)))
  let partyWeight = $derived(getWeight(stash?.items ?? []))
  let partyOpen = $state(false)
  let partyId = $state('')
  let partyCount = $state(1)
  let partyDrawn = $derived(stash?.items.find(item => item.id === partyId) ?? null)
  let partyAdjust = $state<PurseChange>({})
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

  let adjust = $state<PurseChange>({})
  let adjusting = $derived(coins.some(coin => (adjust[coin.id] ?? 0) > 0))
  let valuables = $derived(addCurrencies(getInventoryValue($inventory), $currency))
  let seated = $state<SheetRow[]>([])

  $effect(() => {
    const id = $currentCampaignId
    if (!id) {
      seated = []
      return
    }
    return getCampaignCharactersStream(id, (rows) => (seated = rows))
  })

  let partyCoin = $derived($currentCampaignId && stash
    ? Object.fromEntries(coinIds.map(coin => [coin, (stash.coin[coin] ?? 0) + ($currency[coin] ?? 0) + seated.filter(row => row.id !== $currentCharacterId).reduce((all, row) => all + (row.character.currency?.[coin] ?? 0), 0)]))
    : undefined)

  function putAdjusted(sign: 1 | -1) {
    putCurrency({...$currency, ...getShiftedPurse($currency, adjust, sign, coinIds)})
    adjust = {}
  }

  async function openPartyCoin() {
    if (party) party.told = ''
    putHash('party-coin')
    await tick()
    document.getElementById('party-coin')?.scrollIntoView({block: 'start', behavior: 'smooth'})
  }

  async function moveCoin(takeCoin: boolean) {
    if (await party?.moveCoin(takeCoin, getPurseChange(partyAdjust, coinIds))) partyAdjust = {}
  }

  async function putPartyCoin(sign: 1 | -1) {
    if (await party?.shiftCoin(partyAdjust, sign, coinIds)) partyAdjust = {}
  }
</script>


<div class="root">
    {#if worn.length || gear.length || $rules.system}
        <section class="geartop" class:geartop-figured={worn.length > 0} aria-label="Equipped and purse">
            {#if worn.length}
                <div class="gearfig dnd-panel dnd-frame">
                    {@render figure()}
                    {#if armor}
                        <p class="gearfig-note">AC {armor.total} = {armor.lines.map(line => `${line.title.toLowerCase()} ${line.value}`).join(', ')}.</p>
                    {/if}
                </div>
            {/if}
            <div class="gearside">
                {#if worn.length && picked}
                <div class="slotpanel dnd-panel dnd-frame">
                    <Section title={picked.slot.title}>
                    {#each picked.items as item (item.id)}
                        <div class="slotpanel-item">
                            <button type="button" class="slotpanel-name" class:slotpanel-name-attuned={Boolean(item.attunement?.attuned)} onclick={() => openDrawer(item)}>{item.title}</button>
                            {@render marks(item)}
                            {#if item.attunement?.required}
                                <span class="slotpanel-bond" class:slotpanel-bond-on={item.attunement.attuned}><Glyph name="link" />{item.attunement.attuned ? 'Attuned' : 'Requires attunement'}</span>
                            {/if}
                            <span class="slotpanel-acts">
                                <Menu label="More" glyph="morevert" title="Act on {item.title}" groups={[{title: item.title, items: [...(item.attunement?.required ? [item.attunement.attuned ? {value: 'end', label: 'End attunement'} : {value: 'attune', label: 'Attune'}] : []), {value: 'unequip', label: 'Unequip'}]}]} onpick={(value) => value === 'attune' ? attune(item) : value === 'end' ? endAttunement(item) : putEquipped(item, false, getSlot(item))} />
                            </span>
                        </div>
                    {:else}
                        <p class="slotpanel-empty">Nothing worn here.</p>
                    {/each}
                    </Section>
                </div>
                {/if}
                {#if worn.length || gear.length}
                <div class="worn dnd-frame">
                    <Section title="Equipped">
                    {#if worn.length}
                        {#each worn as one, at (one.slot.id)}
                            {@const names = one.items.map(item => item.title).join(', ')}
                            <button type="button" class="worn-row" class:worn-row-on={chosen === one.slot.id} class:worn-row-attuned={one.items.some(item => item.attunement?.attuned)} aria-pressed={chosen === one.slot.id} onclick={() => pickPin(one.slot.id)}>
                                <span class="worn-pin">{at + 1}</span>
                                <span class="worn-slot">{one.slot.title}</span>
                                <span class="worn-items" class:worn-items-empty={!names} title={names || undefined}>{#each one.items as item, i (item.id)}<span class:worn-item-attuned={Boolean(item.attunement?.attuned)}>{item.title}</span>{i < one.items.length - 1 ? ', ' : ''}{:else}Empty{/each}</span>
                                {#each one.items as item (item.id)}{@render marks(item)}{/each}
                                {#if one.items.some(item => item.attunement?.attuned)}
                                    <span class="worn-bond" title="Attuned"><Glyph name="link" /></span>
                                {/if}
                            </button>
                        {/each}
                    {:else}
                        {#each gear as item (item.id)}
                            <button type="button" class="worn-row" class:worn-row-attuned={Boolean(item.attunement?.attuned)} onclick={() => openDrawer(item)}>
                                <span class="worn-slot">{getTypeLine(item)}</span>
                                <span class="worn-items" class:worn-item-attuned={Boolean(item.attunement?.attuned)}>{item.title}</span>
                                {@render marks(item)}
                                {#if item.attunement?.attuned}
                                    <span class="worn-bond" title="Attuned"><Glyph name="link" /></span>
                                {/if}
                            </button>
                        {/each}
                    {/if}
                    </Section>
                </div>
                {/if}
                {#if $rules.system}
                    <Purse bind:change={adjust} title="Purse" id="coin" {coins} held={$currency} party={partyCoin} worth={[{label: 'Coin carried', value: `${getCoinValue($currency, $rules.system)} ${priced}`}, {label: 'Total valuables', value: `${getCoinValue(valuables, $rules.system)} ${priced}`}]} onsubmit={() => putAdjusted(1)}>
                        {#snippet acts()}
                            <Button type="submit" variant={side === PARTY ? 'ghost' : 'primary'} size="sm" disabled={!adjusting}>Add</Button>
                            <Button variant="danger" size="sm" disabled={!adjusting} onclick={() => putAdjusted(-1)}>Remove</Button>
                            <Button variant="ghost" size="sm" disabled={!adjusting} onclick={() => (adjust = {})}>Clear</Button>
                        {/snippet}
                    </Purse>
                {/if}
            </div>
        </section>
    {/if}

    <div class="tools">
        <SearchInput value={searchInput} onsearch={putSearch} placeholder={side === PARTY ? 'Search the party inventory...' : 'Search the inventory...'} label={side === PARTY ? 'Search the party inventory' : 'Search the inventory'} />
        <ItemFilters bind:filter={() => carriedFilter, putCarriedFilter} bind:place={() => storeQuick ? storeId : '', (value) => putQuery({itemStore: value || null})} kinds={side === PARTY ? partyKinds : filters} places={side === PARTY ? [] : stores}>
            {#snippet views()}
                <IconBtn title="Groups" active={view === ''} onclick={() => putQuery({itemView: null}, 'push')}>
                    <Glyph name="folder" />
                </IconBtn>
                <IconBtn title="Grid" active={view === 'grid'} onclick={() => putQuery({itemView: 'grid'}, 'push')}>
                    <Glyph name="thlarge" />
                </IconBtn>
                <IconBtn title="Table" active={view === 'table'} onclick={() => putQuery({itemView: 'table'}, 'push')}>
                    <Glyph name="table" />
                </IconBtn>
            {/snippet}
        </ItemFilters>
        {#if side !== PARTY}
            {#each calls as call (call.id)}
                <Button variant="ghost" size="sm" title="Regain the charges that come back at {call.title.toLowerCase()}" onclick={() => postRecharge([call.id])}>{call.title}</Button>
            {/each}
        {/if}
    </div>

    {#if side === PARTY}
        <Section title="Party inventory" name={whose}>
            {#snippet actions()}
                <IconBtn title="Add item" onclick={() => openRoom()}><Glyph name="add" /></IconBtn>
            {/snippet}
            {#if $rules.system && stash}
                {@render purse(stash.coin, "Manage the party's coin", openPartyCoin)}
            {/if}
            {#if $rules.system && stash}
                <Purse bind:change={partyAdjust} title="The party's coin" id="party-coin" coins={coins} held={stash.coin} worth={[{label: 'Coin held', value: `${getCoinValue(stash.coin, $rules.system)} ${priced}`}]} onsubmit={() => moveCoin(true)}>
                {#snippet acts()}
                    <Button type="submit" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from the party into your purse">Take</Button>
                    <Button variant="secondary" size="sm" disabled={!partyAdjusting || moving} title="Move this coin from your purse to the party" onclick={() => moveCoin(false)}>Give</Button>
                    <Button variant="ghost" size="sm" disabled={!partyAdjusting || moving} title="Add this coin to the party, as loot found" onclick={() => putPartyCoin(1)}>Add</Button>
                    <Button variant="danger" size="sm" disabled={!partyAdjusting || moving} title="Take this coin out of the party, as coin spent" onclick={() => putPartyCoin(-1)}>Remove</Button>
                {/snippet}
                </Purse>
            {/if}
            {#if told}<span class="picker-note" role="status">{told}</span>{/if}
            {#if !stash}
                <div class="dnd-loading"><span class="dnd-spinner"></span></div>
            {:else if view === 'table'}
                {@render table(partyItems, true)}
            {:else}
                <ul class="cards" class:cards-grid={view === 'grid'}>
                    {#each partyItems as item (item.id)}
                        {@render card(item, true)}
                    {:else}
                        <li class="cards-empty">{asked ? 'Nothing in the party inventory answers to that.' : 'The party inventory is empty. Add an item, or move one here from your own under Stored in.'}</li>
                    {/each}
                </ul>
            {/if}
        </Section>
    {:else}
        {#if identifyError}
            <span class="picker-note" role="alert">{identifyError}</span>
        {/if}
        <Section title="Personal inventory" name={whose}>
            {#snippet actions()}
                <IconBtn title="Add item" onclick={() => openRoom()}><Glyph name="add" /></IconBtn>
            {/snippet}
            {#if view === 'table'}
                {@render table(listed, false)}
            {:else if view === 'grid'}
                <ul class="cards cards-grid" bind:this={gearList}>
                    {#each listed as item (item.id)}
                        {@render card(item, false)}
                    {:else}
                        <li class="cards-empty">{asked || quick || storeQuick || rarities.length || bond ? 'Nothing in the inventory answers to that.' : 'Nothing carried yet. Add an item to fill the pack.'}</li>
                    {/each}
                </ul>
            {:else}
                <div class="groups" bind:this={gearList}>
                    {#if gear.length}
                        {@render group('equipment', 'Equipped gear', gear, '', 'character')}
                    {/if}
                    {#each sorted as one (one.id)}
                        {@render group(one.id, one.title, one.items, '', getEquipIcon(one.id.slice('category/'.length)))}
                    {/each}
                    {#each shownStores as store (store.id)}
                        {@const held = getHeld(store)}
                        {@render group(store.id, store.title, held, `${getContainerLoad($inventory, store)}/${store.properties?.capacity} lb${store.properties?.weightless ? ', weighing nothing' : ''}`, 'chest', store)}
                    {/each}
                    {#if !gear.length && !sorted.length && !shownStores.length}
                        <p class="cards-empty">{asked || quick || storeQuick || rarities.length || bond ? 'Nothing in the inventory answers to that.' : 'Nothing carried yet. Add an item to fill the pack.'}</p>
                    {/if}
                </div>
            {/if}
        </Section>
        {#if attunement}
            <Section title="Attunement" note="{attunement.used}/{attunement.slots}">
                {#snippet actions()}
                    <Pool title="Attuned" max={attunement.slots} current={attunement.used} view="dots" />
                {/snippet}
                <div bind:this={bonds}>
                    {#if waiting}
                        <div class="bonds-ask" role="alert">
                            <span>All {attunement.slots} attunement slots are taken. Replace one to attune to <b style:--item-ink={getRarityInk(waiting.rarity)}>{waiting.title}</b>.</span>
                            <Button variant="ghost" size="sm" onclick={() => (waitingId = '')}>Cancel</Button>
                        </div>
                    {/if}
                    <ul class="cards">
                        {#each attunable as item (item.id)}
                            {@render card(item, false)}
                        {:else}
                            <li class="cards-empty">Nothing in the inventory requires attunement.</li>
                        {/each}
                    </ul>
                </div>
            </Section>
        {/if}
        <Section title="Trinkets" note={trinkets.length ? `d${trinkets.length}` : undefined}>
            {#snippet actions()}
                <IconBtn title={trinkets.length ? `Roll a d${trinkets.length} trinket` : 'Add a trinket to roll one'} disabled={!trinkets.length} onclick={() => void postTrinketRoll()}>
                    <Glyph name="dice" />
                </IconBtn>
                <IconBtn title="Add a trinket" onclick={() => (trinketing = true)}>
                    <Glyph name="add" />
                </IconBtn>
            {/snippet}
            <ol class="rows">
                {#each trinkets as one, at (at)}
                    <li class="row" class:row-rolled={at === $info.trinket}>
                        <span class="row-roll" title="Rolled as {at + 1} on the d{trinkets.length}">{at + 1}</span>
                        <span class="row-name row-text" title={one.note ? `${one.name} · ${one.note}` : one.name}>{one.name}{#if one.note}<span class="row-note"> · {one.note}</span>{/if}</span>
                        {#if at === $info.trinket}<Chip still>Rolled</Chip>{/if}
                        <span class="row-acts">
                            <Menu label="More" glyph="morevert" title="Act on the trinket" groups={[{title: 'Trinket', items: [{value: 'remove', label: 'Remove'}]}]} onpick={() => putTrinkets(trinkets.filter((_, index) => index !== at), $info.trinket === undefined || $info.trinket === at ? null : $info.trinket > at ? $info.trinket - 1 : $info.trinket)} />
                        </span>
                    </li>
                {:else}
                    <li class="row row-none">No trinkets yet. Add what the road gave them, then roll one.</li>
                {/each}
            </ol>
        </Section>
    {/if}
</div>

<BaseDialog isOpen={trinketing} onClose={() => (trinketing = false)} title="Add a trinket" description="A keepsake with a story; the roll throws a die as large as the list and marks the one it lands on." width="min(26rem, 94vw)">
    <form class="trinkets-add" onsubmit={postTrinket}>
        <Field label="Trinket" id="trinket-new">
            <input id="trinket-new" type="text" maxlength="160" placeholder="A tin whistle that calls lost small animals" bind:value={draftTrinket} />
        </Field>
        <Field label="Note" id="trinket-note" help="Where it came from, or what it does when it matters">
            <input id="trinket-note" type="text" maxlength="200" placeholder="Won at knucklebones from a guard in Avernus" bind:value={draftNote} />
        </Field>
        <Field label="Mark it as the rolled trinket" id="trinket-rolled" inline>
            <Switch id="trinket-rolled" label="Mark it as the rolled trinket" on={draftRolled} onchange={(on) => (draftRolled = on)} />
        </Field>
        <div class="trinkets-acts">
            <Button variant="plain" size="sm" onclick={() => (trinketing = false)}>Cancel</Button>
            <Button variant="primary" size="sm" type="submit" disabled={!draftTrinket.trim()}>Add</Button>
        </div>
    </form>
</BaseDialog>


<BaseDialog isOpen={Boolean(imaged)} onClose={() => (imagingId = '')} title={imaged?.title ?? 'Picture'} width="min(26rem, 94vw)">
    {#if imaged}
        <div class="imaging">
            <button type="button" class="imaging-face" title="Upload a picture of {imaged.title}" onclick={() => (choosing = true)}>
                {#if imaged.image}
                    <StoredImage src={imaged.image} alt={imaged.title} />
                {:else}
                    <span class="imaging-mark"><Glyph name={getEquipIcon(imaged.type)} /></span>
                    <span>Click to upload</span>
                {/if}
            </button>
            {#if prompting}
                <Field label="Image prompt" id="item-prompt" help="Copy it into the image model you use">
                    <textarea id="item-prompt" rows="5" readonly value={getPrompt(imaged)}></textarea>
                </Field>
            {/if}
            <div class="imaging-acts">
                <Button variant="secondary" size="sm" title="Copy a prompt that draws {imaged.title} in the sheet's style" onclick={() => imaged && copyPrompt(imaged)}>{copied ? 'Copied' : 'Copy prompt'}</Button>
                {#if imaged.image}
                    <Button variant="plain" size="sm" onclick={() => imaged && putItem({...imaged, image: undefined})}>Remove image</Button>
                {/if}
            </div>
        </div>
    {/if}
</BaseDialog>

{#if choosing && imaged}
    <MediaDialog
        kind="image"
        current={imaged.image}
        getAssets={(query, wanted) => getAssets(query, wanted, {kind: 'user'})}
        uploadFile={(file) => postFile(file, {kind: 'user'})}
        onclose={putImage}
    />
{/if}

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
                        <div class="picker-fold dnd-unfold" class:dnd-unfold-open={open} inert={!open} style:--unfold-reach="calc(var(--space-8) * 8)">
                            <div>
                                {#if seenIds.includes(one.id)}
                                    {@const carried = getCarriedItem(one)}
                                    <div class="picker-open">
                                        <ItemCard item={carried} system={$rules.system} type={carried.subtype ?? carried.type} />
                                    </div>
                                {/if}
                            </div>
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



<Drawer bind:open={drawerOpen} title={drawn?.title ?? ''}>
    {#if drawn}
        <ItemCard item={drawn} system={$rules.system} type={getTypeLine(drawn)} {face}>
            {#snippet charges()}
                {#if drawn?.grants}
                    {@const max = drawn.grants.charges.max}
                    <span class="stepper">
                        <b class="sheet-item-label">Charges</b>
                        <IconBtn title="Spend a charge of {drawn.title}" disabled={getChargesLeft(drawn) === 0} onclick={() => drawn && putCharges(drawn, (drawn.spent ?? 0) + 1)}>
                            <Glyph name="minus" />
                        </IconBtn>
                        <b>{getChargesLeft(drawn)}</b> <span class="sheet-item-quiet">of {max}</span>
                        <IconBtn title="Regain a charge of {drawn.title}" disabled={getChargesLeft(drawn) === max} onclick={() => drawn && putCharges(drawn, (drawn.spent ?? 0) - 1)}>
                            <Glyph name="add" />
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
                    {#each getStatisticLines(drawn, $clock) as stat (stat.label)}<dt>{stat.label}</dt><dd class="dnd-when" title={getWhenTitle(stat.at ?? '', $clock)}>{stat.value}</dd>{/each}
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
                <Button variant="danger" size="sm" title="Remove {drawn.title}" onclick={() => { if (drawn) deleteItem(drawn.id); drawerOpen = false }}>Remove</Button>
            {/snippet}
        </ItemCard>
    {/if}
</Drawer>

{#if pictured}
    <GalleryDialog bind:isOpen={galleryOpen} bind:at={galleryAt} images={getPictures(pictured)} main={getFace(pictured)} alt={pictured.title} />
{/if}

{#snippet figure()}
    <svg class="figure" viewBox="0 0 360 560" role="group" aria-label="Equipment slots around a figure">
        <path class="figure-arch" d="M52 560V156A128 128 0 0 1 308 156V560Z" />
        <g class="figure-body">
            <ellipse cx="178" cy="78" rx="25" ry="30" />
            <path d="M166 102H190V124H166Z" />
            <path d="M166 120C150 122 134 126 124 136C112 144 108 164 106 188L100 300Q98 322 111 324Q124 324 124 304L130 214C134 252 140 274 142 302L138 342L150 534H174L180 370L186 534H210L222 342L218 304C220 270 224 232 228 196L234 150C232 136 222 126 206 122C198 120 194 120 190 120Z" />
            <path d="M234 134L250 140L276 212Q282 226 270 234L240 294L226 290L254 224L238 162Z" />
            <path d="M221 296L229 292L267 470L261 474Z" />
            <path d="M212 302L240 290L242 295L214 307Z" />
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
                <path class="figure-lead" d="M{pin.lead.x} {pin.lead.y} L{one.slot.x * 360} {one.slot.y * 560}" stroke-width="1.2" />
                <circle class="figure-dot" cx={one.slot.x * 360} cy={one.slot.y * 560} r="3.5" />
                <foreignObject x={pin.box.x} y={pin.box.y} width="44" height="44">
                    <span class="figure-box dnd-frame dnd-frame-setting"><Glyph name={(one.slot.glyph ?? 'armor') as GlyphName} /></span>
                </foreignObject>
                <g class="figure-pin" transform="translate({pin.mark.x} {pin.mark.y})">
                    <circle r="9" />
                    <text font-size="11" text-anchor="middle" dominant-baseline="central">{at + 1}</text>
                </g>
            </g>
        {/each}
    </svg>
{/snippet}

{#snippet purse(held: Partial<Record<Currency, number>>, title: string, onclick: () => void)}
    <button type="button" class="purse" {title} {onclick}>
        <Glyph name="gem" />
        {#each coins.filter(coin => (held[coin.id] ?? 0) > 0) as coin (coin.id)}
            <span class="purse-coin"><b>{held[coin.id]}</b> {coin.id}</span>
        {:else}
            <span class="purse-coin"><b>0</b> {priced}</span>
        {/each}
    </button>
{/snippet}

{#snippet whose()}
    <span class="whose">
        <button type="button" class="whose-word" class:whose-on={side !== PARTY} aria-pressed={side !== PARTY} onclick={() => putQuery({inventory: null}, 'push')}>Personal</button>
        {#if $currentCampaignId}
            <span class="whose-cut">/</span>
            <button type="button" class="whose-word" class:whose-on={side === PARTY} aria-pressed={side === PARTY} onclick={() => putQuery({inventory: PARTY}, 'push')}>Party</button>
        {/if}
        <span class="whose-size">
            <button type="button" class="whose-word" class:whose-on={side !== PARTY} title="Show the personal inventory" onclick={() => putQuery({inventory: null}, 'push')}>{$inventory.length} · {getWeight($inventory)} lb</button>
            {#if $currentCampaignId}
                <span class="whose-cut">/</span>
                <button type="button" class="whose-word" class:whose-on={side === PARTY} title={partyName ? `Show the party inventory of ${partyName}` : 'Show the party inventory'} onclick={() => putQuery({inventory: PARTY}, 'push')}>{stash?.items.length ?? 0} · {partyWeight} lb</button>
            {/if}
        </span>
    </span>
{/snippet}

{#snippet marks(item: InventoryItem)}
    {@const tagged = getTagMarks(getItemTags(item), weaponProperties)}
    {#if tagged.length}
        <span class="marks" role="img" aria-label="Tags: {tagged.map(one => one.tag).join(', ')}" title={tagged.map(one => `#${one.tag}`).join(' ')}>
            {#each tagged as one (one.tag)}
                <span class="mark mark-{one.tone}"><Glyph name={one.glyph} /></span>
            {/each}
        </span>
    {/if}
{/snippet}

{#snippet table(items: InventoryItem[], shared: boolean)}
    <Table columns={COLUMNS} rows={getRows(items)} emptyMessage={shared ? 'The party inventory is empty.' : 'Nothing in the inventory answers to that.'} onrow={row => { const item = items.find(one => one.id === row.id); if (item) (shared ? openParty(item) : openDrawer(item)) }}>
        {#snippet cell(key, row)}
            {@const item = items.find(one => one.id === row.id)}
            {#if key === 'name' && item}
                <span class="row-name" class:row-name-attuned={Boolean(item.attunement?.attuned)} style:--item-ink={getRarityInk(item.rarity)}>
                    <b>{item.title}</b>
                    {#if item.attunement?.attuned}<Glyph name="link" />{/if}
                </span>
            {:else}
                {row[key] ?? ''}
            {/if}
        {/snippet}
    </Table>
{/snippet}

{#snippet card(item: InventoryItem, shared: boolean)}
    {@const gives = getGives(item)}
    {@const thumb = shared ? '' : getFace(item)}
    {@const wornIn = !shared && item.equipped ? getSlot(item) : ''}
    {@const open = opened.includes(item.id)}
    <li class="card dnd-frame dnd-frame-sm" class:card-on={!shared && isChosen(item)} class:card-attuned={Boolean(item.attunement?.attuned)} aria-current={(!shared && isChosen(item)) || undefined} use:counted={{part: 'inventory', id: item.id}}>
        <div class="card-head">
            {#if thumb}
                <button type="button" class="card-thumb dnd-frame dnd-frame-sm" title="Show the picture of {item.title}" onclick={() => openPicture(item)}>
                    <StoredImage src={thumb} alt={item.title} />
                </button>
            {:else}
                <span class="card-thumb dnd-frame dnd-frame-sm" aria-hidden="true"><Glyph name={getEquipIcon(item.type)} /></span>
            {/if}
            <div class="card-lines">
                <h4 class="card-name" title={item.title}>
                    <Button variant="plain" size="sm" rarity={item.rarity} label="Show {item.title}" onclick={() => (shared ? openParty(item) : openDrawer(item))}>{item.title}</Button>
                </h4>
                <span class="card-tags">
                    {@render marks(item)}
                    <button type="button" class="tag tag-quiet" title="Show only what answers to {getTypeLine(item)}" onclick={() => putSearch(getTypeLine(item))}>{getTypeLine(item)}</button>
                    {#if item.rarity && item.rarity !== 'common'}
                        <button type="button" class="tag tag-rare" style:--item-ink={getRarityInk(item.rarity)} title="Show only what answers to {item.rarity}" onclick={() => putSearch(item.rarity ?? '')}>{item.rarity}</button>
                    {/if}
                    {#if item.attunement?.required}
                        <span class="tag tag-quiet">Requires attunement</span>
                    {/if}
                    {#if gives}
                        <span class="tag" class:tag-on={$rules.system && isItemApplied(item, $rules.system)} title={gives}>{gives}</span>
                    {/if}
                    {#if (item.properties?.capacity ?? 0) > 0}
                        <span class="tag">Holds {getContainerLoad($inventory, item)}/{item.properties?.capacity} lb</span>
                    {/if}
                    {#if item.value.amount > 0}
                        <span class="tag">{item.value.amount} {item.value.currency}</span>
                    {/if}
                    {#if wornIn}
                        <Chip on={chosen === wornIn} glyph={(slots.find(one => one.id === wornIn)?.glyph ?? 'armor') as GlyphName} onclick={() => putChosen(wornIn)}>{slots.find(one => one.id === wornIn)?.title}</Chip>
                    {/if}
                    {#if item.unidentified}
                        <Chip still glyph="conceal">Unidentified</Chip>
                    {/if}
                </span>
            </div>
            <span class="card-tools">
                {#if item.attunement?.attuned}<span class="card-bond" title="Attuned"><Glyph name="link" /></span>{/if}
                {#if item.quantity > 1 || shared}
                    <span class="card-count" title="Quantity">×{item.quantity}</span>
                {/if}
                {#if isUsed(item)}
                    <FrameBtn title={shared ? `Take ${item.title} and use it` : getScrollSpell(item) ? `Read ${getScrollSpell(item)?.name}: ${getScrollLine(getScrollSpell(item)!)}` : `Use ${item.title}`} disabled={shared && moving} onclick={() => (shared ? useParty(item) : useItem(item))}>
                        <Glyph name={getEquipIcon(item.type)} />
                    </FrameBtn>
                {:else if item.equippable}
                    <IconBtn
                        title={shared ? `Take and equip ${item.title}` : `${item.equipped ? 'Unequip' : 'Equip'} ${item.title}`}
                        tone={item.equipped ? 'verdigris' : 'ink'}
                        active={!shared && item.equipped}
                        disabled={shared && moving}
                        onclick={() => (shared ? equipParty(item) : putEquipped(item, !item.equipped, getSlot(item)))}
                    >
                        <Glyph name="armor" />
                    </IconBtn>
                {/if}
                <IconBtn title="{open ? 'Hide' : 'Show'} the details of {item.title}" expanded={open} onclick={() => putOpened(item.id)}>
                    <Glyph name={open ? 'chevronup' : 'chevrondown'} />
                </IconBtn>
            </span>
        </div>
        <div class="card-fold dnd-unfold" class:dnd-unfold-open={open} inert={!open} style:--unfold-reach="calc(var(--space-8) * 12)">
            <div>
                <div class="card-body">
                    {#if item.description}<p class="card-text">{item.description}</p>{/if}
                    <dl class="card-facts">
                        <div><dt>Weight</dt><dd>{item.weight > 0 ? `${getWeight([item])} lb` : '–'}</dd></div>
                        <div><dt>Cost</dt><dd>{item.value.amount > 0 ? `${item.value.amount} ${item.value.currency}` : '–'}</dd></div>
                        <div>
                            <dt>Quantity</dt>
                            <dd>
                                {#if shared}
                                    {item.quantity}
                                {:else}
                                    <span class="stepper">
                                        <IconBtn title="One fewer {item.title}" onclick={() => putItem({...item, quantity: item.quantity - 1})}>
                                            <Glyph name="minus" />
                                        </IconBtn>
                                        <b>{item.quantity}</b>
                                        <IconBtn title="One more {item.title}" onclick={() => putItem({...item, quantity: item.quantity + 1})}>
                                            <Glyph name="add" />
                                        </IconBtn>
                                    </span>
                                {/if}
                            </dd>
                        </div>
                        {#if !shared && getContainer($inventory, item)}
                            <div><dt>Stored in</dt><dd>{getContainer($inventory, item)?.title}</dd></div>
                        {/if}
                        {#if item.last_used_at}
                            <div><dt>Used</dt><dd class="dnd-when" title={getWhenTitle(item.last_used_at ?? '', $clock)}>{getUseLine(item, $clock)}</dd></div>
                        {/if}
                    </dl>
                    {#if !shared && item.grants && item.grants.charges.max > 0}
                        <Pool title="Charges" max={item.grants.charges.max} current={getChargesLeft(item)} view="pips" onput={current => putCharges(item, (item.grants?.charges.max ?? 0) - current)} />
                    {/if}
                    <div class="card-acts">
                        {#if shared}
                            <Button variant="secondary" size="sm" disabled={moving} title="Take {item.title} into your inventory" onclick={() => take(item, item.quantity)}>Take</Button>
                            <Button variant="ghost" size="sm" title="Show {item.title}" onclick={() => openParty(item)}>Details</Button>
                        {:else}
                            {#if item.unidentified && isDm && item.origin}
                                <Button variant="secondary" size="sm" title="Identify {item.title} for the table" onclick={() => identify(item)}>Identify</Button>
                            {/if}
                            {#if attunement && item.attunement?.required}
                                {#if item.attunement.attuned}
                                    {#if waiting}<Button variant="primary" size="sm" title="End attunement to {item.title} and attune to {waiting.title}" onclick={() => replace(item)}>Replace</Button>{/if}
                                    <Button variant="ghost" size="sm" title="End attunement to {item.title}" onclick={() => endAttunement(item)}>End attunement</Button>
                                {:else}
                                    <Button variant="secondary" size="sm" title="Attune to {item.title}" onclick={() => attune(item)}>Attune</Button>
                                {/if}
                            {/if}
                            {#if item.type === 'scroll'}
                                {#each item.grants?.spells ?? [] as spell (spell.name)}
                                    <Button variant="secondary" size="sm" title="Read {spell.name}: {getScrollLine(spell)}" disabled={!$rules.resolved} onclick={() => $rules.resolved && void postScrollRead(item, spell, $rules.resolved)}>Read {spell.name}</Button>
                                {/each}
                            {/if}
                            <Button variant="ghost" size="sm" title="Upload, remove or prompt a picture of {item.title}" onclick={() => openImaging(item)}>Picture</Button>
                            <Button variant="ghost" size="sm" title="Show {item.title}" onclick={() => openDrawer(item)}>Details</Button>
                            <Button variant="danger" size="sm" title="Remove {item.title}" onclick={() => deleteItem(item.id)}>Remove</Button>
                        {/if}
                    </div>
                </div>
            </div>
        </div>
    </li>
{/snippet}

{#snippet group(id: string, title: string, items: InventoryItem[], load: string, glyph: GlyphName, store?: InventoryItem)}
    {@const shut = folded.includes(id)}
    <section class="group" aria-label={title}>
        <Section {title} note="{items.length} · {getWeight(items)} lb{load ? ` · ${load}` : ''}">
            {#snippet actions()}
                {#if store}
                    <IconBtn title="Show {store.title}" tone="ink" onclick={() => openDrawer(store)}><Glyph name={glyph} /></IconBtn>
                {/if}
                <IconBtn title="{shut ? 'Show' : 'Hide'} what is in {title}" tone="ink" expanded={!shut} onclick={() => putFolded(id)}>
                <Glyph name={shut ? 'chevrondown' : 'chevronup'} />
            </IconBtn>
            {/snippet}
        <div class="dnd-unfold" class:dnd-unfold-open={!shut} inert={shut} style:--unfold-reach="calc(var(--space-8) * {items.length * 4 + 2})">
            <div>
                <ul class="cards">
                    {#each items as item (item.id)}
                        {@render card(item, false)}
                    {/each}
                </ul>
            </div>
        </div>
        </Section>
    </section>
{/snippet}

<style>
    .whose {
        display: inline-flex;
        flex-wrap: wrap;
        align-items: baseline;
        gap: 0 var(--space-1);
    }

    .whose-word {
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        color: var(--ink-faint);
        cursor: pointer;
        text-decoration: underline transparent;
        text-underline-offset: 0.2em;
        transition: color var(--speed) var(--ease), text-decoration-color var(--speed) var(--ease);
    }

    .whose-word:hover {
        text-decoration-color: currentColor;
    }

    .whose-on {
        color: var(--ink);
    }

    .whose-cut {
        color: var(--ink-faint);
    }

    .whose-size {
        display: inline-flex;
        align-items: baseline;
        gap: var(--space-1);
        margin-inline-start: var(--space-2);
        font-family: var(--font-body);
        font-size: var(--text-xs);
        font-weight: 400;
        letter-spacing: 0;
    }

    .root {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        inline-size: 100%;
        min-width: 0;
        container-type: inline-size;
    }

    .gh {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1) var(--space-2);
        margin: 0;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-md);
        font-weight: 600;
        color: var(--ink);
    }

    .gh > :global(.dnd-glyph) {
        color: var(--metal);
    }

    .geartop {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        align-items: stretch;
        gap: var(--space-4);
    }

    .geartop-figured {
        grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
    }

    .gearfig,
    .gearside {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        min-width: 0;
    }

    .gearfig {
        padding: var(--space-4) var(--space-5);
    }

    .worn {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-4) var(--space-5);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
    }

    .gearfig-note {
        margin: 0;
        font-size: var(--text-sm);
        text-align: center;
        color: var(--ink-dim);
    }

    .worn-row {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        inline-size: 100%;
        min-width: 0;
        min-block-size: 1.75em;
        padding: var(--space-1);
        border: none;
        border-radius: var(--radius-sm);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
        font: inherit;
        text-align: start;
        color: var(--ink);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease);
    }

    .worn-row:last-child {
        background-image: none;
    }

    .worn-row:hover,
    .worn-row-on {
        background-color: var(--metal-wash);
    }

    .worn-row:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .worn-pin {
        display: grid;
        place-items: center;
        flex: none;
        inline-size: 1.6em;
        aspect-ratio: 1;
        border-radius: var(--radius-pill);
        box-shadow: inset 0 0 0 calc(var(--border-hair) * 1.5) var(--metal);
        font-family: var(--font-figures);
        font-size: var(--text-sm);
        font-weight: 700;
        font-variant-numeric: lining-nums tabular-nums;
    }

    .worn-row-on .worn-pin {
        background: var(--metal);
        color: var(--ink-on);
    }

    .worn-slot {
        flex: 0 0 clamp(4.5rem, 22%, 7rem);
        font-size: var(--text-xs);
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .worn-items {
        flex: 1 1 0;
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-sm);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .worn-items-empty {
        font-weight: 400;
        color: var(--ink-faint);
    }

    .worn-bond {
        display: flex;
        flex: none;
        color: var(--metal);
    }

    .tools {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-3);
        min-width: 0;
    }

    .tools > :global(.dnd-searchinput) {
        flex: 1 1 calc(var(--space-8) * 2);
        min-width: 0;
    }

    .purse {
        display: inline-flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1) var(--space-3);
        min-width: 0;
        min-block-size: 2rem;
        padding: 0 var(--space-2);
        border: none;
        border-radius: var(--radius-sm);
        background: none;
        font: inherit;
        font-size: var(--text-sm);
        color: var(--ink-faint);
        cursor: pointer;
        transition: background-color var(--speed) var(--ease);
    }

    .purse > :global(.dnd-glyph) {
        color: var(--metal);
    }

    .purse:hover {
        background: var(--ground-veil);
    }

    .purse:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .purse-coin b {
        font-family: var(--font-figures);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--ink);
    }

    .groups {
        display: flex;
        flex-direction: column;
        gap: var(--space-5);
        min-width: 0;
    }

    .group {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
    }

    .cards {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        margin: 0;
        padding: 0;
        list-style: none;
        min-width: 0;
    }

    .cards-empty {
        margin: 0;
        padding: var(--space-3) var(--space-2);
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .card {
        display: flex;
        flex-direction: column;
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border-radius: var(--radius-lg);
        background: var(--ground-raised);
        transition: background-color var(--speed) var(--ease);
    }

    .card-on {
        background: color-mix(in srgb, var(--metal) 14%, var(--ground-raised));
    }

    .row-name-attuned,
    .card-attuned .card-name > :global(.dnd-button),
    .worn-item-attuned,
    .worn-row-attuned .worn-bond,
    .row-attuned .row-name > :global(.dnd-button),
    .row-attuned .row-state {
        color: var(--metal-bright);
        filter: var(--attuned-glow);
    }

    .cards-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(16rem, 100%), 1fr));
        align-items: start;
    }

    .marks {
        display: inline-flex;
        flex: none;
        align-items: center;
        gap: var(--space-0);
        font-size: var(--text-xs);
    }

    .mark {
        display: inline-flex;
        color: var(--ink-faint);
    }

    .mark-metal {
        color: var(--metal);
    }

    .mark-ember {
        color: var(--ember);
    }

    .mark-verdigris {
        color: var(--verdigris);
    }

    .mark-bane {
        color: var(--state-bad);
    }

    .card-head {
        position: relative;
        z-index: 1;
        display: flex;
        align-items: center;
        gap: var(--space-3);
        min-width: 0;
    }

    .card-thumb {
        display: grid;
        place-items: center;
        flex: none;
        inline-size: clamp(2.75rem, 9cqi, 4rem);
        aspect-ratio: 1;
        overflow: hidden;
        padding: 0;
        border: none;
        border-radius: var(--radius-md);
        background: var(--ground-lift);
        box-shadow: inset 0 0 0 var(--border-hair) color-mix(in srgb, var(--metal) 28%, transparent);
        color: var(--ink-dim);
    }

    button.card-thumb {
        cursor: zoom-in;
    }

    button.card-thumb:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .card-thumb :global(img) {
        display: block;
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }

    .card-lines {
        display: flex;
        flex: 1 1 0;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
    }

    .card-name {
        margin: 0;
        min-width: 0;
        overflow: hidden;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-xl);
        font-variant-caps: small-caps;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .card-tags {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1) var(--space-3);
        min-width: 0;
    }

    .tag {
        --tag-rule: color-mix(in srgb, var(--metal) 50%, transparent);
        border-inline: none;
        background: none;
        font-family: inherit;
        cursor: default;
        position: relative;
        display: inline-flex;
        align-items: center;
        max-inline-size: 100%;
        min-block-size: 1.5em;
        overflow: hidden;
        padding: 0 var(--space-2);
        border-block: var(--border-hair) solid var(--tag-rule);
        font-size: var(--text-xs);
        font-weight: 500;
        line-height: 1.4;
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink);
    }

    .tag::before,
    .tag::after {
        content: '';
        position: absolute;
        inset-block-start: 50%;
        inline-size: 0.3rem;
        block-size: 0.3rem;
        background: var(--metal);
        opacity: 0.6;
        -webkit-mask: var(--mark-diamond) center / contain no-repeat;
        mask: var(--mark-diamond) center / contain no-repeat;
        transform: translateY(-50%);
    }

    .tag::before {
        inset-inline-start: 0;
    }

    .tag::after {
        inset-inline-end: 0;
    }

    button.tag {
        cursor: pointer;
        text-decoration: underline transparent;
        text-underline-offset: 0.2em;
        transition: text-decoration-color var(--speed) var(--ease);
    }

    button.tag:hover {
        text-decoration-color: currentColor;
    }

    .card-bond {
        display: inline-flex;
        flex-direction: column;
        align-items: center;
        gap: var(--space-0);
        color: var(--verdigris);
    }

    .card-bond::after {
        content: '';
        inline-size: 0.3rem;
        block-size: 0.3rem;
        background: currentColor;
        -webkit-mask: var(--mark-diamond) center / contain no-repeat;
        mask: var(--mark-diamond) center / contain no-repeat;
    }

    .card-count {
        font-family: var(--font-figures);
        font-size: var(--text-md);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
        color: var(--ink);
    }

    .tag-quiet {
        color: var(--ink-faint);
    }

    .tag-rare {
        text-transform: capitalize;
        color: var(--item-ink);
    }

    .tag-on {
        color: var(--ember-core);
    }

    .tag-count {
        font-family: var(--font-figures);
        font-size: var(--text-sm);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
    }

    .card-tools {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-1);
    }

    .card-body {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding-block-start: var(--space-3);
        padding-inline-start: calc(clamp(2.75rem, 9cqi, 4rem) + var(--space-3));
    }

    .card-text {
        margin: 0;
        font-size: var(--text-sm);
        line-height: 1.6;
        color: var(--ink-dim);
    }

    .card-facts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1) var(--space-5);
        margin: 0;
    }

    .card-facts > div {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
    }

    .card-facts dt {
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-xs);
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .card-facts dd {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink);
    }

    .card-facts b {
        font-family: var(--font-figures);
        font-weight: 600;
        font-variant-numeric: lining-nums tabular-nums;
    }

    .card-acts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .stepper {
        display: inline-flex;
        align-items: center;
        gap: var(--space-0);
    }

    @container (max-width: 44rem) {
        .geartop-figured {
            grid-template-columns: minmax(0, 1fr);
        }

        .card-body {
            padding-inline-start: 0;
        }

        .card-name {
            white-space: normal;
        }
    }

    .trinkets-add {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    .trinkets-acts {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-2);
    }

    .imaging {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-5);
    }

    .imaging-face {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: var(--space-2);
        aspect-ratio: 1;
        overflow: hidden;
        padding: 0;
        border: none;
        border-radius: var(--radius-md);
        background: var(--ground-raised);
        color: var(--ink-faint);
        font: inherit;
        font-size: var(--text-sm);
        cursor: pointer;
    }

    .imaging-face:hover {
        color: var(--ink);
    }

    .imaging-face:focus-visible {
        outline: none;
        box-shadow: var(--focus-ring);
    }

    .imaging-face :global(img) {
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }

    .imaging-acts {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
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
    .row-name b {
        font-weight: 600;
        color: var(--item-ink);
    }

    .rows {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        margin: 0;
        padding: 0;
        list-style: none;
        min-width: 0;
    }

    .row {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        min-width: 0;
        padding: var(--space-1) var(--space-2);
        border-radius: var(--radius-sm);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
        font-size: var(--text-sm);
    }

    .row:last-child {
        background-image: none;
    }

    .row:hover {
        background-color: var(--ground-veil);
    }

    .row-rolled {
        background-color: var(--metal-wash);
    }

    .row-waiting {
        background-color: color-mix(in srgb, var(--ink) 6%, transparent);
    }

    .row-name {
        display: inline-flex;
        flex: 1 1 auto;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        border-radius: var(--radius-sm);
    }

    .row-text {
        overflow: hidden;
        text-overflow: ellipsis;
        color: var(--ink);
    }

    .row-note {
        flex: 0 1 auto;
        min-width: 0;
        overflow: hidden;
        font-size: var(--text-xs);
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .row-state {
        flex: none;
        font-size: var(--text-xs);
        font-weight: 600;
        letter-spacing: var(--tracking-caps);
        text-transform: uppercase;
        color: var(--ink-faint);
    }

    .row-attuned .row-state {
        color: var(--metal-bright);
    }

    .row-roll {
        flex: none;
        min-inline-size: 1.75em;
        font-family: var(--font-figures);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        text-align: center;
        color: var(--metal);
    }

    .row-acts {
        display: flex;
        flex: none;
        opacity: 0;
        transition: opacity var(--speed) var(--ease);
    }

    .row:hover .row-acts,
    .row:focus-within .row-acts {
        opacity: 1;
    }

    .row-none {
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    @media (hover: none) {
        .row-acts {
            opacity: 1;
        }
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



    .slotpanel {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        min-width: 0;
        padding: var(--space-4) var(--space-5);
    }

    .slotpanel-item {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1) var(--space-3);
        min-width: 0;
        padding-block: var(--space-1);
        background: var(--rule-fade) bottom / 100% var(--border-hair) no-repeat;
    }

    .slotpanel-item:last-child {
        background-image: none;
    }

    .slotpanel-name {
        padding: 0;
        border: none;
        background: none;
        font: inherit;
        font-weight: 600;
        color: var(--ink);
        cursor: pointer;
    }

    .slotpanel-name:hover {
        color: var(--metal-bright);
    }

    .slotpanel-name-attuned {
        color: var(--metal-bright);
        filter: var(--attuned-glow);
    }

    .slotpanel-bond {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .slotpanel-bond-on {
        color: var(--metal-bright);
    }

    .slotpanel-bond-on > :global(svg) {
        filter: var(--attuned-glow);
    }

    .slotpanel-acts {
        display: flex;
        margin-inline-start: auto;
    }

    .slotpanel-empty {
        margin: 0;
        font-size: var(--text-sm);
        color: var(--ink-faint);
    }

    .geartop {
        container-type: inline-size;
    }

    @container (width > 44rem) {
        .geartop-figured .worn {
            display: none;
        }
    }

    @container (width <= 44rem) {
        .geartop-figured .gearfig,
        .geartop-figured .slotpanel {
            display: none;
        }

        .geartop-figured {
            grid-template-columns: minmax(0, 1fr);
        }
    }

    .figure {
        display: block;
        inline-size: 100%;
        block-size: auto;
        max-block-size: 78vh;
        justify-self: center;
        max-inline-size: min(100%, 26rem);
    }

    .figure-arch {
        fill: var(--ground-deep);
    }

    .figure-body {
        fill: var(--stone);
    }

    .figure-slot {
        cursor: pointer;
        outline: none;
    }

    .figure-lead {
        fill: none;
        stroke: var(--stone-light);
        opacity: 0.7;
        transition: stroke var(--speed) var(--ease), opacity var(--speed) var(--ease);
    }

    .figure-dot {
        fill: var(--stone-light);
    }

    .imaging-mark {
        display: flex;
        font-size: var(--text-xl);
    }

    .figure-box {
        display: grid;
        place-items: center;
        box-sizing: border-box;
        inline-size: 100%;
        block-size: 100%;
        clip-path: polygon(12.5% 0, 87.5% 0, 100% 12.5%, 100% 87.5%, 87.5% 100%, 12.5% 100%, 0 87.5%, 0 12.5%);
        background: var(--ground-lift);
        font-size: var(--text-xl);
        color: var(--ink-faint);
        transition: background-color var(--speed) var(--ease), color var(--speed) var(--ease);
    }

    .figure-box::after {
        background: var(--stone-light);
    }

    .figure-pin circle {
        fill: var(--ground-raised);
        stroke: var(--metal);
        stroke-width: 2;
    }

    .figure-pin text {
        fill: var(--ink);
        font-family: var(--font-figures);
        font-weight: 700;
        pointer-events: none;
    }

    .figure-slot-held .figure-box {
        color: var(--ink);
    }

    .figure-slot-held .figure-box::after {
        background: var(--ink-faint);
    }

    .figure-slot:hover .figure-box::after,
    .figure-slot-on .figure-box::after {
        background: var(--metal);
    }

    .figure-slot-held .figure-lead {
        stroke: var(--metal);
        opacity: 1;
    }

    .figure-slot-held .figure-dot {
        fill: var(--metal);
    }

    .figure-slot-on .figure-box,
    .figure-slot-on:hover .figure-box {
        background: var(--metal);
        color: var(--ink-on);
    }

    .figure-slot-on .figure-lead {
        stroke: var(--metal);
        opacity: 1;
    }

    .figure-slot:focus-visible .figure-box {
        box-shadow: inset 0 0 0 calc(var(--border-hair) * 3) var(--metal-bright);
    }
</style>
