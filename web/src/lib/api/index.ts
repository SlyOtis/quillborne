import { marDocumentFromJson, type MarMediaAsset, type MarMediaKind } from '@nimling/marblocks/core'
import { getLogoutUrl, guardedFetch, startLogin } from '@nimling/samna-auth-middleware'
import type { Character as CharacterSheet, CharacterCurrency, CharacterInventoryItem } from '../character.types'
import { ApiError, baseURL, getApi, getData, getQueries, getQueryStream, getServiceFailure, getSession, getSessionId, getStream, pageGuard, putSession, type ServiceFailure } from './core'
import type {
  Tag,
  Asset,
  Campaign,
  CampaignMap,
  MapMark,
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
  ReturnObject,
  SamnaUser,
  Song,
  Spell,
  Stash,
  SpellFields,
  UserPreferences,
  Vehicle,
  VehicleFields
} from './types'

export { ApiError, baseURL, getServiceFailure, getSession, getSessionId, getStream, pageGuard }
export type { ServiceFailure }

export type Unsubscribe = () => void

type Row = { id: string }

/** The `with` a read sends: `access` when the caller asks what it may do with the rows, nothing otherwise. */
const getWith = (access: boolean) => (access ? ['access' as const] : undefined)

/** What a read answers for a row the api lacks (404) or refuses (403); any other failure, a 5xx or no answer, is thrown. */
export function getAbsent<T>(error: unknown, absent: T): T {
  if (error instanceof ApiError && (error.status === 404 || error.status === 403)) return absent
  throw error
}

/** Sends the reader to the Samna Auth login, back to this page after; the route waits on it rather than opening. */
export function redirectToLogin(): Promise<never> {
  startLogin(undefined, window.location.pathname + window.location.search)
  return new Promise<never>(() => undefined)
}

export function deleteSession(): void {
  putSession(null)
  window.location.assign(getLogoutUrl())
}

export function getUserName(user: SamnaUser): string {
  return [user.first_name, user.last_name].filter(Boolean).join(' ') || user.user_name || user.email || ''
}

/** The signed in player, or null when the service answers 401; any other failure, a refused connection or a 5xx, is thrown and never read as signed out. */
export async function getMe(): Promise<SamnaUser | null> {
  const me = await getData<SamnaUser>(getApi().get('/api/auth/me')).catch((error) => {
    if (error instanceof ApiError && error.status === 401) return null
    throw error
  })
  const found = me?.user_id ? me : null
  putSession(found)
  if (found && !(await getProfile())) {
    await postProfile({ email: found.email, display_name: getUserName(found), photo_url: found.user_image ?? '' })
  }
  return found
}

export const postProfile = (fields: Pick<Profile, 'email' | 'display_name' | 'photo_url'>) => getData(getApi().post('/api/profile', { body: fields }))

export function getProfile(userId?: string, { access = false }: { access?: boolean } = {}): Promise<Profile | null> {
  const query = { with: getWith(access) }
  const pending =
    userId && userId !== getSession()?.user_id
      ? getApi().get('/api/profile/{user_id}', { path: { user_id: userId }, query })
      : getApi().get('/api/profile', { query })
  return getData<Profile>(pending).catch((error) => getAbsent(error, null))
}

export const putProfile = (updates: Partial<Profile>) => getData(getApi().put('/api/profile', { body: updates }))

export const putProfilePreferences = (preferences: Partial<UserPreferences>) => getData(getApi().put('/api/profile', { body: { preferences } }))

export async function putProfileRecentCharacters(recent: string[]): Promise<void> {
  const profile = await getProfile()
  await getData(getApi().put('/api/profile', { body: { preferences: { ...(profile?.preferences ?? {}), recent_characters: recent } } }))
}

export const getProfileStream = (onChange: (profile: Profile | null) => void): Unsubscribe =>
  getStream(`profile:${getSessionId()}`, 'profile', () => getProfile(), onChange, () => onChange(null))

export const getProfileDetails = () =>
  getData<Record<string, unknown>>(getApi().get('/api/profile/details')).catch((error) => getAbsent(error, null))

export const putProfileDetails = (details: Record<string, unknown>) =>
  getData(getApi().put('/api/profile/details', { body: details as Record<string, string> }))

export async function getProfileEmail(email: string): Promise<Profile | null> {
  const found = await getData<Profile[]>(getApi().get('/api/profile/list', { query: { email: email.trim().toLowerCase() } }))
  return found[0] ?? null
}

export async function getProfiles(userIds: string[]): Promise<Profile[]> {
  const unique = Array.from(new Set(userIds)).filter(Boolean)
  if (unique.length === 0) return []
  return getData<Profile[]>(getApi().get('/api/profile/list', { query: { ids: unique.join(',') } }))
}

export const postProfileFriend = (email: string) => getData<Profile>(getApi().post('/api/profile/friend', { body: { email } }))

export const deleteProfileFriend = (friendId: string) => getData(getApi().delete('/api/profile/friend/{user_id}', { path: { user_id: friendId } }))

function deleteDeadPortrait(character: Character): void {
  const info = character.character?.info
  if (!info?.imageUrl || !isDeadFile(info.imageUrl)) return

  info.imageUrl = ''
  getData(getApi().put('/api/character/{id}', { path: { id: character.id }, body: { character: character.character } })).catch(() => undefined)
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

/** The campaign a reader reaches a page through, of the campaigns the reader's own list answers: the page's own campaign for its members, else a campaign it is shared into that the reader sits at; null when neither, and the page opens outside any campaign. */
export function getReachedCampaignId(row: { owner_id?: string; share_campaigns?: string[] }, campaigns: readonly { id: string }[]): string | null {
  const held = new Set(campaigns.map((one) => one.id))
  if (row.owner_id && held.has(row.owner_id)) return row.owner_id
  return row.share_campaigns?.find((id) => held.has(id)) ?? null
}

/** Whether the campaign a path names holds the page: it owns it or the page is shared into it. Who may read either is the api's answer to the two reads, never this. */
export function isCampaignPage(row: { owner_id?: string; share_campaigns?: string[] }, campaignId: string): boolean {
  return row.owner_id === campaignId || Boolean(row.share_campaigns?.includes(campaignId))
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
  const created = await getData<Character>(
    getApi().post('/api/character', {
      body: {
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
      }
    })
  )
  return created.id
}

export async function getCharacter(characterId: string, access = false): Promise<Character | null> {
  const character = await getData<Character>(getApi().get('/api/character/{id}', { path: { id: characterId }, query: { with: getWith(access) } })).catch((error) =>
    getAbsent(error, null)
  )
  if (!character) return null

  deleteDeadPortrait(character)
  return character
}

export const getCharacterStream = (characterId: string, onChange: (character: Character | null) => void): Unsubscribe =>
  getStream(`character:${characterId}`, 'character', () => getCharacter(characterId), onChange, (error) =>
    console.error('Character did not load:', error)
  )

export const putCharacterPlayed = (characterId: string) => getData(getApi().put('/api/character/{id}/played', { path: { id: characterId } }))

export const putCharacterLayout = (characterId: string, layout: CharacterMetadata['layout']) =>
  getData(getApi().put('/api/character/{id}', { path: { id: characterId }, body: { metadata: { layout } } }))

export const putCharacter = (characterId: string, sheet: CharacterSheet, revision: number) =>
  getData<Character>(
    getApi().put('/api/character/{id}', { path: { id: characterId }, body: { character: sheet, metadata: getCharacterMetadata(sheet), revision } })
  )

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
  getData<Character>(getApi().post('/api/character/{id}/inventory', { path: { id: characterId }, body: { item, revision } }))

export const putCharacterInventory = (characterId: string, itemId: string, change: InventoryChange, revision: number) =>
  getData<Character>(
    getApi().put('/api/character/{id}/inventory/{item_id}', { path: { id: characterId, item_id: itemId }, body: { ...change, revision } })
  )

export const deleteCharacterInventory = (characterId: string, itemId: string, revision: number) =>
  getData(getApi().delete('/api/character/{id}/inventory/{item_id}', { path: { id: characterId, item_id: itemId }, body: { revision } }))

export const putCharacterCurrency = (characterId: string, currency: CharacterCurrency, revision: number) =>
  getData<Character>(getApi().put('/api/character/{id}/currency', { path: { id: characterId }, body: { currency, revision } }))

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

export const getStash = (campaignId: string) => getData<PartyStash>(getApi().get('/api/campaign/{id}/stash', { path: { id: campaignId } }))

export const getStashStream = (campaignId: string, onChange: (stash: PartyStash) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'stash', () => getStash(campaignId), onChange, (error) =>
    console.error('The party inventory did not load:', error)
  )

export const putStash = (campaignId: string, stash: Pick<PartyStash, 'items' | 'coin'>, revision: number) =>
  getData<PartyStash>(getApi().put('/api/campaign/{id}/stash', { path: { id: campaignId }, body: { ...stash, revision } }))

export const postStashItem = (campaignId: string, item: CharacterInventoryItem, revision: number) =>
  getData<PartyStash>(getApi().post('/api/campaign/{id}/stash/items', { path: { id: campaignId }, body: { item, revision } }))

export const deleteStashItem = (campaignId: string, itemId: string, revision: number) =>
  getData<PartyStash>(getApi().delete('/api/campaign/{id}/stash/items/{item_id}', { path: { id: campaignId, item_id: itemId }, body: { revision } }))

export const putStashCoin = (campaignId: string, coin: CharacterCurrency, revision: number) =>
  getData<PartyStash>(getApi().put('/api/campaign/{id}/stash/coin', { path: { id: campaignId }, body: { coin, revision } }))

export const postStashTake = (campaignId: string, move: StashMove, revision: number) =>
  getData<PartyStash>(getApi().post('/api/campaign/{id}/stash/take', { path: { id: campaignId }, body: { ...move, revision } }))

export const postStashGive = (campaignId: string, move: StashMove, revision: number) =>
  getData<PartyStash>(getApi().post('/api/campaign/{id}/stash/give', { path: { id: campaignId }, body: { ...move, revision } }))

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

export const deleteCharacter = (characterId: string) => getData(getApi().delete('/api/character/{id}', { path: { id: characterId } }))

/** The characters the player reads, held by the query cache every component reading them shares. */
export const getCharactersQuery = () => getQueries().useQuery('get', '/api/character').narrow<Character[]>()

export async function getCharacters(userId?: string): Promise<Character[]> {
  const found = await getData<Character[]>(getApi().get('/api/character', { query: { user_id: userId || undefined } }))
  putCharacterRepairs(found)
  return found
}

const repaired = new Set<string>()

/** Writes back what a listed character holds stale: a dead portrait cleared, and the summary its sheet derives, once a session for each, so a write the service answers differently never repeats. */
export function putCharacterRepairs(characters: Character[]): void {
  for (const character of characters) {
    if (repaired.has(character.id)) continue
    repaired.add(character.id)
    deleteDeadPortrait(character)

    const derived = getCharacterMetadata(character.character)
    const stale = (Object.keys(derived) as (keyof DerivedMetadata)[]).some((key) => character.metadata[key] !== derived[key])
    if (!stale) continue

    character.metadata = { ...character.metadata, ...derived }
    getData(getApi().put('/api/character/{id}', { path: { id: character.id }, body: { metadata: derived } })).catch(() => undefined)
  }
}

export const putCharacterSources = (characterId: string, sources: string[]) =>
  getData(getApi().put('/api/character/{id}/sources', { path: { id: characterId }, body: { sources } }))

export const getCharacterSources = (characterId: string) =>
  getData<string[]>(getApi().get('/api/character/{id}/sources', { path: { id: characterId } })).catch((error) => getAbsent(error, [] as string[]))

export const getVehicle = (vehicleId: string, access = false) =>
  getData<Vehicle>(getApi().get('/api/vehicle/{id}', { path: { id: vehicleId }, query: { with: getWith(access) } })).catch((error) => getAbsent(error, null))

export const getVehicleStream = (vehicleId: string, onChange: (vehicle: Vehicle | null) => void): Unsubscribe =>
  getStream(`vehicle:${vehicleId}`, 'vehicle', () => getVehicle(vehicleId, true), onChange, (error) =>
    console.error('Vehicle did not load:', error)
  )

/** The vehicles a campaign keeps, or every vehicle the player reads when the name is empty, held by the query cache; waits while the campaign is null. */
export const getVehiclesQuery = (campaignId: () => string | null) =>
  getQueries()
    .useQuery('get', '/api/vehicle', (skip) => {
      const id = campaignId()
      return id === null ? skip : { query: { owner_id: id || undefined } }
    })
    .narrow<Vehicle[]>()

/** Refetches the vehicle lists on the stream as a campaign's vehicles change. */
export const getCampaignVehiclesQueryStream = (campaignId: string): Unsubscribe =>
  getQueryStream(`campaign:${campaignId}`, 'vehicle', '/api/vehicle')

export const postVehicle = (fields: VehicleFields) => getData<Vehicle>(getApi().post('/api/vehicle', { body: fields }))

export const putVehicle = (vehicleId: string, updates: VehicleFields) =>
  getData<Vehicle>(getApi().put('/api/vehicle/{id}', { path: { id: vehicleId }, body: updates }))

export const deleteVehicle = (vehicleId: string) => getData(getApi().delete('/api/vehicle/{id}', { path: { id: vehicleId } }))

export const getMonsters = (campaignId?: string) => getData<Monster[]>(getApi().get('/api/monster', { query: { owner_id: campaignId || undefined } }))

export const getMonster = (monsterId: string, access = false) =>
  getData<Monster>(getApi().get('/api/monster/{id}', { path: { id: monsterId }, query: { with: getWith(access) } })).catch((error) =>
    getAbsent(error, null)
  )

export const postMonster = (fields: MonsterFields) => getData<Monster>(getApi().post('/api/monster', { body: fields }))

export const putMonster = (monsterId: string, updates: MonsterFields) =>
  getData<Monster>(getApi().put('/api/monster/{id}', { path: { id: monsterId }, body: updates }))

export const deleteMonster = (monsterId: string) => getData(getApi().delete('/api/monster/{id}', { path: { id: monsterId } }))

export const getSpells = ({ owner_id, user_id, homebrew }: { owner_id?: string; user_id?: string; homebrew?: boolean } = {}) =>
  getData<Spell[]>(
    getApi().get('/api/spell', { query: { owner_id: owner_id || undefined, user_id: user_id || undefined, homebrew: homebrew === undefined ? undefined : String(homebrew) } })
  )

export const getSpell = (spellId: string, access = false) =>
  getData<Spell>(getApi().get('/api/spell/{id}', { path: { id: spellId }, query: { with: getWith(access) } })).catch((error) => getAbsent(error, null))

export const postSpell = (fields: SpellFields) => getData<Spell>(getApi().post('/api/spell', { body: fields }))

export const putSpell = (spellId: string, updates: SpellFields) =>
  getData<Spell>(getApi().put('/api/spell/{id}', { path: { id: spellId }, body: updates }))

export const deleteSpell = (spellId: string) => getData(getApi().delete('/api/spell/{id}', { path: { id: spellId } }))

export async function postCampaign(fields: Omit<Campaign, 'id' | 'owner_id' | 'created_at' | 'updated_at'>): Promise<string> {
  const created = await getData<Campaign>(
    getApi().post('/api/campaign', {
      body: {
        name: fields.name,
        description: fields.description,
        is_active: fields.is_active,
        settings: fields.settings
      }
    })
  )
  return created.id
}

export const getCampaign = (campaignId: string, access = false) =>
  getData<Campaign>(getApi().get('/api/campaign/{id}', { path: { id: campaignId }, query: { with: getWith(access) } })).catch((error) =>
    getAbsent(error, null)
  )

export const getCampaigns = (access = false) => getData<Campaign[]>(getApi().get('/api/campaign', { query: { with: getWith(access) } }))

/** Passes a call on to Replicate through the service with the caller's own key, and answers Replicate's own JSON. */
export const postAI = <T = Record<string, unknown>>(path: string, body: Record<string, unknown>) =>
  getData<T>(getApi().post('/api/ai/{path}', { path: { path }, body }))

/** Reads a Replicate address through the service with the caller's own key, and answers Replicate's own JSON. */
export const getAI = <T = Record<string, unknown>>(path: string) => getData<T>(getApi().get('/api/ai/{path}', { path: { path } }))

/** The campaigns the player sits at, each with the access the player holds on it, held by the query cache every component reading them shares. */
export const getCampaignsQuery = () => getQueries().useQuery('get', '/api/campaign', { query: { with: ['access' as const] } }).narrow<(Campaign & Required<Pick<Campaign, 'access'>>)[]>()

export async function getCampaignPicture(campaignId: string): Promise<string> {
  const held = (await getObjectAssets('campaign', campaignId)) ?? []
  const picture = held.find((link) => link.asset?.mime_type.startsWith('image/'))
  return picture ? getMediaUrl(picture.asset_id) : ''
}

export const putCampaign = (campaignId: string, updates: Partial<Campaign>) =>
  getData(getApi().put('/api/campaign/{id}', { path: { id: campaignId }, body: updates }))

export async function deleteCampaign(campaignId: string): Promise<void> {
  const self = getSessionId()
  const [maps, songs] = await Promise.all([getCampaignMaps(campaignId), getSongs(campaignId).catch(() => [] as Song[])])

  const addresses = [
    ...maps.flatMap((map) => [map.image_url, ...map.layers.map((layer) => layer.image_url)]),
    ...songs.filter((song) => song.user_id === self).map((song) => song.address)
  ].filter(isStoredFile)

  await Promise.all(addresses.map((address) => deleteFile(address)))
  await getData(getApi().delete('/api/campaign/{id}', { path: { id: campaignId } }))
}

export const postCampaignPlayer = (campaignId: string, email: string) =>
  getData<Profile>(getApi().post('/api/campaign/{id}/player', { path: { id: campaignId }, body: { email } }))

export const deleteCampaignPlayer = (campaignId: string, playerId: string) =>
  getData(getApi().delete('/api/campaign/{id}/player/{user_id}', { path: { id: campaignId, user_id: playerId } }))

export const postCampaignCharacter = (campaignId: string, characterId: string) =>
  getData(getApi().post('/api/campaign/{id}/character/{character_id}', { path: { id: campaignId, character_id: characterId } }))

export const deleteCampaignCharacter = (campaignId: string, characterId: string) =>
  getData(getApi().delete('/api/campaign/{id}/character/{character_id}', { path: { id: campaignId, character_id: characterId } }))

export const getCampaignCharacters = (campaignId: string) =>
  getData<Character[]>(getApi().get('/api/campaign/{id}/character', { path: { id: campaignId } }))

/** A campaign's characters, held by the query cache; waits while no campaign is named. */
export const getCampaignCharactersQuery = (campaignId: () => string) =>
  getQueries()
    .useQuery('get', '/api/campaign/{id}/character', (skip) => (campaignId() ? { path: { id: campaignId() } } : skip))
    .narrow<Character[]>()

/** Refetches a campaign's characters on the stream as they change. */
export const getCampaignCharactersQueryStream = (campaignId: string): Unsubscribe =>
  getQueryStream(`campaign:${campaignId}`, 'character', '/api/campaign/{id}/character', { id: campaignId })

export const getCampaignMaps = (campaignId: string, access = false) =>
  getData<CampaignMap[]>(getApi().get('/api/campaign/{id}/map', { path: { id: campaignId }, query: { with: getWith(access) } }))

export async function postCampaignMap(
  campaignId: string,
  map: Pick<CampaignMap, 'title' | 'image_url'> & { parent_map_id?: string }
): Promise<string> {
  const created = await getData<CampaignMap>(
    getApi().post('/api/campaign/{id}/map', {
      path: { id: campaignId },
      body: {
        title: map.title,
        image_url: map.image_url,
        parent_map_id: map.parent_map_id || undefined,
        is_visible: false,
        min_zoom: 1,
        max_zoom: 8
      }
    })
  )
  return created.id
}

export const putCampaignMap = (campaignId: string, mapId: string, updates: Partial<CampaignMap>) =>
  getData(getApi().put('/api/campaign/{id}/map/{map_id}', { path: { id: campaignId, map_id: mapId }, body: updates }))

export const deleteCampaignMap = (campaignId: string, mapId: string) =>
  getData(getApi().delete('/api/campaign/{id}/map/{map_id}', { path: { id: campaignId, map_id: mapId } }))

/** A campaign's maps with what the reader may do with each, held by the query cache; waits while no campaign is named. */
export const getCampaignMapsQuery = (campaignId: () => string) =>
  getQueries()
    .useQuery('get', '/api/campaign/{id}/map', (skip) => (campaignId() ? { path: { id: campaignId() }, query: { with: ['access' as const] } } : skip))
    .narrow<CampaignMap[]>()

/** Refetches a campaign's maps on the stream as they change. */
export const getCampaignMapsQueryStream = (campaignId: string): Unsubscribe =>
  getQueryStream(`campaign:${campaignId}`, 'map', '/api/campaign/{id}/map', { id: campaignId })

/** The pins behind a guard and the areas of a map the reader may read, with what they may do with each; waits while no map is named. */
export const getCampaignMapMarksQuery = (campaignId: () => string, mapId: () => string) =>
  getQueries()
    .useQuery('get', '/api/campaign/{id}/map/{map_id}/mark', (skip) =>
      campaignId() && mapId() ? { path: { id: campaignId(), map_id: mapId() }, query: { with: ['access' as const] } } : skip
    )
    .narrow<MapMark[]>()

/** Refetches every map's marks on any map event of the campaign, for a mark's delete names its map and not the mark. */
export const getCampaignMapMarksQueryStream = (campaignId: string): Unsubscribe =>
  getQueryStream(`campaign:${campaignId}`, 'map', '/api/campaign/{id}/map/{map_id}/mark')

/** Makes a pin behind a guard, or an area, on a map; an area without a guard is seen by whoever sees its map. */
export const postCampaignMapMark = (campaignId: string, mapId: string, mark: { kind: MapMark['kind']; title: string; fields: MapMark['fields']; guard_id?: string }) =>
  getData<MapMark>(getApi().post('/api/campaign/{id}/map/{map_id}/mark', { path: { id: campaignId, map_id: mapId }, body: mark }))

/** Changes a mark; `guard_id` null opens an area to whoever sees its map. */
export const putCampaignMapMark = (campaignId: string, mapId: string, markId: string, updates: { title?: string; fields?: MapMark['fields']; guard_id?: string | null }) =>
  getData<MapMark>(getApi().put('/api/campaign/{id}/map/{map_id}/mark/{mark_id}', { path: { id: campaignId, map_id: mapId, mark_id: markId }, body: updates }))

export const deleteCampaignMapMark = (campaignId: string, mapId: string, markId: string) =>
  getData(getApi().delete('/api/campaign/{id}/map/{map_id}/mark/{mark_id}', { path: { id: campaignId, map_id: mapId, mark_id: markId } }))

export const getSongs = (campaignId?: string) => getData<Song[]>(getApi().get('/api/song', { query: { owner_id: campaignId || undefined } }))

export const postSong = async (song: Partial<Song>): Promise<string> => (await getData<Row>(getApi().post('/api/song', { body: song }))).id

export const getCampaignSongsStream = (campaignId: string, onChange: (songs: Song[]) => void): Unsubscribe =>
  getStream(`campaign:${campaignId}`, 'song', () => getSongs(campaignId), onChange, (error) =>
    console.error('Campaign songs did not load:', error)
  )

export const getCampaignEncounters = (campaignId: string) =>
  getData<Encounter[]>(getApi().get('/api/campaign/{id}/encounter', { path: { id: campaignId } }))

export async function postCampaignEncounter(campaignId: string, encounter: Partial<Encounter>): Promise<string> {
  const created = await getData<Encounter>(
    getApi().post('/api/campaign/{id}/encounter', {
      path: { id: campaignId },
      body: {
        title: encounter.title ?? 'Untitled encounter',
        combatants: encounter.combatants ?? [],
        round: encounter.round ?? 1,
        turn: encounter.turn ?? 0,
        is_active: encounter.is_active ?? false,
        share_campaigns: encounter.share_campaigns ?? [],
        share_users: encounter.share_users ?? []
      }
    })
  )
  return created.id
}

export const putCampaignEncounter = (campaignId: string, id: string, updates: Partial<Encounter>) =>
  getData(getApi().put('/api/campaign/{id}/encounter/{encounter_id}', { path: { id: campaignId, encounter_id: id }, body: updates }))

export const deleteCampaignEncounter = (campaignId: string, id: string) =>
  getData(getApi().delete('/api/campaign/{id}/encounter/{encounter_id}', { path: { id: campaignId, encounter_id: id } }))

/** A campaign's encounters, held by the query cache; waits while no campaign is named. */
export const getCampaignEncountersQuery = (campaignId: () => string) =>
  getQueries()
    .useQuery('get', '/api/campaign/{id}/encounter', (skip) => (campaignId() ? { path: { id: campaignId() } } : skip))
    .narrow<Encounter[]>()

/** Refetches a campaign's encounters on the stream as they change. */
export const getCampaignEncountersQueryStream = (campaignId: string): Unsubscribe =>
  getQueryStream(`campaign:${campaignId}`, 'encounter', '/api/campaign/{id}/encounter', { id: campaignId })

export const getCampaignChat = (campaignId: string) => getData<ChatEntry[]>(getApi().get('/api/campaign/{id}/chat', { path: { id: campaignId } }))
export const deleteCampaignChat = (campaignId: string, entryId: string) =>
  getData(getApi().delete('/api/campaign/{id}/chat/{entry_id}', { path: { id: campaignId, entry_id: entryId } }))

export async function postCampaignChat(
  campaignId: string,
  entry: Omit<ChatEntry, 'id' | 'owner_id' | 'created_at' | 'updated_at'>
): Promise<string> {
  const created = await getData<ChatEntry>(getApi().post('/api/campaign/{id}/chat', { path: { id: campaignId }, body: entry }))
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

function getOwnerQuery(owner: Owner, kind: string): { kind: string; owner_id?: string; user_id?: string } {
  return owner.at === 'campaign' ? { kind, owner_id: owner.id } : { kind, user_id: owner.id }
}

export async function getResources<T extends Row>(owner: Owner, kind: string, access = false): Promise<T[]> {
  const entries = await getData<T[]>(getApi().get('/api/resource', { query: { ...getOwnerQuery(owner, kind), with: getWith(access) } }))
  return entries.sort((a, b) =>
    String((a as Record<string, unknown>).title ?? (a as Record<string, unknown>).name ?? '').localeCompare(
      String((b as Record<string, unknown>).title ?? (b as Record<string, unknown>).name ?? '')
    )
  )
}

/** Every page of a kind the reader reads, wherever it is kept, and the head of each item a table they sit at keeps locked from them. */
export const getReachedResources = <T extends Row>(kind: string) => getData<T[]>(getApi().get('/api/resource', { query: { kind, reach: 'all', with: ['access'] } }))

export async function postResource(owner: Owner, kind: string, values: Record<string, unknown>): Promise<string> {
  const created = await getData<Row>(
    getApi().post('/api/resource', {
      body: {
        ...values,
        kind,
        owner_id: owner.at === 'campaign' ? owner.id : undefined
      }
    })
  )
  return created.id
}

export const getResource = <T extends Row>(id: string, access = false) =>
  getData<T>(getApi().get('/api/resource/{id}', { path: { id }, query: { with: getWith(access) } }))

export const putResource = (id: string, values: Record<string, unknown>) => getData(getApi().put('/api/resource/{id}', { path: { id }, body: values }))

export const deleteResource = (id: string) => getData(getApi().delete('/api/resource/{id}', { path: { id } }))

export const getResourceUpdates = (resourceId: string) =>
  getData<ResourceUpdate[]>(getApi().get('/api/resource/{id}/update', { path: { id: resourceId } }))

export const postResourceUpdate = (resourceId: string, body: string) =>
  getData<ResourceUpdate>(getApi().post('/api/resource/{id}/update', { path: { id: resourceId }, body: { body } }))

export const putResourceUpdates = (resourceId: string, body: string) =>
  getData<ResourceUpdate>(getApi().put('/api/resource/{id}/update', { path: { id: resourceId }, body: { body } }))

export const deleteResourceUpdates = (resourceId: string) => getData(getApi().delete('/api/resource/{id}/update', { path: { id: resourceId } }))

export const getResourceUpdatesStream = (resourceId: string, onChange: (updates: ResourceUpdate[]) => void): Unsubscribe =>
  getStream(`resource:${resourceId}`, 'update', () => getResourceUpdates(resourceId), onChange)

export const getCampaignGuards = (campaignId: string) => getData<Guard[]>(getApi().get('/api/campaign/{id}/guard', { path: { id: campaignId } }))

export const postCampaignGuard = (campaignId: string, guard: { name: string; description: string }) =>
  getData<Guard>(getApi().post('/api/campaign/{id}/guard', { path: { id: campaignId }, body: guard }))

export const getResourceHidden = (pageId: string, block: string) =>
  getData<Hidden>(getApi().get('/api/resource/{id}/hidden/{block}', { path: { id: pageId, block } })).catch((error) =>
    getAbsent<Hidden | null>(error, null)
  )

export const postResourceHidden = (pageId: string, hidden: { block: string; guard_id: string; content: unknown }) =>
  getData<Hidden>(getApi().post('/api/resource/{id}/hidden', { path: { id: pageId }, body: hidden }))

export const putResourceHidden = (pageId: string, block: string, hidden: { guard_id?: string; content?: unknown }) =>
  getData<Hidden>(getApi().put('/api/resource/{id}/hidden/{block}', { path: { id: pageId, block }, body: hidden }))

export const deleteResourceHidden = (pageId: string, block: string) =>
  getData(getApi().delete('/api/resource/{id}/hidden/{block}', { path: { id: pageId, block } }))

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
    getData<Asset[]>(getApi().get('/api/asset', { query: { q: named || undefined, mime_type: MEDIA_TYPES[kind] } })),
    getData<Asset[]>(getApi().get('/api/asset', { query: { mime_type: FOLDER_TYPE } }))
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

  return getData<Asset>(getApi().get('/api/asset/{id}', { path: { id: getAssetId(address) } })).catch(() => null)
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

  const answer = await guardedFetch(`${baseURL}asset`, { method: 'POST', headers: { Accept: 'application/json' }, body: form }).catch(() => {
    throw new UploadError('The file was refused (no answer).')
  })
  const held = (await answer.json().catch(() => null)) as ReturnObject<Asset> | null
  if (!answer.ok) throw new UploadError(held?.error?.message || `The file was refused (${answer.status}).`)
  const created = held?.data
  if (!created?.id) throw new UploadError('The file was refused.')

  return getMediaAsset(created)
}

export async function deleteFile(address: string): Promise<void> {
  if (!isFileRecord(address)) return

  await getData(getApi().delete('/api/asset/{id}', { path: { id: getAssetId(address) } }))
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
  getData<ObjectAsset[]>(getApi().get('/api/asset/object', { query: { object_type: objectType, object_id: objectId } }))

export const postObjectAsset = (assetId: string, objectType: string, objectId: string) =>
  getData<ObjectAsset>(getApi().post('/api/asset/{id}/object', { path: { id: assetId }, body: { object_type: objectType, object_id: objectId } }))

export const deleteObjectAsset = (assetId: string, linkId: string) =>
  getData(getApi().delete('/api/asset/{id}/object/{object_id}', { path: { id: assetId, object_id: linkId } }))

export const putAsset = (assetId: string, updates: Partial<Asset>) =>
  getData<Asset>(getApi().put('/api/asset/{id}', { path: { id: assetId }, body: updates }))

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

export const getCatalogEntry = <T>(kind: string, id: string) =>
  getData<T>(getApi().get('/api/catalog/{kind}/{slug}', { path: { kind, slug: id } }))

export const getCatalog = <T>(kind: string, digest?: string) =>
  getData<T[]>(getApi().get('/api/catalog/{kind}', { path: { kind }, query: { digest: digest || undefined } }))

export const putCatalogEntry = (kind: string, id: string, entry: Record<string, unknown>) =>
  getData(getApi().put('/api/catalog/{kind}/{slug}', { path: { kind, slug: id }, body: entry }))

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

export const postSearch = (body: SearchBody) => getData<SearchHit[]>(getApi().post('/api/search', { body }))

export const getTags = (q: string) => getData<Tag[]>(getApi().get('/api/tag', { query: { q, limit: '10' } }))

export const getObjectTags = (objectType: string) => getData<Tag[]>(getApi().get('/api/tag', { query: { object_type: objectType } }))

export const postTag = (name: string) => getData<Tag>(getApi().post('/api/tag', { body: { name } }))

export const postTagObject = (tagId: string, objectType: string, objectId: string) =>
  getData(getApi().post('/api/tag/{id}/object', { path: { id: tagId }, body: { object_type: objectType, object_id: objectId } }))

export const deleteTagObject = (tagId: string, objectType: string, objectId: string) =>
  getData(getApi().delete('/api/tag/{id}/object', { path: { id: tagId }, query: { object_type: objectType, object_id: objectId } }))
