import { getMe, getProfileDetails, getProfileStream, getServiceFailure, type ServiceFailure, type Unsubscribe } from '../api'
import { writable } from 'svelte/store'
import { clearStore } from '@nimling/nimquery/svelte'
import type { Profile, SamnaUser } from '../api/types'
import { currentCharacterId } from './character.store'
import { chatCampaignId, currentCampaign, currentCampaignId } from './campaign.store'

export const user = writable<SamnaUser | null>(null)
export const userProfile = writable<Profile | null>(null)
export const userDetails = writable<any>(null)
export const isLoading = writable(true)
/** Why the session read failed, when it failed any way but a 401. */
export const authError = writable<ServiceFailure | null>(null)

export const isAuthenticated = writable(false)

user.subscribe(($user) => {
  isAuthenticated.set(!!$user)
})

export function initializeAuth(): Unsubscribe {
  let unsubscribeProfile: Unsubscribe | null = null
  let closed = false

  const load = async () => {
    isLoading.set(true)
    try {
      const found = await getMe()
      if (closed) return

      if (found) {
        user.set(found)

        try {
          let settle: () => void = () => {}
          const firstProfile = new Promise<void>((resolve) => (settle = resolve))

          unsubscribeProfile = getProfileStream((profile) => {
            if (profile) userProfile.set(profile)
            settle()
          })

          const [details] = await Promise.all([getProfileDetails(), firstProfile])

          userDetails.set(details ?? {})
        } catch (error) {
          console.error('Error loading user data:', error)
        }
      } else {
        user.set(null)
        userProfile.set(null)
        userDetails.set(null)

        clearStore()
        currentCharacterId.set(null)
        currentCampaign.set(null)
        currentCampaignId.set(null)
        chatCampaignId.set(null)
      }

      authError.set(null)
    } catch (error) {
      console.error('Auth state change error:', error)
      authError.set(getServiceFailure(error))
    } finally {
      isLoading.set(false)
    }
  }

  void load()

  return () => {
    closed = true
    unsubscribeProfile?.()
  }
}
