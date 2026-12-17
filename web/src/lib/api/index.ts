import { marDocumentFromJson, type MarMediaAsset, type MarMediaKind } from '@nimling/marblocks/core'
import type { Character as CharacterSheet, CharacterCurrency, CharacterInventoryItem } from '../character.types'
import {
  ApiError,
  baseURL,
  getCsrfHeaders,
  getSession,
  getSessionId,
  getStream,
  path,
  putSession,
  request,
  unwrap
} from './core'
import type {
  Tag,
  Asset,
  Campaign,
  CampaignMap,
  Character,
  CharacterMetadata,
  CharacterStatus,
  ChatEntry,
  Encounter,
  Guard,
  Hidden,
  Monster,
  MonsterFields,
  ObjectAsset,
  Owner,
  Profile,
  ResourceUpdate,
  SamnaUser,
  Song,
  Spell,
  Stash,
  SpellFields,
  UserPreferences,
  Vehicle,
  VehicleFields
} from './types'

export { ApiError, baseURL, getCsrfHeaders, getSession, getSessionId, getStream, path }

export type Unsubscribe = () => void

type Row = { id: string }

const apiGet = <T>(url: string) => unwrap<T>(url)
const apiPost = <T = void>(url: string, data: unknown = {}) => unwrap<T>(url, { method: 'POST', body: data })
const apiPut = <T = void>(url: string, data: unknown = {}) => unwrap<T>(url, { method: 'PUT', body: data })
const apiDelete = async (url: string, data?: unknown) => {
  await request(url, { method: 'DELETE', body: data })
}

function getAbsent<T>(error: unknown, absent: T): T {
  if (error instanceof ApiError && (error.status === 404 || error.status === 403)) return absent
  throw error
}

export function redirectToLogin(): Promise<never> {
  const back = window.location.pathname + window.location.search
  window.location.assign(path('/api/auth/login', { next: back }))
  return new Promise<never>(() => undefined)
}

export function deleteSession(): void {
  putSession(null)
  window.location.assign('/api/auth/logout')
}

export function getUserName(user: SamnaUser): string {
  return [user.first_name, user.last_name].filter(Boolean).join(' ') || user.user_name || user.email || ''
}

export async function getMe(): Promise<SamnaUser | null> {
  const me = await apiGet<SamnaUser>('auth/me').catch((error) => {
    if (error instanceof ApiError && (error.status === 401 || error.status === 403)) return null
    throw error
  })
  const found = me?.user_id ? me : null
  putSession(found)
  if (found && !(await getProfile())) {
    await postProfile({ email: found.email, display_name: getUserName(found), photo_url: found.user_image ?? '' })
  }
  return found
}

export const postProfile = (fields: Pick<Profile, 'email' | 'display_name' | 'photo_url'>) => apiPost('profile', fields)

export function getProfile(userId?: string): Promise<Profile | null> {
  const url = userId && userId !== getSession()?.user_id ? `profile/${userId}` : 'profile'
  return apiGet<Profile>(url).catch((error) => getAbsent(error, null))
}

export const putProfile = (updates: Partial<Profile>) => apiPut('profile', updates)

export const putProfilePreferences = (preferences: Partial<UserPreferences>) => apiPut('profile', { preferences })

export async function putProfileRecentCharacters(recent: string[]): Promise<void> {
  const profile = await getProfile()
  await apiPut('profile', { preferences: { ...(profile?.preferences ?? {}), recent_characters: recent } })
}

export const getProfileStream = (onChange: (profile: Profile | null) => void): Unsubscribe =>
  getStream(`profile:${getSessionId()}`, 'profile', () => getProfile(), onChange, () => onChange(null))

export const getProfileDetails = () =>
  apiGet<Record<string, unknown>>('profile/details').catch((error) => getAbsent(error, null))

export const putProfileDetails = (details: Record<string, unknown>) => apiPut('profile/details', details)

export async function getProfileEmail(email: string): Promise<Profile | null> {
  const found = await apiGet<Profile[]>(path('profile/list', { email: email.trim().toLowerCase() }))
  return found[0] ?? null
}

export async function getProfiles(userIds: string[], { access = false }: { access?: boolean } = {}): Promise<Profile[]> {
  const unique = Array.from(new Set(userIds)).filter(Boolean)
  if (unique.length === 0) return []
  return apiGet<Profile[]>(path('profile/list', { ids: unique.join(','), with: access ? 'access' : undefined }))
}

export const postProfileFriend = (email: string) => apiPost<Profile>('profile/friend', { email })

export const deleteProfileFriend = (friendId: string) => apiDelete(`profile/friend/${friendId}`)

function deleteDeadPortrait(character: Character): void {
  const info = character.character?.info
  if (!info?.imageUrl || !isDeadFile(info.imageUrl)) return

  info.imageUrl = ''
  apiPut(`character/${character.id}`, { character: character.character }).catch(() => undefined)
}

export function getCharacterStatus(sheet: CharacterSheet): CharacterStatus {
  const info = sheet?.info
  const named = Boolean(info?.name?.trim())
  const classed = Boolean(info?.class?.name) && info.class.name !== 'Unknown'
  const raced = Boolean(info?.race?.name) && info.race.name !== 'Unknown'

  return named && classed && raced ? 'ready' : 'draft'
}

/** The tag that makes a character an NPC. */
export const NPC_TAG = 'npc'

export function isNpc(character: Character): boolean {
  return (character.metadata.tags ?? []).some((tag) => tag.toLowerCase() === NPC_TAG)
}

export function getCampaignId(row: { owner_id?: string }, profile: Profile | null): string | null {
  return profile && row.owner_id && row.owner_id !== profile.owner_id ? row.owner_id : null
}

export type DerivedMetadata = Pick<CharacterMetadata, 'name' | 'level' | 'class' | 'race' | 'status'>

export function getCharacterMetadata(sheet: CharacterSheet): DerivedMetadata {
  const info = sheet?.info

  return {
    name: info?.name?.trim() || 'Unnamed Character',
    level: info?.level || 1,
    class: info?.class?.name || 'Unknown',
    race: info?.race?.name || 'Unknown',
    status: getCharacterStatus(sheet)
  }
}

export async function postCharacter(
  sheet: CharacterSheet,
  metadata?: Partial<CharacterMetadata>,
  campaignId?: string
): Promise<string> {
  const created = await apiPost<Character>('character', {
    character: sheet,
    owner_id: campaignId || undefined,
    metadata: {
      ...getCharacterMetadata(sheet),
      version: '1.0.0',
      tags: [],
      is_template: false,
      is_public: false,
      ...metadata
    }
  })
  return created.id
}

export async function getCharacter(characterId: string): Promise<Character | null> {
  const character = await apiGet<Character>(`character/${characterId}`).catch((error) => getAbsent(error, null))
  if (!character) return null

  deleteDeadPortrait(character)
  return character
}

export const getCharacterStream = (characterId: string, onChange: (character: Character | null) => void): Unsubscribe =>
  getStream(`character:${characterId}`, 'character', () => getCharacter(characterId), onChange, (error) =>
    console.error('Character did not load:', error)
  )

export const putCharacterPlayed = (characterId: string) => apiPut(`character/${characterId}/played`)

export const putCharacterLayout = (characterId: string, layout: CharacterMetadata['layout']) =>
  apiPut(`character/${characterId}`, { metadata: { layout } })

export const putCharacter = (characterId: string, sheet: CharacterSheet, revision: number) =>
  apiPut<Character>(`character/${characterId}`, { character: sheet, metadata: getCharacterMetadata(sheet), revision })

/** What a write to one carried item changes; each field left out stays as it is. */
export interface InventoryChange {
  quantity?: number
  equipped?: boolean
  attuned?: boolean
  /** How many of its charges are spent. */
  charges?: number
  /** The id of the carried container it sits in, or empty to take it out. */
  container?: string
}

export const postCharacterInventory = (characterId: string, item: CharacterInventoryItem, revision: number) =>
  apiPost<Character>(`character/${characterId}/inventory`, { item, revision })

export const putCharacterInventory = (characterId: string, itemId: string, change: InventoryChange, revision: number) =>
  apiPut<Character>(`character/${characterId}/inventory/${encodeURIComponent(itemId)}`, { ...change, revision })

export const deleteCharacterInventory = (characterId: string, itemId: string, revision: number) =>
  apiDelete(`character/${characterId}/inventory/${encodeURIComponent(itemId)}`, { revision })

export const putCharacterCurrency = (characterId: string, currency: CharacterCurrency, revision: number) =>
  apiPut<Character>(`character/${characterId}/currency`, { currency, revision })

/** A campaign's stash: the items and coin of its party, with the revision every write sends back. */
export interface PartyStash extends Omit<Stash, 'items' | 'coin'> {
  items: CharacterInventoryItem[]
  coin: CharacterCurrency
}

/** What a move between the stash and a sheet carries: one item or some of it, or an amount of coin. */
export interface StashMove {
  character_id: string
  character_revision: number
  item_id?: string
  quantity?: number
  coin?: CharacterCurrency
}

export const getStash = (campaignId: string) => apiGet<PartyStash>(`campaign/${campaignId}/stash`)

export const getStashStream = (campaignId: string, onChange: (stash: PartyStash) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'stash', () => getStash(campaignId), onChange, (error) =>
    console.error('The party inventory did not load:', error)
  )

export const putStash = (campaignId: string, stash: Pick<PartyStash, 'items' | 'coin'>, revision: number) =>
  apiPut<PartyStash>(`campaign/${campaignId}/stash`, { ...stash, revision })

export const postStashItem = (campaignId: string, item: CharacterInventoryItem, revision: number) =>
  apiPost<PartyStash>(`campaign/${campaignId}/stash/items`, { item, revision })

export const deleteStashItem = (campaignId: string, itemId: string, revision: number) =>
  unwrap<PartyStash>(`campaign/${campaignId}/stash/items/${encodeURIComponent(itemId)}`, { method: 'DELETE', body: { revision } })

export const putStashCoin = (campaignId: string, coin: CharacterCurrency, revision: number) =>
  apiPut<PartyStash>(`campaign/${campaignId}/stash/coin`, { coin, revision })

export const postStashTake = (campaignId: string, move: StashMove, revision: number) =>
  apiPost<PartyStash>(`campaign/${campaignId}/stash/take`, { ...move, revision })

export const postStashGive = (campaignId: string, move: StashMove, revision: number) =>
  apiPost<PartyStash>(`campaign/${campaignId}/stash/give`, { ...move, revision })

export async function postCharacterCopy(characterId: string): Promise<string> {
  const held = await getCharacter(characterId)
  if (!held) throw new Error('That character is gone, so there is nothing to copy.')

  const sheet: CharacterSheet = {
    ...held.character,
    info: { ...held.character.info, name: `${held.character.info.name} (copy)` }
  }

  const copyId = await postCharacter(sheet, { tags: held.metadata.tags ?? [], is_template: false }, getCampaignId(held, await getProfile()) ?? undefined)

  if (held.user_id !== getSessionId()) return copyId

  const sources = await getCharacterSources(characterId)
  if (sources.length > 0) await putCharacterSources(copyId, sources)

  return copyId
}

export const deleteCharacter = (characterId: string) => apiDelete(`character/${characterId}`)

export async function getCharacters(userId?: string): Promise<Character[]> {
  const found = await apiGet<Character[]>(path('character', { user_id: userId }))

  for (const character of found) {
    deleteDeadPortrait(character)

    const derived = getCharacterMetadata(character.character)
    const stale = (Object.keys(derived) as (keyof DerivedMetadata)[]).some((key) => character.metadata[key] !== derived[key])
    if (!stale) continue

    character.metadata = { ...character.metadata, ...derived }
    apiPut(`character/${character.id}`, { metadata: derived }).catch(() => undefined)
  }

  return found
}

export const putCharacterSources = (characterId: string, sources: string[]) =>
  apiPut(`character/${characterId}/sources`, { sources })

export const getCharacterSources = (characterId: string) =>
  apiGet<string[]>(`character/${characterId}/sources`).catch((error) => getAbsent(error, [] as string[]))

export const getVehicles = (campaignId?: string) => apiGet<Vehicle[]>(path('vehicle', { owner_id: campaignId }))

export const getVehicle = (vehicleId: string) =>
  apiGet<Vehicle>(`vehicle/${vehicleId}`).catch((error) => getAbsent(error, null))

export const getVehicleStream = (vehicleId: string, onChange: (vehicle: Vehicle | null) => void): Unsubscribe =>
  getStream(`vehicle:${vehicleId}`, 'vehicle', () => getVehicle(vehicleId), onChange, (error) =>
    console.error('Vehicle did not load:', error)
  )

export const getCampaignVehiclesStream = (campaignId: string, onChange: (vehicles: Vehicle[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'vehicle', () => getVehicles(campaignId), onChange, (error) =>
    console.error('Campaign vehicles did not load:', error)
  )

export const postVehicle = (fields: VehicleFields) => apiPost<Vehicle>('vehicle', fields)

export const putVehicle = (vehicleId: string, updates: VehicleFields) => apiPut<Vehicle>(`vehicle/${vehicleId}`, updates)

export const deleteVehicle = (vehicleId: string) => apiDelete(`vehicle/${vehicleId}`)

export const getMonsters = (campaignId?: string, { access = false }: { access?: boolean } = {}) =>
  apiGet<Monster[]>(path('monster', { owner_id: campaignId, with: access ? 'access' : undefined }))

export const getMonster = (monsterId: string) =>
  apiGet<Monster>(`monster/${monsterId}`).catch((error) => getAbsent(error, null))

export const postMonster = (fields: MonsterFields) => apiPost<Monster>('monster', fields)

export const putMonster = (monsterId: string, updates: MonsterFields) => apiPut<Monster>(`monster/${monsterId}`, updates)

export const deleteMonster = (monsterId: string) => apiDelete(`monster/${monsterId}`)

export const getSpells = ({ access = false, ...filter }: { owner_id?: string; user_id?: string; homebrew?: boolean; access?: boolean } = {}) =>
  apiGet<Spell[]>(path('spell', { ...filter, with: access ? 'access' : undefined }))

export const getSpell = (spellId: string) =>
  apiGet<Spell>(`spell/${spellId}`).catch((error) => getAbsent(error, null))

export const postSpell = (fields: SpellFields) => apiPost<Spell>('spell', fields)

export const putSpell = (spellId: string, updates: SpellFields) => apiPut<Spell>(`spell/${spellId}`, updates)

export const deleteSpell = (spellId: string) => apiDelete(`spell/${spellId}`)

export async function postCampaign(fields: Omit<Campaign, 'id' | 'owner_id' | 'created_at' | 'updated_at'>): Promise<string> {
  const created = await apiPost<Campaign>('campaign', {
    name: fields.name,
    description: fields.description,
    is_active: fields.is_active,
    settings: fields.settings
  })
  return created.id
}

export const getCampaign = (campaignId: string, access = false) =>
  apiGet<Campaign>(path(`campaign/${campaignId}`, { with: access ? 'access' : undefined })).catch((error) => getAbsent(error, null))

export const getCampaigns = () => apiGet<Campaign[]>('campaign')

export async function getCampaignPicture(campaignId: string): Promise<string> {
  const held = (await getObjectAssets('campaign', campaignId)) ?? []
  const picture = held.find((link) => link.asset?.mime_type.startsWith('image/'))
  return picture ? getMediaUrl(picture.asset_id) : ''
}

export const putCampaign = (campaignId: string, updates: Partial<Campaign>) => apiPut(`campaign/${campaignId}`, updates)

export async function deleteCampaign(campaignId: string): Promise<void> {
  const self = getSessionId()
  const [maps, songs] = await Promise.all([getCampaignMaps(campaignId), getSongs(campaignId).catch(() => [] as Song[])])

  const addresses = [
    ...maps.flatMap((map) => [map.image_url, ...map.layers.map((layer) => layer.image_url)]),
    ...songs.filter((song) => song.user_id === self).map((song) => song.address)
  ].filter(isStoredFile)

  await Promise.all(addresses.map((address) => deleteFile(address)))
  await apiDelete(`campaign/${campaignId}`)
}

export const postCampaignPlayer = (campaignId: string, email: string) =>
  apiPost<Profile>(`campaign/${campaignId}/player`, { email })

export const deleteCampaignPlayer = (campaignId: string, playerId: string) =>
  apiDelete(`campaign/${campaignId}/player/${playerId}`)

export const postCampaignCharacter = (campaignId: string, characterId: string) =>
  apiPost(`campaign/${campaignId}/character/${characterId}`)

export const deleteCampaignCharacter = (campaignId: string, characterId: string) =>
  apiDelete(`campaign/${campaignId}/character/${characterId}`)

export const getCampaignCharacters = (campaignId: string) => apiGet<Character[]>(`campaign/${campaignId}/character`)

export const getCampaignCharactersStream = (campaignId: string, onChange: (characters: Character[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'character', () => getCampaignCharacters(campaignId), onChange, (error) =>
    console.error('Campaign characters did not load:', error)
  )

export const getCampaignMaps = (campaignId: string, access = false) =>
  apiGet<CampaignMap[]>(path(`campaign/${campaignId}/map`, { with: access ? 'access' : undefined }))

export async function postCampaignMap(
  campaignId: string,
  map: Pick<CampaignMap, 'title' | 'image_url'> & { parent_map_id?: string }
): Promise<string> {
  const created = await apiPost<CampaignMap>(`campaign/${campaignId}/map`, {
    title: map.title,
    image_url: map.image_url,
    parent_map_id: map.parent_map_id || undefined,
    is_visible: false,
    min_zoom: 1,
    max_zoom: 8
  })
  return created.id
}

export const putCampaignMap = (campaignId: string, mapId: string, updates: Partial<CampaignMap>) =>
  apiPut(`campaign/${campaignId}/map/${mapId}`, updates)

export const deleteCampaignMap = (campaignId: string, mapId: string) => apiDelete(`campaign/${campaignId}/map/${mapId}`)

export const getCampaignMapsStream = (campaignId: string, onChange: (maps: CampaignMap[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'map', () => getCampaignMaps(campaignId, true), onChange, (error) =>
    console.error('Campaign maps did not load:', error)
  )

export const getSongs = (campaignId?: string) => apiGet<Song[]>(path('song', { owner_id: campaignId }))

export const postSong = async (song: Partial<Song>): Promise<string> => (await apiPost<Row>('song', song)).id

export const getCampaignSongsStream = (campaignId: string, onChange: (songs: Song[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'song', () => getSongs(campaignId), onChange, (error) =>
    console.error('Campaign songs did not load:', error)
  )

export const getCampaignEncounters = (campaignId: string) => apiGet<Encounter[]>(`campaign/${campaignId}/encounter`)

export async function postCampaignEncounter(campaignId: string, encounter: Partial<Encounter>): Promise<string> {
  const created = await apiPost<Encounter>(`campaign/${campaignId}/encounter`, {
    title: encounter.title ?? 'Untitled encounter',
    combatants: encounter.combatants ?? [],
    round: encounter.round ?? 1,
    turn: encounter.turn ?? 0,
    is_active: encounter.is_active ?? false,
    share_campaigns: encounter.share_campaigns ?? [],
    share_users: encounter.share_users ?? []
  })
  return created.id
}

export const putCampaignEncounter = (campaignId: string, id: string, updates: Partial<Encounter>) =>
  apiPut(`campaign/${campaignId}/encounter/${id}`, updates)

export const deleteCampaignEncounter = (campaignId: string, id: string) =>
  apiDelete(`campaign/${campaignId}/encounter/${id}`)

export const getCampaignEncountersStream = (campaignId: string, onChange: (encounters: Encounter[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'encounter', () => getCampaignEncounters(campaignId), onChange, (error) =>
    console.error('Campaign encounters did not load:', error)
  )

export const getCampaignChat = (campaignId: string) => apiGet<ChatEntry[]>(`campaign/${campaignId}/chat`)
export const deleteCampaignChat = (campaignId: string, entryId: string) => apiDelete(`campaign/${campaignId}/chat/${entryId}`)

export async function postCampaignChat(
  campaignId: string,
  entry: Omit<ChatEntry, 'id' | 'owner_id' | 'created_at' | 'updated_at'>
): Promise<string> {
  const created = await apiPost<ChatEntry>(`campaign/${campaignId}/chat`, entry)
  return created.id
}

export const getCampaignChatStream = (campaignId: string, onChange: (entries: ChatEntry[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'chat', () => getCampaignChat(campaignId), onChange, (error) =>
    console.error('Campaign chat did not load:', error)
  )

export const getCampaignPresenceStream = (campaignId: string, onChange: (userIds: string[]) => void): Unsubscribe =>
  getStream(
    `campaign:${campaignId}`,
    'presence',
    async (heard) => {
      const online = new Set<string>()
      for (const event of heard) {
        if (event.op === 'delete') online.delete(event.id)
        else online.add(event.id)
      }
      return [...online].sort()
    },
    onChange,
    (error) => console.error('Who is online did not load:', error)
  )

function getOwnerQuery(owner: Owner, kind: string): Record<string, string> {
  return owner.at === 'campaign' ? { kind, owner_id: owner.id } : { kind, user_id: owner.id }
}

export async function getResources<T extends Row>(owner: Owner, kind: string, access = false): Promise<T[]> {
  const entries = await apiGet<T[]>(path('resource', { ...getOwnerQuery(owner, kind), with: access ? 'access' : undefined }))
  return entries.sort((a, b) =>
    String((a as Record<string, unknown>).title ?? (a as Record<string, unknown>).name ?? '').localeCompare(
      String((b as Record<string, unknown>).title ?? (b as Record<string, unknown>).name ?? '')
    )
  )
}

/** Every page of a kind the reader reads, wherever it is kept, and the head of each item a table they sit at keeps locked from them. */
export const getReachedResources = <T extends Row>(kind: string) => apiGet<T[]>(path('resource', { kind, reach: 'all' }))

export async function postResource(owner: Owner, kind: string, values: Record<string, unknown>): Promise<string> {
  const created = await apiPost<Row>('resource', {
    ...values,
    kind,
    owner_id: owner.at === 'campaign' ? owner.id : undefined
  })
  return created.id
}

export const getResource = <T extends Row>(id: string, access = false) => apiGet<T>(path(`resource/${id}`, { with: access ? 'access' : undefined }))

export const putResource = (id: string, values: Record<string, unknown>) => apiPut(`resource/${id}`, values)

export const deleteResource = (id: string) => apiDelete(`resource/${id}`)

export const getResourceUpdates = (resourceId: string) => apiGet<ResourceUpdate[]>(`resource/${resourceId}/update`)

export const postResourceUpdate = (resourceId: string, body: string) =>
  apiPost<ResourceUpdate>(`resource/${resourceId}/update`, { by: getSession()?.user_id ?? 'nobody', body })

export const putResourceUpdates = (resourceId: string, body: string) =>
  apiPut<ResourceUpdate>(`resource/${resourceId}/update`, { body })

export const deleteResourceUpdates = (resourceId: string) => apiDelete(`resource/${resourceId}/update`)

export const getResourceUpdatesStream = (resourceId: string, onChange: (updates: ResourceUpdate[]) => void): Unsubscribe =>
  getStream(`resource:${resourceId}`, 'update', () => getResourceUpdates(resourceId), onChange)

export const getCampaignGuards = (campaignId: string) => apiGet<Guard[]>(`campaign/${campaignId}/guard`)

export const postCampaignGuard = (campaignId: string, guard: { name: string; description: string }) =>
  apiPost<Guard>(`campaign/${campaignId}/guard`, guard)

export const getResourceHidden = (pageId: string, block: string) =>
  apiGet<Hidden>(`resource/${pageId}/hidden/${encodeURIComponent(block)}`).catch((error) => getAbsent<Hidden | null>(error, null))

export const postResourceHidden = (pageId: string, hidden: { block: string; guard_id: string; content: unknown }) =>
  apiPost<Hidden>(`resource/${pageId}/hidden`, hidden)

export const putResourceHidden = (pageId: string, block: string, hidden: { guard_id?: string; content?: unknown }) =>
  apiPut<Hidden>(`resource/${pageId}/hidden/${encodeURIComponent(block)}`, hidden)

export const deleteResourceHidden = (pageId: string, block: string) => apiDelete(`resource/${pageId}/hidden/${encodeURIComponent(block)}`)

const LOCAL_PREFIX = 'local:'
const FILE_PREFIX = 'file:'
const BLOB_PREFIX = 'blob:'
const ASSET_ADDRESS = /^\/api\/asset\/([0-9a-f-]+)\/data$/
export const IMAGE_TYPE_BANNER = 'banner'
const FOLDER_TYPE = 'inode/directory'
const MEDIA_TYPES: Record<MarMediaKind, string> = {
  image: 'image/*',
  video: 'video/*',
  audio: 'audio/*',
  pdf: 'application/pdf',
  file: '*/*'
}

export type UploadScope =
  | { kind: 'user' }
  | { kind: 'campaignMap'; campaignId: string }
  | { kind: 'campaignAudio'; campaignId: string }
  | { kind: 'campaignFile'; campaignId: string }

export class UploadError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'UploadError'
  }
}

function getUploaderId(): string {
  const user = getSession()
  if (!user) throw new UploadError('Sign in before uploading a file.')
  return user.user_id
}

function getAssetId(address: string): string {
  return ASSET_ADDRESS.exec(address)?.[1] ?? ''
}

export function isLocalFile(address: string): boolean {
  return address.startsWith(LOCAL_PREFIX)
}

export function isFileRecord(address: string): boolean {
  return ASSET_ADDRESS.test(address)
}

export function isDeadFile(address: string): boolean {
  return address.startsWith(BLOB_PREFIX)
}

export function isStoredFile(address: string): boolean {
  return isLocalFile(address) || isFileRecord(address) || address.startsWith(FILE_PREFIX)
}

export function getSize(bytes: number): string {
  return bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export function getMediaUrl(id: string): string {
  return `${baseURL}asset/${id}/data`
}

function getMediaAsset(asset: Asset): MarMediaAsset {
  return { id: asset.id, url: getMediaUrl(asset.id), name: asset.name, mimeType: asset.mime_type }
}

export function getAssetTab(assetId: string): void {
  window.open(getMediaUrl(assetId), '_blank', 'noopener')
}

export async function getAssets(query: string, kind: MarMediaKind, scope: UploadScope): Promise<MarMediaAsset[]> {
  const words = query.split(/\s+/).filter(Boolean)
  const tags = words.filter((word) => word.startsWith('#') && word.length > 1).map((word) => word.slice(1).toLowerCase())
  const named = words.filter((word) => !word.startsWith('#')).join(' ')

  const [found, folders] = await Promise.all([
    apiGet<Asset[]>(path('asset', { q: named, mime_type: MEDIA_TYPES[kind] })),
    apiGet<Asset[]>(path('asset', { mime_type: FOLDER_TYPE }))
  ])

  const home = scope.kind === 'user' ? `user-${getUploaderId()}` : `campaign-${scope.campaignId}`
  const held = (found ?? [])
    .filter((asset) => asset.mime_type !== FOLDER_TYPE)
    .filter((asset) => tags.every((tag) => (asset.tags ?? []).some((one) => one.name.toLowerCase().includes(tag))))
    .sort((a, b) => a.name.localeCompare(b.name))
  const shelves = [...(folders ?? [])].sort(
    (a, b) => Number(b.slug === home) - Number(a.slug === home) || a.name.localeCompare(b.name)
  )
  const loose = held.filter((asset) => !shelves.some((folder) => folder.id === asset.parent_id))

  return [
    ...loose.map(getMediaAsset),
    ...shelves.flatMap((folder) => {
      const inside = held.filter((asset) => asset.parent_id === folder.id)
      return inside.length > 0 ? [folder, ...inside].map(getMediaAsset) : []
    })
  ]
}

export async function getAsset(address: string): Promise<Asset | null> {
  if (!isFileRecord(address)) return null

  return apiGet<Asset>(`asset/${getAssetId(address)}`).catch(() => null)
}

export async function getBlockHash(bytes: ArrayBuffer): Promise<string> {
  if (!crypto.subtle) {
    throw new UploadError('Hashing needs a secure context. Reach the app on localhost, not a LAN address.')
  }

  const digest = await crypto.subtle.digest('SHA-256', bytes)
  return btoa(String.fromCharCode(...new Uint8Array(digest)))
}

export async function getFileUrl(address: string): Promise<string> {
  if (isDeadFile(address) || isLocalFile(address) || address.startsWith(FILE_PREFIX)) return ''

  return address
}

export async function postFile(file: File, scope: UploadScope): Promise<MarMediaAsset> {
  getUploaderId()

  if (scope.kind === 'campaignMap' && !file.type.startsWith('image/')) {
    throw new UploadError('A map needs an image file.')
  }

  if (scope.kind === 'campaignAudio' && !file.type.startsWith('audio/')) {
    throw new UploadError('A sound needs an audio file.')
  }

  const form = new FormData()
  form.set('name', file.name)
  form.set('mime_type', file.type || 'application/octet-stream')
  if (scope.kind !== 'user') form.set('owner_id', scope.campaignId)
  form.set('file', file)

  const created = await apiPost<Asset>('asset', form).catch((error) => {
    throw new UploadError(error instanceof ApiError ? error.message : 'The file was refused (no answer).')
  })
  if (!created?.id) throw new UploadError('The file was refused.')

  return getMediaAsset(created)
}

export async function deleteFile(address: string): Promise<void> {
  if (!isFileRecord(address)) return

  await apiDelete(`asset/${getAssetId(address)}`)
}

function getBlockAssets(content: string): string[] {
  return Object.values(marDocumentFromJson(content).blocks ?? {}).flatMap((block) => {
    const address =
      block.kind === 'file' ? getMediaUrl(String(block.options.assetId ?? '')) : block.kind === 'map' && !block.options.src ? String(block.options.address ?? '') : String(block.options.src ?? '')
    const id = getAssetId(address)
    return id ? [id] : []
  })
}

export const getObjectAssets = (objectType: string, objectId: string) =>
  apiGet<ObjectAsset[]>(path('asset/object', { object_type: objectType, object_id: objectId }))

export const postObjectAsset = (assetId: string, objectType: string, objectId: string) =>
  apiPost<ObjectAsset>(`asset/${assetId}/object`, { object_type: objectType, object_id: objectId })

export const deleteObjectAsset = (assetId: string, linkId: string) => apiDelete(`asset/${assetId}/object/${linkId}`)

export const putAsset = (assetId: string, updates: Partial<Asset>) => apiPut<Asset>(`asset/${assetId}`, updates)

export const assetBannerUrl = (bannerId?: string) => (bannerId ? getMediaUrl(bannerId) : null)

export async function putAttachments(resourceId: string, content: string): Promise<void> {
  const wanted = new Set(getBlockAssets(content))
  const held = (await getObjectAssets('resource', resourceId)) ?? []

  await Promise.all([
    ...[...wanted]
      .filter((assetId) => !held.some((link) => link.asset_id === assetId))
      .map((assetId) => postObjectAsset(assetId, 'resource', resourceId)),
    ...held.filter((link) => !wanted.has(link.asset_id) && link.asset?.type !== IMAGE_TYPE_BANNER).map((link) => deleteObjectAsset(link.asset_id, link.id))
  ])
}

export const getCatalogEntry = <T>(kind: string, id: string) => apiGet<T>(`catalog/${kind}/${encodeURIComponent(id)}`)

export const getCatalog = <T>(kind: string, digest?: string) => apiGet<T[]>(path(`catalog/${kind}`, { digest }))

export const putCatalogEntry = (kind: string, id: string, entry: unknown) =>
  apiPut(`catalog/${kind}/${encodeURIComponent(id)}`, entry)

export interface SearchHit {
  id: string
  object_type: string
  name: string | null
  description: string | null
  rank: number
  kind?: string
  owner_id?: string
}

export interface SearchBody {
  q?: string
  object_types?: string[]
  ids?: string[]
  exclude_ids?: string[]
  tag_ids?: string[]
  parent_id?: string
  parent_type?: string
  limit?: number
}

export const postSearch = (body: SearchBody) => apiPost<SearchHit[]>('search', body)

export const getTags = (q: string) => apiGet<Tag[]>(path('tag', { q, limit: '10' }))

export const getObjectTags = (objectType: string) => apiGet<Tag[]>(path('tag', { object_type: objectType }))

export const postTag = (name: string) => apiPost<Tag>('tag', { name })

export const postTagObject = (tagId: string, objectType: string, objectId: string) =>
  apiPost(`tag/${tagId}/object`, { object_type: objectType, object_id: objectId })

export const deleteTagObject = (tagId: string, objectType: string, objectId: string) =>
  apiDelete(path(`tag/${tagId}/object`, { object_type: objectType, object_id: objectId }))
